package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type AuthHTTP struct {
	service     *AuthService
	origin      string
	secure      bool
	loginName   string
	sessionName string
}

func validateOrigin(origin string, development bool) (*url.URL, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.String() != origin || u.Opaque != "" || u.ForceQuery {
		return nil, fmt.Errorf("invalid application origin")
	}
	if u.Scheme == "https" {
		return u, nil
	}
	if development && u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1") {
		return u, nil
	}
	return nil, fmt.Errorf("HTTPS required outside explicit loopback development")
}

func NewAuthHTTP(service *AuthService, origin string, development bool) (*AuthHTTP, error) {
	u, err := validateOrigin(origin, development)
	if err != nil {
		return nil, err
	}
	if service == nil {
		return nil, fmt.Errorf("auth service required")
	}
	h := &AuthHTTP{service: service, origin: origin, secure: u.Scheme == "https", loginName: "hb_login", sessionName: "hb_session"}
	if h.secure {
		h.loginName = "__Host-hb_login"
		h.sessionName = "__Host-hb_session"
	}
	return h, nil
}

func (h *AuthHTTP) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /auth/login", h.login)
	mux.HandleFunc("GET /auth/callback", h.callback)
	mux.HandleFunc("POST /auth/logout", h.logout)
	mux.HandleFunc("GET /auth/me", h.me)
}

func authHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}

func authJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (h *AuthHTTP) sameOrigin(r *http.Request) bool {
	v := r.Header.Values("Origin")
	return len(v) == 1 && v[0] == h.origin
}

func (h *AuthHTTP) cookie(w http.ResponseWriter, name, value string, expires time.Time, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", Expires: expires, MaxAge: maxAge, HttpOnly: true, Secure: h.secure, SameSite: http.SameSiteLaxMode})
}

func (h *AuthHTTP) clear(w http.ResponseWriter, name string) {
	h.cookie(w, name, "", time.Unix(1, 0).UTC(), -1)
}

func optionalCookie(r *http.Request, name string) (string, error) {
	var token string
	count := 0
	for _, c := range r.Cookies() {
		if c.Name == name {
			token = c.Value
			count++
		}
	}
	if count > 1 || (count == 1 && token == "") {
		return "", ErrUnauthenticated
	}
	return token, nil
}

func singleCookie(r *http.Request, name string) (string, error) {
	token, err := optionalCookie(r, name)
	if err != nil || token == "" {
		return "", ErrUnauthenticated
	}
	return token, nil
}

func (h *AuthHTTP) login(w http.ResponseWriter, r *http.Request) {
	authHeaders(w)
	if !h.sameOrigin(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	a, err := h.service.Start(r.Context())
	if err != nil {
		http.Error(w, "login unavailable", http.StatusServiceUnavailable)
		return
	}
	h.cookie(w, h.loginName, a.BrowserToken, a.ExpiresAt, int(LoginLifetime/time.Second))
	authJSON(w, struct {
		URL string `json:"url"`
	}{a.URL})
}

func (h *AuthHTTP) callback(w http.ResponseWriter, r *http.Request) {
	authHeaders(w)
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if len(r.URL.RawQuery) > 16384 {
		http.Error(w, "login failed", http.StatusBadRequest)
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	browser, cookieErr := singleCookie(r, h.loginName)
	if err != nil || cookieErr != nil || len(q["state"]) != 1 || len(q["code"]) != 1 || q.Has("error") {
		http.Error(w, "login failed", http.StatusBadRequest)
		return
	}
	old, err := optionalCookie(r, h.sessionName)
	if err != nil {
		http.Error(w, "login failed", http.StatusBadRequest)
		return
	}
	res, err := h.service.Complete(r.Context(), q.Get("state"), browser, q.Get("code"))
	if err != nil {
		http.Error(w, "login failed", http.StatusUnauthorized)
		return
	}
	// Revoke the prior session on successful account switch. Never accept
	// an ambiguous session cookie. If revocation fails, do not issue a cookie.
	if old != "" {
		if err := h.service.Logout(r.Context(), old); err != nil && !errors.Is(err, ErrUnauthenticated) {
			_ = h.service.Logout(r.Context(), res.Token)
			http.Error(w, "login unavailable", http.StatusServiceUnavailable)
			return
		}
	}
	h.clear(w, h.loginName)
	h.cookie(w, h.sessionName, res.Token, res.Session.ExpiresAt, int(SessionLifetime/time.Second))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *AuthHTTP) logout(w http.ResponseWriter, r *http.Request) {
	authHeaders(w)
	if !h.sameOrigin(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	token, err := optionalCookie(r, h.sessionName)
	if err != nil {
		http.Error(w, "ambiguous session", http.StatusBadRequest)
		return
	}
	if token != "" {
		if err := h.service.Logout(r.Context(), token); err != nil && !errors.Is(err, ErrUnauthenticated) {
			http.Error(w, "logout unavailable", http.StatusServiceUnavailable)
			return
		}
	}
	h.clear(w, h.sessionName)
	h.clear(w, h.loginName)
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHTTP) Session(r *http.Request) (UserSession, error) {
	token, err := singleCookie(r, h.sessionName)
	if err != nil {
		return UserSession{}, err
	}
	return h.service.Authenticate(r.Context(), token)
}

func (h *AuthHTTP) me(w http.ResponseWriter, r *http.Request) {
	authHeaders(w)
	s, err := h.Session(r)
	if err != nil {
		authFailure(w, err)
		return
	}
	authJSON(w, struct {
		ID        string    `json:"id"`
		ExpiresAt time.Time `json:"expiresAt"`
	}{s.OwnerID, s.ExpiresAt})
}

func authFailure(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrUnauthenticated) {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}
	http.Error(w, "authentication unavailable", http.StatusServiceUnavailable)
}

type ownerKey struct{}

// OwnerFromContext is valid only after the Require middleware authenticates.
func OwnerFromContext(ctx context.Context) (string, bool) {
	owner, ok := ctx.Value(ownerKey{}).(string)
	return owner, ok && owner != ""
}

// Require protects future same-origin character endpoints. It never trusts a
// user ID from a request field. All non-read methods require an exact Origin.
func (h *AuthHTTP) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeaders(w)
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !h.sameOrigin(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		s, err := h.Session(r)
		if err != nil {
			authFailure(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ownerKey{}, s.OwnerID)))
	})
}

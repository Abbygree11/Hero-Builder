package httpauth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Abbygree11/Hero-Builder/internal/application"
)

const (
	sessionCookie = "__Host-hb-session"
	loginCookie   = "__Host-hb-login"
)

// Service is implemented by application.AuthService. No client-supplied
// identity is trusted by this transport.
type Service interface {
	Start(context.Context) (application.LoginStart, error)
	Complete(context.Context, string, string, string) (application.LoginResult, error)
	Authenticate(context.Context, string) (application.UserSession, error)
	Logout(context.Context, string) error
}

type Handler struct {
	service Service
	origin  string
}

// New requires the configured public HTTPS origin, with no path or trailing
// slash. Do not derive it from request headers or reverse-proxy headers.
func New(service Service, origin string) (*Handler, error) {
	u, err := url.Parse(origin)
	if service == nil || err != nil || u.Scheme != "https" || u.Hostname() == "" ||
		u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" ||
		u.ForceQuery || u.String() != origin || strings.ContainsAny(origin, "?#") {
		return nil, errors.New("invalid auth configuration")
	}
	return &Handler{service: service, origin: origin}, nil
}

// SameOrigin is required on every browser mutation; no missing-Origin
// fallback and no cross-origin CORS support.
func (h *Handler) SameOrigin(r *http.Request) bool {
	values := r.Header.Values("Origin")
	return len(values) == 1 && values[0] == h.origin
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/auth/login", h.login)
	mux.HandleFunc("/auth/callback", h.callback)
	mux.HandleFunc("/auth/logout", h.logout)
	mux.HandleFunc("/auth/me", h.me)
}

func prepare(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}

func method(w http.ResponseWriter, r *http.Request, want string) bool {
	prepare(w)
	if r.Method == want {
		return true
	}
	w.Header().Set("Allow", want)
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	return false
}

func setCookie(w http.ResponseWriter, name, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/", Expires: expires.UTC(),
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

func clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Path: "/", Expires: time.Unix(1, 0).UTC(), MaxAge: -1,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

func cookie(r *http.Request, name string) (string, bool) {
	cookies := r.CookiesNamed(name)
	if len(cookies) == 0 {
		return "", true
	}
	if len(cookies) != 1 || cookies[0].Value == "" {
		return "", false
	}
	return cookies[0].Value, true
}

func failure(w http.ResponseWriter, err error) {
	if errors.Is(err, application.ErrUnauthenticated) {
		http.Error(w, "authentication required or expired", http.StatusUnauthorized)
		return
	}
	http.Error(w, "authentication unavailable", http.StatusServiceUnavailable)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodPost) {
		return
	}
	if !h.SameOrigin(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	start, err := h.service.Start(r.Context())
	if err != nil {
		failure(w, err)
		return
	}
	setCookie(w, loginCookie, start.BrowserToken, start.ExpiresAt)
	http.Redirect(w, r, start.URL, http.StatusSeeOther)
}

func (h *Handler) callback(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	binding, ok := cookie(r, loginCookie)
	oldToken, oldOK := cookie(r, sessionCookie)
	q, err := url.ParseQuery(r.URL.RawQuery)
	if !ok || !oldOK || binding == "" || err != nil || len(r.URL.RawQuery) > 16384 ||
		q.Has("error") || len(q["state"]) != 1 || len(q["code"]) != 1 ||
		q.Get("state") == "" || q.Get("code") == "" {
		failure(w, application.ErrUnauthenticated)
		return
	}
	result, err := h.service.Complete(r.Context(), q.Get("state"), binding, q.Get("code"))
	if err != nil {
		failure(w, err)
		return
	}
	// A successful account switch invalidates the previously presented
	// session. Never send the new token if revocation unexpectedly fails.
	if oldToken != "" {
		if err := h.service.Logout(r.Context(), oldToken); err != nil && !errors.Is(err, application.ErrUnauthenticated) {
			_ = h.service.Logout(r.Context(), result.Token)
			failure(w, err)
			return
		}
	}
	clearCookie(w, loginCookie)
	setCookie(w, sessionCookie, result.Token, result.Session.ExpiresAt)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// AuthenticateRequest is the shared boundary for subsequent character API
// handlers. Mutating handlers must additionally check SameOrigin.
func (h *Handler) AuthenticateRequest(r *http.Request) (application.UserSession, error) {
	token, ok := cookie(r, sessionCookie)
	if !ok || token == "" {
		return application.UserSession{}, application.ErrUnauthenticated
	}
	return h.service.Authenticate(r.Context(), token)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	session, err := h.AuthenticateRequest(r)
	if err != nil {
		failure(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(struct {
		OwnerID   string    `json:"ownerId"`
		ExpiresAt time.Time `json:"expiresAt"`
	}{session.OwnerID, session.ExpiresAt.UTC()})
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodPost) {
		return
	}
	if !h.SameOrigin(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	token, ok := cookie(r, sessionCookie)
	if !ok {
		failure(w, application.ErrUnauthenticated)
		return
	}
	if token != "" {
		if err := h.service.Logout(r.Context(), token); err != nil && !errors.Is(err, application.ErrUnauthenticated) {
			failure(w, err)
			return
		}
	}
	clearCookie(w, sessionCookie)
	clearCookie(w, loginCookie)
	w.WriteHeader(http.StatusNoContent)
}

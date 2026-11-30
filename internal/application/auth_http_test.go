package application

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestAuthHTTPFlow(t *testing.T) {
	db, _ := postgresFixture(t)
	now := time.Now().UTC().Truncate(time.Second)
	provider := &fakeIdentity{subject: "subject"}
	service := NewAuthService(NewPostgresAuthStore(db), provider, func() time.Time { return now })
	h, err := NewAuthHTTP(service, "https://app.example", false)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	h.Register(mux)
	mux.Handle("/characters", h.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := OwnerFromContext(r.Context())
		if !ok {
			t.Error("missing owner")
		}
		authJSON(w, id)
	})))
	call := func(method, path, origin string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://app.example"+path, nil)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		r.Header.Set("X-Owner-ID", "untrusted")
		for _, c := range cookies {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if w := call("POST", "/auth/login", "https://other.example"); w.Code != 403 {
		t.Fatal("cross-origin login", w.Code)
	}
	if w := call("GET", "/auth/me", ""); w.Code != 401 {
		t.Fatal("anonymous session", w.Code)
	}
	w := call("POST", "/auth/login", "https://app.example")
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("login failed", w.Code)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("expected browser cookie")
	}
	browser := cookies[0]
	if browser.Name != "__Host-hb_login" || !browser.Secure || !browser.HttpOnly || browser.Domain != "" || browser.Path != "/" || browser.SameSite != http.SameSiteLaxMode {
		t.Fatal("unsafe browser cookie")
	}
	path := "/auth/callback?" + url.Values{"state": {provider.state}, "code": {"valid"}}.Encode()
	if w := call("GET", path, ""); w.Code != 400 {
		t.Fatal("missing browser binding", w.Code)
	}
	w = call("GET", path, "", browser)
	if w.Code != 303 || w.Header().Get("Location") != "/" {
		t.Fatal("callback failed", w.Code)
	}
	var session *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == "__Host-hb_session" {
			session = c
		}
	}
	if session == nil || !session.Secure || !session.HttpOnly || session.Domain != "" || session.Path != "/" || session.SameSite != http.SameSiteLaxMode {
		t.Fatal("unsafe session cookie")
	}
	if w := call("GET", path, "", browser); w.Code != 401 {
		t.Fatal("replayed callback", w.Code)
	}
	if w := call("GET", "/auth/me", "", session); w.Code != 200 || strings.Contains(w.Body.String(), session.Value) || strings.Contains(w.Body.String(), "subject") {
		t.Fatal("invalid me response", w.Code)
	}
	if w := call("POST", "/characters", "", session); w.Code != 403 {
		t.Fatal("missing origin allowed", w.Code)
	}
	if w := call("POST", "/characters", "https://app.example", session); w.Code != 200 || strings.Contains(w.Body.String(), "untrusted") {
		t.Fatal("trusted owner not used", w.Code)
	}
	if w := call("GET", "/characters", "", session, session); w.Code != 401 {
		t.Fatal("ambiguous session accepted", w.Code)
	}
	// A second successful login replaces the current browser session.
	w = call("POST", "/auth/login", "https://app.example", session)
	browser = w.Result().Cookies()[0]
	path = "/auth/callback?" + url.Values{"state": {provider.state}, "code": {"valid"}}.Encode()
	w = call("GET", path, "", browser, session)
	if w.Code != 303 {
		t.Fatal("second login failed", w.Code)
	}
	old := session
	for _, c := range w.Result().Cookies() {
		if c.Name == "__Host-hb_session" {
			session = c
		}
	}
	if session.Value == old.Value || call("GET", "/auth/me", "", old).Code != 401 {
		t.Fatal("old session not revoked")
	}
	if w := call("POST", "/auth/logout", "https://other.example", session); w.Code != 403 {
		t.Fatal("cross-origin logout", w.Code)
	}
	if w := call("POST", "/auth/logout", "https://app.example", session); w.Code != 204 {
		t.Fatal("logout failed", w.Code)
	}
	if w := call("GET", "/auth/me", "", session); w.Code != 401 {
		t.Fatal("revoked session accepted", w.Code)
	}
}

func TestAuthOriginConfiguration(t *testing.T) {
	for _, origin := range []string{"http://app.example", "https://app.example/path", "https://app.example?x=1", "https://user@app.example", "https://app.example#x", "http://localhost:8080"} {
		if _, err := validateOrigin(origin, false); err == nil {
			t.Fatal("invalid production origin accepted", origin)
		}
	}
	if _, err := validateOrigin("https://app.example", false); err != nil {
		t.Fatal(err)
	}
	if _, err := validateOrigin("http://localhost:8080", true); err != nil {
		t.Fatal(err)
	}
	if _, err := validateOrigin("http://app.example", true); err == nil {
		t.Fatal("non-loopback HTTP accepted")
	}
}

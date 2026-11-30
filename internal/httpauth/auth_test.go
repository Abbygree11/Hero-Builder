package httpauth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Abbygree11/Hero-Builder/internal/application"
)

const testOrigin = "https://hero.example"

var expiry = time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

type fakeService struct {
	starts, completes int
	revoked           []string
	used              bool
	failRevoke        bool
}

func (f *fakeService) Start(context.Context) (application.LoginStart, error) {
	f.starts++
	return application.LoginStart{URL: "https://accounts.google.com/example?state=state", BrowserToken: "binding", ExpiresAt: expiry}, nil
}

func (f *fakeService) Complete(_ context.Context, state, binding, code string) (application.LoginResult, error) {
	f.completes++
	if f.used || state != "state" || binding != "binding" || code != "code" {
		return application.LoginResult{}, application.ErrUnauthenticated
	}
	f.used = true
	return application.LoginResult{Token: "new-token", Session: application.UserSession{OwnerID: "owner", ExpiresAt: expiry}}, nil
}

func (f *fakeService) Authenticate(_ context.Context, token string) (application.UserSession, error) {
	if token != "new-token" {
		return application.UserSession{}, application.ErrUnauthenticated
	}
	for _, v := range f.revoked {
		if v == token {
			return application.UserSession{}, application.ErrUnauthenticated
		}
	}
	return application.UserSession{OwnerID: "owner", ExpiresAt: expiry}, nil
}

func (f *fakeService) Logout(_ context.Context, token string) error {
	f.revoked = append(f.revoked, token)
	if f.failRevoke && token == "old-token" {
		return errors.New("private database error")
	}
	return nil
}

func setup(t *testing.T) (*http.ServeMux, *fakeService) {
	t.Helper()
	f := &fakeService{}
	h, err := New(f, testOrigin)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	h.Register(mux)
	return mux, f
}

func request(mux *http.ServeMux, method, path, origin string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, testOrigin+path, nil)
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}

func findCookie(t *testing.T, w *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			if !c.HttpOnly || !c.Secure || c.Path != "/" || c.Domain != "" || c.SameSite != http.SameSiteLaxMode {
				t.Fatalf("unsafe cookie: %+v", c)
			}
			return c
		}
	}
	t.Fatalf("missing cookie %s", name)
	return nil
}

func TestAuthFlow(t *testing.T) {
	mux, f := setup(t)
	w := request(mux, "POST", "/auth/login", testOrigin)
	if w.Code != 303 || f.starts != 1 || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("login: %d", w.Code)
	}
	binding := findCookie(t, w, loginCookie)
	if binding.Value != "binding" || !binding.Expires.Equal(expiry) {
		t.Fatal("bad binding")
	}
	w = request(mux, "GET", "/auth/callback?state=state&code=code", "", binding, &http.Cookie{Name: sessionCookie, Value: "old-token"})
	if w.Code != 303 || w.Header().Get("Location") != "/" || len(f.revoked) != 1 || f.revoked[0] != "old-token" {
		t.Fatalf("callback: %d, revoked %v", w.Code, f.revoked)
	}
	session := findCookie(t, w, sessionCookie)
	if session.Value != "new-token" || findCookie(t, w, loginCookie).MaxAge >= 0 {
		t.Fatal("bad session or binding not cleared")
	}
	w = request(mux, "GET", "/auth/me", "", session)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"ownerId":"owner"`) || strings.Contains(w.Body.String(), "new-token") {
		t.Fatalf("me: %d %s", w.Code, w.Body.String())
	}
	w = request(mux, "GET", "/auth/callback?state=state&code=code", "", binding)
	if w.Code != 401 || len(w.Result().Cookies()) != 0 {
		t.Fatal("replay accepted")
	}
	w = request(mux, "POST", "/auth/logout", testOrigin, session)
	if w.Code != 204 || findCookie(t, w, sessionCookie).MaxAge >= 0 {
		t.Fatal("logout failed")
	}
	if w := request(mux, "GET", "/auth/me", "", session); w.Code != 401 {
		t.Fatal("revoked session accepted")
	}
}

func TestRejectInvalidRequests(t *testing.T) {
	mux, f := setup(t)
	for _, origin := range []string{"", "null", "https://evil.example", testOrigin + ".evil.example"} {
		for _, path := range []string{"/auth/login", "/auth/logout"} {
			if w := request(mux, "POST", path, origin); w.Code != 403 {
				t.Fatalf("%s origin %q: %d", path, origin, w.Code)
			}
		}
	}
	if w := request(mux, "GET", "/auth/login", testOrigin); w.Code != 405 {
		t.Fatal("GET login accepted")
	}
	b := &http.Cookie{Name: loginCookie, Value: "binding"}
	for _, path := range []string{
		"/auth/callback?state=state&state=state&code=code",
		"/auth/callback?state=state&code=code&error=denied",
		"/auth/callback?state=state",
	} {
		if w := request(mux, "GET", path, "", b); w.Code != 401 {
			t.Fatalf("invalid callback: %d", w.Code)
		}
	}
	if w := request(mux, "HEAD", "/auth/callback?state=state&code=code", "", b); w.Code != 405 {
		t.Fatal("HEAD callback accepted")
	}
	if w := request(mux, "GET", "/auth/callback?state=state&code=code", "", b, b); w.Code != 401 {
		t.Fatal("duplicate binding accepted")
	}
	if f.starts != 0 || f.completes != 0 || len(f.revoked) != 0 {
		t.Fatal("invalid request reached service")
	}
	if w := request(mux, "GET", "/auth/me", ""); w.Code != 401 {
		t.Fatal("anonymous me accepted")
	}
}

func TestSwitchFailureDoesNotExposeToken(t *testing.T) {
	mux, f := setup(t)
	f.failRevoke = true
	w := request(mux, "GET", "/auth/callback?state=state&code=code", "",
		&http.Cookie{Name: loginCookie, Value: "binding"},
		&http.Cookie{Name: sessionCookie, Value: "old-token"})
	if w.Code != 503 || len(w.Result().Cookies()) != 0 || strings.Contains(w.Body.String(), "private database error") ||
		len(f.revoked) != 2 || f.revoked[1] != "new-token" {
		t.Fatalf("unsafe failure: %d %s %v", w.Code, w.Body.String(), f.revoked)
	}
}

func TestConfiguration(t *testing.T) {
	for _, origin := range []string{"", "http://hero.example", testOrigin + "/", testOrigin + "?x=1", "https://user@hero.example", testOrigin + "#fragment"} {
		if _, err := New(&fakeService{}, origin); err == nil {
			t.Fatalf("accepted %q", origin)
		}
	}
}

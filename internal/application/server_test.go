package application

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testServerConfig() ServerConfig {
	return ServerConfig{
		Addr:         "127.0.0.1:8080",
		Origin:       "https://app.example",
		DatabaseDSN:  "test-dsn",
		ClientID:     "test-client",
		ClientSecret: "test-secret",
	}
}

func TestServerConfig(t *testing.T) {
	env := map[string]string{
		"HB_ORIGIN":               "https://app.example",
		"HB_DATABASE_DSN":         "test-dsn",
		"HB_GOOGLE_CLIENT_ID":     "test-client",
		"HB_GOOGLE_CLIENT_SECRET": "test-secret",
	}
	c, err := LoadServerConfig(func(key string) string { return env[key] })
	if err != nil || c.Addr != "127.0.0.1:8080" || c.Development {
		t.Fatal("invalid default config", err)
	}
	for _, addr := range []string{":8080", "0.0.0.0:8080", "[::]:8080", "localhost:8080", "192.0.2.1:8080", "127.0.0.1:0"} {
		c := testServerConfig()
		c.Addr = addr
		if err := c.Validate(); err == nil {
			t.Fatal("unsafe bind accepted", addr)
		}
	}
	c.Origin = "http://localhost:8080"
	if c.Validate() == nil {
		t.Fatal("implicit development accepted")
	}
	c.Development = true
	if err := c.Validate(); err != nil {
		t.Fatal("loopback development rejected", err)
	}
	c.Origin = "http://localhost:8081"
	if c.Validate() == nil {
		t.Fatal("mismatched development port accepted")
	}
	env["HB_DEVELOPMENT"] = "yes"
	if _, err := LoadServerConfig(func(key string) string { return env[key] }); err == nil {
		t.Fatal("invalid boolean accepted")
	}
	delete(env, "HB_DEVELOPMENT")
	delete(env, "HB_GOOGLE_CLIENT_SECRET")
	if _, err := LoadServerConfig(func(key string) string { return env[key] }); err == nil {
		t.Fatal("missing credential accepted")
	}
}

func TestStarterPreviewConfig(t *testing.T) {
	c := testServerConfig()
	c.StarterPreview = true
	if c.Validate() == nil {
		t.Fatal("preview enabled outside development")
	}
	c.Development = true
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestServerAssembly(t *testing.T) {
	db, _ := postgresFixture(t)
	c := testServerConfig()
	srv, err := NewServer(c, db, &fakeIdentity{subject: "subject"})
	if err != nil {
		t.Fatal(err)
	}
	if srv.ReadHeaderTimeout != 5*time.Second || srv.WriteTimeout == 0 || srv.MaxHeaderBytes == 0 || srv.Addr != c.Addr {
		t.Fatal("unsafe server configuration")
	}
	call := func(method, path, host string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, c.Origin+path, nil)
		r.Host = host
		w := httptest.NewRecorder()
		srv.Handler.ServeHTTP(w, r)
		return w
	}
	for _, tc := range []struct {
		method string
		path   string
		host   string
		status int
	}{
		{"GET", "/healthz", "app.example", 204},
		{"GET", "/readyz", "app.example", 204},
		{"GET", "/", "app.example", 200},
		{"GET", "/auth/me", "app.example", 401},
		{"GET", "/api/v4/characters/char", "app.example", 401},
		{"GET", "/api/v5/characters/char/starter-preview", "app.example", 404},
		{"GET", "/api/v5/characters/char/starter-preview/media", "app.example", 404},
		{"GET", "/api/v5/creator/catalog/2024", "app.example", 404},
		{"POST", "/api/v5/creator/preview", "app.example", 404},
		{"POST", "/api/v5/creator/confirm", "app.example", 404},
		{"POST", "/auth/login", "app.example", 403},
		{"GET", "/healthz", "other.example", 400},
		{"GET", "/unknown", "app.example", 404},
	} {
		w := call(tc.method, tc.path, tc.host)
		if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s %s: got %d want %d", tc.method, tc.path, w.Code, tc.status)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	w := call(http.MethodGet, "/readyz", "app.example")
	if w.Code != 503 || strings.Contains(w.Body.String(), "database") {
		t.Fatal("readiness did not fail safely")
	}
	if w := call(http.MethodGet, "/healthz", "app.example"); w.Code != 204 {
		t.Fatal("liveness depends on database")
	}
}

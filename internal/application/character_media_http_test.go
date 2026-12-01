package application

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Abbygree11/Hero-Builder/internal/media"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestCharacterMediaHTTP(t *testing.T) {
	db, _ := postgresFixture(t)
	ctx := context.Background()
	provider := &fakeIdentity{subject: "media-owner"}
	auth := NewAuthService(NewPostgresAuthStore(db), provider, time.Now)
	login := func(subject string) (string, *http.Cookie) {
		t.Helper()
		provider.subject = subject
		a, err := auth.Start(ctx)
		if err != nil {
			t.Fatal(err)
		}
		session, err := auth.Complete(ctx, provider.state, a.BrowserToken, "valid")
		if err != nil {
			t.Fatal(err)
		}
		return session.Session.OwnerID, &http.Cookie{Name: "__Host-hb_session", Value: session.Token}
	}
	owner, first := login("media-owner")
	_, second := login("media-other")
	const id = "hero-media-http"
	d := completeApplicationDraft(ruleset.DnD2024)
	service := New(NewPostgresStore(db))
	if _, err := service.CreateBuilderDraft(ctx, owner, "create", id, "Hero", d); err != nil {
		t.Fatal(err)
	}
	const origin = "https://app.example"
	h, err := NewAuthHTTP(auth, origin, false)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	registerCharacterMedia(mux, h, NewCharacterMediaStore(db))
	const root = "/api/v5/characters/" + id + "/starter-preview/media"
	const slot = root + "/slots/portrait/0"
	call := func(method, path, op, revision, requestOrigin, mime string, body []byte, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, origin+path, bytes.NewReader(body))
		r.Header.Set("Origin", requestOrigin)
		r.Header.Set("X-HB-Operation-ID", op)
		r.Header.Set("X-HB-Media-Revision", revision)
		r.Header.Set("Content-Type", mime)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int) {
		t.Helper()
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("status %d want %d", w.Code, status)
		}
	}
	check(call("GET", root, "", "", "", "", nil, first), 404)
	init := StarterVerificationCommand{OperationID: "init", ExpectedRevision: 1, Profile: d.Progression.Profile, Kind: InitializeStarter}
	if _, err := service.ExecuteStarterForVerification(ctx, owner, id, init); err != nil {
		t.Fatal(err)
	}
	png := mediaTestPNG(t, 12)
	check(call("GET", root, "", "", "", "", nil, nil), 401)
	check(call("GET", root, "", "", "", "", nil, second), 404)
	check(call("PUT", slot, "put", "0", "https://other.example", "image/png", png, first), 403)
	check(call("PUT", slot, "put", "0", origin, "image/png", png, second), 404)
	check(call("PUT", slot, "put", "00", origin, "image/png", png, first), 400)
	check(call("PUT", slot, "put", "0", origin, "image/svg+xml", png, first), 415)
	check(call("PUT", slot, "put", "0", origin, "image/png", []byte("<svg/>"), first), 400)
	check(call("PUT", slot, "put", "0", origin, "image/png", make([]byte, media.MaxImageBytes+1), first), 413)
	check(call("PUT", slot, "put", "0", origin, "image/png", png, first), 200)
	check(call("PUT", slot, "put", "0", origin, "image/png", png, first), 200)
	check(call("PUT", slot, "stale", "0", origin, "image/png", png, first), 409)
	w := call("GET", root, "", "", "", "", nil, first)
	check(w, 200)
	var v MediaManifest
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || v.OwnerID != owner || v.Revision != "1" || len(v.Assets) != 1 {
		t.Fatal(v, err)
	}
	asset := root + "/assets/" + v.Assets[0].ID
	check(call("GET", asset, "", "", "", "", nil, second), 404)
	w = call("GET", asset, "", "", "", "", nil, first)
	check(w, 200)
	if w.Header().Get("X-HB-Media-Owner") != owner || w.Header().Get("Content-Type") != "image/png" || w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Cross-Origin-Resource-Policy") != "same-origin" {
		t.Fatal("unsafe image headers")
	}
	if _, err := media.NormalizeRaster(w.Body.Bytes()); err != nil {
		t.Fatal("invalid served image", err)
	}
	check(call("DELETE", slot, "remove", "1", origin, "", []byte("x"), first), 400)
	check(call("DELETE", slot, "remove", "1", origin, "", nil, first), 200)
	check(call("DELETE", slot, "remove", "1", origin, "", nil, first), 200)
	check(call("GET", asset, "", "", "", "", nil, first), 404)
	sheet, err := service.LoadStarterForVerification(ctx, owner, id)
	if err != nil || sheet.Revision != 2 {
		t.Fatal("media changed gameplay revision", err)
	}
}

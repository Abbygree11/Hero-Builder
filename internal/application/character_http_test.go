package application

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStrictAPIJSON(t *testing.T) {
	for _, raw := range []string{
		`{"x":"\ud800"}`,
		`{"x":"\udc00"}`,
		`{"x":"\ud800\u0041"}`,
		`{"x":"\u0000"}`,
		`{"x":"\ud800"`,
	} {
		if validAPIJSON([]byte(raw)) {
			t.Fatalf("accepted invalid JSON: %s", raw)
		}
	}
	for _, raw := range []string{`{"x":"\ud83d\ude00"}`, `{"x":"\\ud800"}`, `{"x":"hello"}`} {
		if !validAPIJSON([]byte(raw)) {
			t.Fatalf("rejected valid JSON: %s", raw)
		}
	}
	for _, raw := range []string{`{"x":1,"x":2}`, `{"X":1}`, `{"x":null}`, `{"x":1} {}`, `[]`} {
		if _, err := apiObject([]byte(raw), "x"); err == nil {
			t.Fatalf("accepted invalid object: %s", raw)
		}
	}
}

func TestAPICommandDecimal(t *testing.T) {
	raw := `{"operationId":"op","expectedRevision":"1","version":4,"profile":{"systemId":"dnd5e","editionId":"legacy","rulesetVersion":"hb-010d"},"kind":"set_temporary_hp","value":"9007199254740993"}`
	c, err := decodeAPICommand([]byte(raw))
	if err != nil || c.Value != 9007199254740993 {
		t.Fatal(c, err)
	}
	for _, bad := range []string{
		strings.Replace(raw, `"version":4`, `"version":3`, 1),
		strings.Replace(raw, `"editionId":"legacy"`, `"editionId":"2024"`, 1),
		strings.Replace(raw, `"editionId":"legacy"`, `"editionId":"legacy","editionId":"legacy"`, 1),
		strings.Replace(raw, `"editionId":"legacy",`, "", 1),
	} {
		if _, err := decodeAPICommand([]byte(bad)); err == nil {
			t.Fatal("accepted invalid profile", bad)
		}
	}
	for _, value := range []string{`9007199254740993`, `"01"`, `"-0"`, `"9223372036854775808"`, `null`} {
		bad := strings.Replace(raw, `"9007199254740993"`, value, 1)
		if _, err := decodeAPICommand([]byte(bad)); err == nil {
			t.Fatal("accepted invalid value", value)
		}
	}
}

func TestCharacterHTTP(t *testing.T) {
	db, _ := postgresFixture(t)
	ctx := context.Background()
	p := &fakeIdentity{subject: "first"}
	auth := NewAuthService(NewPostgresAuthStore(db), p, time.Now)
	login := func(subject string) *http.Cookie {
		t.Helper()
		p.subject = subject
		a, err := auth.Start(ctx)
		if err != nil {
			t.Fatal(err)
		}
		res, err := auth.Complete(ctx, p.state, a.BrowserToken, "valid")
		if err != nil {
			t.Fatal(err)
		}
		return &http.Cookie{Name: "__Host-hb_session", Value: res.Token}
	}
	first, second := login("first"), login("second")
	h, err := NewAuthHTTP(auth, "https://app.example", false)
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewCharacterHTTP(New(NewPostgresStore(db)), h)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	api.Register(mux)
	call := func(method, path, body, origin string, c *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://app.example"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		r.Header.Set("X-Owner-ID", "other")
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	doc, err := character.EncodeWireV4(testDocument())
	if err != nil {
		t.Fatal(err)
	}
	create := `{"operationId":"create","document":` + string(doc) + "}"
	const base = "/api/v4/characters"
	const origin = "https://app.example"
	check := func(w *httptest.ResponseRecorder, status int, fragment string) {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), fragment) {
			t.Fatalf("status %d want %d, body %s", w.Code, status, w.Body.String())
		}
	}
	check(call("POST", base, create, origin, nil), 401, "")
	check(call("POST", base, create, "https://other.example", first), 403, "")
	check(call("POST", base, create, origin, first), 200, `"revision":"1"`)
	check(call("GET", base+"/char", "", "", second), 404, "not_found")
	check(call("GET", base+"/char", "", "", first), 200, `"revision":"1"`)
	cmd := `{"operationId":"spend","expectedRevision":"1","version":4,"profile":{"systemId":"dnd5e","editionId":"legacy","rulesetVersion":"hb-010d"},"kind":"spend_resource","poolId":"pool","value":"1"}`
	path := base + "/char/commands"
	check(call("POST", path, cmd, origin, second), 404, "not_found")
	check(call("POST", path, cmd, origin, first), 200, `"revision":"2"`)
	check(call("POST", path, cmd, origin, first), 200, `"revision":"2"`)
	changed := strings.Replace(cmd, `"value":"1"`, `"value":"2"`, 1)
	check(call("POST", path, changed, origin, first), 409, "operation_reuse")
	stale := strings.Replace(cmd, "spend\"", "other\"", 1)
	check(call("POST", path, stale, origin, first), 409, `"currentRevision":"2"`)
	check(call("POST", path, strings.Repeat("x", 16385), origin, first), 413, "body_too_large")
	check(call("POST", base, create, origin, first), 200, `"revision":"1"`)
	check(call("GET", base+"/char", "", "", first), 200, `"remaining":"2"`)
	event := `{"operationId":"time","expectedRevision":"2","version":4,"profile":{"systemId":"dnd5e","editionId":"legacy","rulesetVersion":"hb-010d"},"event":{"sequence":"1","kind":"game_seconds","key":"","amount":"60"}}`
	eventPath := base + "/char/lifecycle-events"
	check(call("POST", eventPath, event, origin, nil), 401, "")
	check(call("POST", eventPath, event, "https://other.example", first), 403, "")
	check(call("POST", eventPath, event, origin, second), 404, "not_found")
	check(call("POST", eventPath, strings.Repeat("x", 16385), origin, first), 413, "body_too_large")
	check(call("POST", eventPath, event, origin, first), 200, `"sequence":"1"`)
	check(call("POST", eventPath, event, origin, first), 200, `"revision":"3"`)
	check(call("POST", eventPath, strings.Replace(event, `"amount":"60"`, `"amount":"61"`, 1), origin, first), 409, "operation_reuse")
	check(call("POST", eventPath, strings.Replace(event, `"time"`, `"new"`, 1), origin, first), 409, "revision_conflict")
	check(call("GET", base+"/char", "", "", first), 200, `"revision":"3"`)
	zero := `{"operationId":"zero","expectedRevision":"3","version":4,"profile":{"systemId":"dnd5e","editionId":"legacy","rulesetVersion":"hb-010d"},"kind":"set_current_hp","value":"0"}`
	check(call("POST", path, zero, origin, first), 200, `"status":"unstable"`)
	life := `{"operationId":"save","expectedRevision":"4","version":4,"profile":{"systemId":"dnd5e","editionId":"legacy","rulesetVersion":"hb-010d"},"kind":"death_save","face":10,"total":"10"}`
	lifePath := base + "/char/life-events"
	check(call("POST", lifePath, life, origin, nil), 401, "")
	check(call("POST", lifePath, life, "https://other.example", first), 403, "")
	check(call("POST", lifePath, life, origin, second), 404, "not_found")
	check(call("POST", lifePath, life, origin, first), 200, `"successes":1`)
	check(call("POST", lifePath, life, origin, first), 200, `"revision":"5"`)
	check(call("POST", lifePath, strings.Replace(life, `"total":"10"`, `"total":"11"`, 1), origin, first), 409, "operation_reuse")
	stabilize := `{"operationId":"stable","expectedRevision":"5","version":4,"profile":{"systemId":"dnd5e","editionId":"legacy","rulesetVersion":"hb-010d"},"kind":"stabilize"}`
	check(call("POST", lifePath, stabilize, origin, first), 200, `"status":"stable"`)
	recoverHP := strings.Replace(strings.Replace(strings.Replace(zero, `"zero"`, `"recover"`, 1), `"expectedRevision":"3"`, `"expectedRevision":"6"`, 1), `"value":"0"`, `"value":"3"`, 1)
	check(call("POST", path, recoverHP, origin, first), 200, `"status":"active"`)
	rest := `{"operationId":"rest","expectedRevision":"7","version":4,"profile":{"systemId":"dnd5e","editionId":"legacy","rulesetVersion":"hb-010d"},"sequence":"2","kind":"long_rest","rolls":[],"inputs":[]}`
	restPath := base + "/char/rests"
	check(call("POST", restPath, rest, origin, nil), 401, "")
	check(call("POST", restPath, rest, "https://other.example", first), 403, "")
	check(call("POST", restPath, rest, origin, second), 404, "not_found")
	check(call("POST", restPath, rest, origin, first), 200, `"current":"12"`)
	check(call("POST", restPath, rest, origin, first), 200, `"revision":"8"`)
	check(call("GET", base+"/char", "", "", first), 200, `"sequence":"2"`)
	draft, err := character.EncodeBuilderDraft(applicationBuilderDraft(ruleset.DnD2024))
	if err != nil {
		t.Fatal(err)
	}
	builder := "/api/v5/characters"
	creation := `{"version":5,"operationId":"create","id":"draft","name":"Builder","draft":` + string(draft) + "}"
	replacement := `{"version":5,"operationId":"edit","expectedRevision":"1","name":"Changed","draft":` + string(draft) + "}"
	check(call("POST", builder, creation, origin, nil), 401, "")
	check(call("POST", builder, creation, "https://other.example", first), 403, "")
	check(call("POST", builder, creation, origin, first), 200, `"status":"draft"`)
	check(call("GET", builder+"/draft", "", "", second), 404, "not_found")
	check(call("GET", builder+"/draft", "", "", first), 200, `"revision":"1"`)
	check(call("GET", builder+"/char", "", "", first), 404, "not_found")
	check(call("GET", base+"/draft", "", "", first), 404, "not_found")
	check(call("PUT", builder+"/draft/draft", replacement, "https://other.example", first), 403, "")
	check(call("PUT", builder+"/draft/draft", replacement, origin, second), 404, "not_found")
	check(call("PUT", builder+"/draft/draft", replacement, origin, first), 200, `"revision":"2"`)
	check(call("PUT", builder+"/draft/draft", replacement, origin, first), 200, `"revision":"2"`)
	check(call("PUT", builder+"/draft/draft", strings.Replace(replacement, "Changed", "Different", 1), origin, first), 409, "operation_reuse")
	check(call("PUT", builder+"/draft/draft", strings.Replace(replacement, `"edit"`, `"stale"`, 1), origin, first), 409, "revision_conflict")
	check(call("PUT", builder+"/draft/draft", strings.Replace(replacement, `"expectedRevision":"1"`, `"expectedRevision":1`, 1), origin, first), 400, "invalid_request")
	check(call("POST", builder, strings.Replace(creation, `"id":"draft"`, `"id":"draft","session":{}`, 1), origin, first), 400, "invalid_request")
	check(call("POST", builder, strings.Repeat("x", character.MaxBuilderDraftBytes+4097), origin, first), 413, "body_too_large")
	check(call("GET", builder+"/draft", "", "", first), 200, `"name":"Changed"`)
	check(call("GET", base+"/char", "", "", first), 200, `"revision":"8"`)
}

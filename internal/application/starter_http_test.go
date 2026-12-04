package application

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestPreviewStrictPayload(t *testing.T) {
	for _, raw := range []string{
		`{"d20":true,"advantage":false,"disadvantage":false,"count":0,"sides":0,"flat":"0","extra":1}`,
		`{"d20":true,"advantage":false,"disadvantage":false,"count":0,"sides":0,"flat":0}`,
		`{"d20":true,"advantage":false,"disadvantage":false,"count":0,"sides":0,"flat":"0","d20Faces":[null]}`,
		`{"d20":true,"advantage":false,"disadvantage":false,"count":0,"sides":0,"flat":"0","d20Faces":[1.0]}`,
	} {
		if _, _, err := previewFreeRoll(json.RawMessage(raw)); err == nil {
			t.Fatal("accepted malformed roll", raw)
		}
	}
	if _, _, err := previewWeapon(json.RawMessage(`{"confirmed":true,"itemId":"x","mode":"melee","hands":1,"distance":5,"advantage":false,"disadvantage":false,"targetId":"other"}`)); err == nil {
		t.Fatal("accepted target identity")
	}
}

func TestStarterPreviewHTTP(t *testing.T) {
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
	api.RegisterStarterPreview(mux)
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
	check := func(w *httptest.ResponseRecorder, status int, fragment string) {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), fragment) {
			t.Fatalf("status %d want %d, body %s", w.Code, status, w.Body.String())
		}
	}
	const origin = "https://app.example"
	const base = "/api/v5/characters"
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		id := "preview-" + string(edition)
		d := completeApplicationDraft(edition)
		draft, err := character.EncodeBuilderDraft(d)
		if err != nil {
			t.Fatal(err)
		}
		profile, err := json.Marshal(d.Progression.Profile)
		if err != nil {
			t.Fatal(err)
		}
		cmd := func(op, rev, kind, payload string) string {
			return `{"version":1,"operationId":"` + op + `","expectedRevision":"` + rev + `","profile":` + string(profile) + `,"kind":"` + kind + `","payload":` + payload + `}`
		}
		create := `{"version":5,"operationId":"create","id":"` + id + `","name":"Hero","draft":` + string(draft) + `}`
		check(call("POST", base, create, origin, first), 200, `"revision":"1"`)
		sheet := base + "/" + id + "/starter-preview"
		path := sheet + "/commands"
		init := cmd("init", "1", "initialize", `{"confirmed":true}`)
		check(call("GET", sheet, "", "", first), 404, "not_found")
		check(call("POST", path, init, origin, nil), 401, "")
		check(call("POST", path, init, "https://other.example", first), 403, "")
		check(call("POST", path, init, origin, second), 404, "not_found")
		check(call("POST", path, init, origin, first), 200, `"coverage":"starter_partial"`)
		check(call("GET", sheet, "", "", second), 404, "not_found")
		check(call("GET", sheet, "", "", first), 200, `"revision":"2"`)
		check(call("GET", sheet, "", "", first), 200, `"acquisitions":[`)
		check(call("POST", path, init, origin, first), 200, `"revision":"2"`)
		free := cmd("roll", "2", "free_roll", `{"d20":true,"advantage":false,"disadvantage":false,"count":0,"sides":0,"flat":"3"}`)
		rolled := call("POST", path, free, origin, first)
		check(rolled, 200, `"source":"digital"`)
		replay := call("POST", path, free, origin, first)
		if replay.Code != 200 || replay.Body.String() != rolled.Body.String() {
			t.Fatal("replay changed digital result", replay.Body.String())
		}
		check(call("POST", path, strings.Replace(free, `"flat":"3"`, `"flat":"4"`, 1), origin, first), 409, "operation_reuse")
		check(call("POST", path, cmd("stale", "2", "tracking", `{"confirmed":true,"mode":"tracked"}`), origin, first), 409, `"currentRevision":"3"`)
		check(call("POST", path, cmd("track", "3", "tracking", `{"confirmed":true,"mode":"tracked"}`), origin, first), 200, `"phase":"not_started"`)
		check(call("POST", path, cmd("bad", "4", "start_turn", `{"confirmed":true,"sequence":"1","movement":25,"owner":"other"}`), origin, first), 400, "invalid_request")
		check(call("POST", path, cmd("turn", "4", "start_turn", `{"confirmed":true,"sequence":"1","movement":25}`), origin, first), 200, `"phase":"own_turn"`)
		check(call("POST", path, cmd("spend", "5", "spend_action", `{"confirmed":true,"cost":"attack_part","distance":0}`), origin, first), 200, `"attacksRemaining":0`)
		check(call("POST", path, cmd("end", "6", "end_turn", `{"confirmed":true}`), origin, first), 200, `"phase":"between_turns"`)
		check(call("POST", path, strings.Repeat("x", 65537), origin, first), 413, "body_too_large")
		check(call("GET", sheet, "", "", first), 200, `"revision":"7"`)
		check(call("POST", path, cmd("rest-tracked", "7", "rest", `{"confirmed":true,"event":"long_rest","sequence":"1","seconds":"28800"}`), origin, first), 400, "invalid_request")
		check(call("POST", path, cmd("leave", "7", "tracking", `{"confirmed":true,"mode":"untracked"}`), origin, first), 200, `"revision":"8"`)
		restPayload := `{"confirmed":true,"event":"long_rest","sequence":"1","seconds":"28800"}`
		restPreview := func(revision string) string {
			return `{"version":1,"expectedRevision":"` + revision + `","profile":` + string(profile) + `,"payload":` + restPayload + `}`
		}
		check(call("POST", sheet+"/rest-preview", restPreview("8"), origin, second), 404, "not_found")
		check(call("POST", sheet+"/rest-preview", restPreview("7"), origin, first), 409, "revision_conflict")
		before := call("GET", sheet, "", "", first)
		previewed := call("POST", sheet+"/rest-preview", restPreview("8"), origin, first)
		check(previewed, 200, `"candidate":{`)
		again := call("POST", sheet+"/rest-preview", restPreview("8"), origin, first)
		if previewed.Body.String() != again.Body.String() || before.Body.String() != call("GET", sheet, "", "", first).Body.String() {
			t.Fatal("rest preview changed stored state")
		}
		rest := cmd("rest", "8", "rest", restPayload)
		committed := call("POST", path, rest, origin, first)
		check(committed, 200, `"revision":"9"`)
		var planned struct {
			Candidate map[string]any `json:"candidate"`
		}
		var actual map[string]any
		if err := json.Unmarshal(previewed.Body.Bytes(), &planned); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(committed.Body.Bytes(), &actual); err != nil {
			t.Fatal(err)
		}
		planned.Candidate["revision"] = actual["revision"]
		a, _ := json.Marshal(planned.Candidate)
		b, _ := json.Marshal(actual)
		if string(a) != string(b) {
			t.Fatal("committed rest differs from preview")
		}
		check(call("POST", path, rest, origin, first), 200, `"revision":"9"`)
		levelPayload := `{"confirmed":true,"level":{"classId":"fighter","hpMode":"fixed","hpRaw":0}}`
		levelPlan := `{"version":1,"expectedRevision":"9","profile":` + string(profile) + `,"payload":` + levelPayload + `}`
		check(call("POST", sheet+"/advancement-plan", levelPlan, origin, second), 404, "not_found")
		check(call("POST", sheet+"/advancement-plan", levelPlan, origin, first), 200, `"id":"hit-dice:fighter"`)
		advancePayload := `{"confirmed":true,"level":{"classId":"fighter","hpMode":"fixed","hpRaw":0},"hpResize":"preserve_missing","resourceResize":[{"poolId":"hit-dice:fighter","mode":"preserve_spent"}],"newRemaining":[{"poolId":"class:fighter:action-surge","value":"1"}]}`
		advancePreview := `{"version":1,"expectedRevision":"9","profile":` + string(profile) + `,"payload":` + advancePayload + `}`
		check(call("POST", sheet+"/advancement-preview", advancePreview, origin, second), 404, "not_found")
		check(call("POST", sheet+"/advancement-preview", advancePreview, origin, first), 200, `"level":2`)
		check(call("GET", sheet, "", "", first), 200, `"revision":"9"`)
		advance := cmd("level2", "9", "advance_level", advancePayload)
		check(call("POST", path, advance, origin, first), 200, `"level":2`)
		check(call("POST", path, advance, origin, first), 200, `"revision":"10"`)
		rollCheck := cmd("perception", "10", "check_roll", `{"checkKind":"skill","checkId":"perception","advantage":true,"disadvantage":false,"flat":"2","faces":[3,15]}`)
		checked := call("POST", path, rollCheck, origin, first)
		check(checked, 200, `"checkId":"perception"`)
		check(call("POST", path, rollCheck, origin, second), 404, "not_found")
		if replay := call("POST", path, rollCheck, origin, first); replay.Code != 200 || replay.Body.String() != checked.Body.String() {
			t.Fatal("check replay changed", replay.Body.String())
		}
		check(call("POST", path, cmd("bad-pool", "11", "correct_resource", `{"confirmed":true,"poolId":"unknown","remaining":"0"}`), origin, first), 400, "invalid_request")
		check(call("POST", path, cmd("too-many", "11", "correct_resource", `{"confirmed":true,"poolId":"hit-dice:fighter","remaining":"999"}`), origin, first), 400, "invalid_request")
		check(call("POST", path, cmd("correct", "11", "correct_resource", `{"confirmed":true,"poolId":"hit-dice:fighter","remaining":"0"}`), origin, first), 200, `"revision":"12"`)
		// Acquire a known canonical weapon in untracked mode, then preview.
		acquired := call("POST", path, cmd("buy", "12", "acquire_item", `{"confirmed":true,"catalogId":"srd-weapons","itemId":"longsword","quantity":"1","totalCp":"0"}`), origin, first)
		check(acquired, 200, `"revision":"13"`)
		var view struct {
			Weapons []struct {
				ItemID   string `json:"itemId"`
				WeaponID string `json:"weaponId"`
			} `json:"weapons"`
		}
		if err := json.Unmarshal(acquired.Body.Bytes(), &view); err != nil {
			t.Fatal(err)
		}
		var item string
		for _, weapon := range view.Weapons {
			if weapon.WeaponID == "longsword" {
				item = weapon.ItemID
			}
		}
		if item == "" {
			t.Fatal("acquired weapon absent")
		}
		preview := func(revision string) string {
			return `{"version":1,"expectedRevision":"` + revision + `","profile":` + string(profile) + `,"payload":{"confirmed":true,"itemId":"` + item + `","mode":"melee","hands":1,"distance":5,"advantage":false,"disadvantage":false}}`
		}
		previewPath := sheet + "/weapon-preview"
		check(call("POST", previewPath, preview("13"), origin, second), 404, "not_found")
		check(call("POST", previewPath, preview("12"), origin, first), 409, "revision_conflict")
		untrackedPreview := call("POST", previewPath, preview("13"), origin, first)
		check(untrackedPreview, 200, `"available":true`)
		check(untrackedPreview, 200, `"cost":"free"`)
		check(call("GET", sheet, "", "", first), 200, `"revision":"13"`)
		check(call("POST", path, cmd("track-again", "13", "tracking", `{"confirmed":true,"mode":"tracked"}`), origin, first), 200, `"revision":"14"`)
		check(call("POST", previewPath, preview("14"), origin, first), 200, `"available":false`)
		check(call("POST", path, cmd("new-turn", "14", "start_turn", `{"confirmed":true,"sequence":"1","movement":25}`), origin, first), 200, `"revision":"15"`)
		check(call("POST", previewPath, preview("15"), origin, first), 200, `"available":true`)
		check(call("POST", previewPath, preview("15"), origin, first), 200, `"available":true`)
		check(call("GET", sheet, "", "", first), 200, `"revision":"15"`)
		textCommand := cmd("bio", "15", "edit_personal_text", `{"confirmed":true,"field":"biography","text":"История героя\n<literal>"}`)
		check(call("POST", path, textCommand, origin, second), 404, "not_found")
		check(call("POST", path, textCommand, origin, first), 200, `"revision":"16"`)
		check(call("POST", path, textCommand, origin, first), 200, `"revision":"16"`)
		check(call("POST", path, cmd("stale-note", "15", "edit_personal_text", `{"confirmed":true,"field":"notes","text":"note"}`), origin, first), 409, "revision_conflict")
		check(call("POST", path, cmd("bad-text", "16", "edit_personal_text", `{"confirmed":true,"field":"unknown","text":"note"}`), origin, first), 400, "invalid_request")
		check(call("POST", path, cmd("note", "16", "edit_personal_text", `{"confirmed":true,"field":"notes","text":"Quest"}`), origin, first), 200, `"notes":"Quest"`)
		check(call("GET", sheet, "", "", first), 200, "История героя")
		check(call("GET", sheet, "", "", second), 404, "not_found")
		check(call("POST", path, cmd("clear-note", "17", "edit_personal_text", `{"confirmed":true,"field":"notes","text":""}`), origin, first), 200, `"notes":""`)
		check(call("GET", sheet, "", "", first), 200, `"revision":"18"`)
	}
}

func TestStarterRetaliationPayload(t *testing.T) {
	input, _, err := previewWeapon(json.RawMessage(`{"confirmed":true,"itemId":"x","mode":"melee","hands":1,"distance":5,"advantage":false,"disadvantage":false,"retaliation":true}`))
	if err != nil || !input.Retaliation || input.LegacyFrenzyAttack {
		t.Fatal("Retaliation selection lost in transport", input, err)
	}
	if _, _, err := previewWeapon(json.RawMessage(`{"confirmed":true,"itemId":"x","mode":"melee","hands":1,"distance":5,"advantage":false,"disadvantage":false,"retaliation":"true"}`)); err == nil {
		t.Fatal("accepted non-boolean Retaliation")
	}
}

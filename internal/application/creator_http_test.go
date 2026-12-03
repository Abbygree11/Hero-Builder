package application

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func testCreator(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	service := New(store)
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeApplicationDraft(edition)
		catalog, err := character.ProjectCreatorCatalog(d.Progression.Profile)
		if err != nil || catalog.Profile != d.Progression.Profile || len(catalog.Skills) != 18 || len(catalog.Classes) != 12 || len(catalog.Spells) < 9 {
			t.Fatal("catalog", catalog, err)
		}
		wantSource := "srd-5-1"
		if edition == ruleset.DnD2024 {
			wantSource = "srd-5-2-1"
		}
		wantSources := 1
		if edition == ruleset.DnD2014 {
			wantSources = 2
		}
		if len(catalog.Sources) != wantSources || catalog.Sources[0].ID != wantSource || catalog.Sources[0].Group != "core" || catalog.Sources[0].License != "CC-BY-4.0" {
			t.Fatal("source metadata", catalog.Sources)
		}
		if edition == ruleset.DnD2014 {
			source := catalog.Sources[1]
			if source.ID != "stds-spells" || source.Kind != "third-party" || source.License != "CC-BY-4.0" || len(catalog.SpellPackages) != 1 || catalog.SpellPackages[0].Source != source {
				t.Fatal("optional source metadata", source)
			}
		} else if len(catalog.SpellPackages) != 0 {
			t.Fatal("optional source leaked into 2024")
		}
		for _, o := range catalog.Origins {
			if o.SourceID != wantSource {
				t.Fatal("origin source", o.ID)
			}
		}
		for _, k := range catalog.Classes {
			if k.SourceID != wantSource {
				t.Fatal("class source", k.ID)
			}
		}
		for _, s := range catalog.Spells {
			if s.SourceID != wantSource {
				t.Fatal("spell source", s.ID)
			}
		}
		if edition == ruleset.DnD2024 && (catalog.OriginVersion != "v2" || catalog.Classes[0].MasteryCount != 3 || len(catalog.OriginSpells) == 0) {
			t.Fatal("2024 catalog", catalog)
		}
		c := creatorRequest{ID: "creator-" + string(edition), Name: "Hero", OperationID: "create", Draft: d, Personal: character.PersonalDetails{Biography: "История"}}
		incomplete := c
		incomplete.Draft.Choices.Skills = nil
		v, _, err := character.PrepareCreator(c.ID, c.Name, incomplete.Draft, c.Personal)
		if err != nil || v.Ready || len(v.Gaps) == 0 || v.Candidate != nil {
			t.Fatal("incomplete preview", v, err)
		}
		if _, err := service.createReadyStarter(ctx, "owner", incomplete); !errors.Is(err, ErrInvalid) {
			t.Fatal("incomplete creation", err)
		}
		v, _, err = character.PrepareCreator(c.ID, c.Name, d, c.Personal)
		if err != nil || !v.Ready || v.Candidate == nil {
			t.Fatal("ready preview", v, err)
		}
		if _, err := service.LoadStarterForVerification(ctx, "owner", c.ID); !errors.Is(err, ErrNotFound) {
			t.Fatal("preview persisted", err)
		}
		created, err := service.createReadyStarter(ctx, "owner", c)
		if err != nil || created.Revision != 1 || created.Document.Starter == nil || !created.Document.Draft.Progression.AllowMulticlass {
			t.Fatal("creation", created, err)
		}
		sheet, err := character.ProjectStarterSheet(created.Document, created.Revision)
		if err != nil || !reflect.DeepEqual(*v.Candidate, sheet) || sheet.Personal.Biography != c.Personal.Biography {
			t.Fatal("candidate mismatch", err)
		}
		replay, err := service.createReadyStarter(ctx, "owner", c)
		if err != nil || !reflect.DeepEqual(created, replay) {
			t.Fatal("receipt mismatch", err)
		}
		changed := c
		changed.Personal.Notes = "different"
		if _, err := service.createReadyStarter(ctx, "owner", changed); !errors.Is(err, ErrOperationReuse) {
			t.Fatal("changed receipt accepted", err)
		}
		if _, err := service.LoadStarterForVerification(ctx, "other", c.ID); !errors.Is(err, ErrNotFound) {
			t.Fatal("owner isolation", err)
		}
		if _, err := service.LoadBuilderDraft(ctx, "owner", c.ID); !errors.Is(err, ErrNotFound) {
			t.Fatal("created sheet exposed as draft", err)
		}
	}
}

func TestCreatorMemory(t *testing.T) { testCreator(t, NewMemoryStore()) }

func TestCreatorPostgres(t *testing.T) {
	db, _ := postgresFixture(t)
	testCreator(t, NewPostgresStore(db))
}

func TestCreatorRequest(t *testing.T) {
	d, err := character.EncodeBuilderDraft(completeApplicationDraft(ruleset.DnD2024))
	if err != nil {
		t.Fatal(err)
	}
	p := map[string]any{"version": 1, "id": "hero", "name": "Hero", "draft": json.RawMessage(d), "personal": map[string]string{"biography": "", "appearance": "", "notes": ""}}
	encode := func() []byte {
		b, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if _, err := decodeCreatorRequest(encode(), false); err != nil {
		t.Fatal(err)
	}
	p["confirmed"] = true
	p["operationId"] = "create"
	if _, err := decodeCreatorRequest(encode(), true); err != nil {
		t.Fatal(err)
	}
	p["confirmed"] = false
	if _, err := decodeCreatorRequest(encode(), true); err == nil {
		t.Fatal("unconfirmed creation")
	}
	p["confirmed"] = true
	p["ownerId"] = "other"
	if _, err := decodeCreatorRequest(encode(), true); err == nil {
		t.Fatal("client owner accepted")
	}
}

func TestCreatorHTTP(t *testing.T) {
	db, _ := postgresFixture(t)
	ctx := context.Background()
	provider := &fakeIdentity{subject: "creator-owner"}
	auth := NewAuthService(NewPostgresAuthStore(db), provider, time.Now)
	login := func(subject string) *http.Cookie {
		t.Helper()
		provider.subject = subject
		a, err := auth.Start(ctx)
		if err != nil {
			t.Fatal(err)
		}
		res, err := auth.Complete(ctx, provider.state, a.BrowserToken, "valid")
		if err != nil {
			t.Fatal(err)
		}
		return &http.Cookie{Name: "__Host-hb_session", Value: res.Token}
	}
	first, second := login("creator-owner"), login("creator-other")
	const origin = "https://app.example"
	h, err := NewAuthHTTP(auth, origin, false)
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
	call := func(method, path, body, requestOrigin string, c *http.Cookie, status int, fragment string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, origin+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", requestOrigin)
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status || !strings.Contains(w.Body.String(), fragment) {
			t.Fatalf("%s %s: %d want %d, %s", method, path, w.Code, status, w.Body.String())
		}
		return w
	}
	const root = "/api/v5/creator"
	call("GET", root+"/catalog/2024", "", "", nil, 401, "")
	call("GET", root+"/catalog/unknown", "", "", first, 400, "invalid_request")
	call("GET", root+"/catalog/2014", "", "", first, 200, `"originVersion":"v1"`)
	call("GET", root+"/catalog/2024", "", "", first, 200, `"originVersion":"v2"`)
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := character.EncodeBuilderDraft(completeApplicationDraft(edition))
		if err != nil {
			t.Fatal(err)
		}
		id := "creator-http-" + string(edition)
		preview := `{"version":1,"id":"` + id + `","name":"Hero","draft":` + string(d) + `,"personal":{"biography":"","appearance":"","notes":"Quest"}}`
		confirm := strings.TrimSuffix(preview, "}") + `,"operationId":"create","confirmed":true}`
		sheet := "/api/v5/characters/" + id + "/starter-preview"
		call("POST", root+"/preview", preview, origin, first, 200, `"ready":true`)
		call("GET", sheet, "", "", first, 404, "not_found")
		call("POST", root+"/confirm", confirm, "https://other.example", first, 403, "")
		call("POST", root+"/confirm", confirm, origin, nil, 401, "")
		w := call("POST", root+"/confirm", confirm, origin, first, 200, `"revision":"1"`)
		replay := call("POST", root+"/confirm", confirm, origin, first, 200, `"revision":"1"`)
		if replay.Body.String() != w.Body.String() {
			t.Fatal("creation replay changed")
		}
		call("GET", sheet, "", "", first, 200, `"notes":"Quest"`)
		call("GET", sheet, "", "", second, 404, "not_found")
	}
}

func TestExpandedOriginCreator(t *testing.T) {
	for _, tc := range []struct {
		edition ruleset.EditionID
		species string
		variant string
		speed   int
	}{
		{ruleset.DnD2014, "human", "", 30},
		{ruleset.DnD2014, "halfling", "lightfoot-halfling", 25},
		{ruleset.DnD2014, "half-orc", "", 30},
		{ruleset.DnD2024, "halfling", "", 30},
	} {
		d := completeApplicationDraft(tc.edition)
		s := &d.Origin.Selection
		s.SpeciesID, s.VariantID = tc.species, tc.variant
		delete(s.Choices, "dwarf")
		if tc.species == "human" {
			s.Choices["human"] = map[string][]string{"languages": {"giant"}}
		}
		service := New(NewMemoryStore())
		req := creatorRequest{ID: "expanded-hero", Name: "Expanded hero", OperationID: "create", Draft: d}
		v, _, err := character.PrepareCreator(req.ID, req.Name, d, req.Personal)
		if err != nil || !v.Ready || v.Candidate == nil {
			t.Fatal("not ready", tc, v, err)
		}
		created, err := service.createReadyStarter(context.Background(), "owner", req)
		if err != nil {
			t.Fatal(tc, err)
		}
		loaded, err := service.LoadStarterForVerification(context.Background(), "owner", req.ID)
		if err != nil {
			t.Fatal(tc, err)
		}
		sheet, err := character.ProjectStarterSheet(loaded.Document, loaded.Revision)
		if err != nil || !reflect.DeepEqual(*v.Candidate, sheet) || created.Revision != loaded.Revision || sheet.Origin.SpeciesID != tc.species || sheet.BaseSpeed == nil || int(*sheet.BaseSpeed) != tc.speed {
			t.Fatal("wrong persisted projection", tc, err)
		}
		if !slices.ContainsFunc(sheet.Origin.Grants, func(g character.SheetOriginGrant) bool { return g.Kind == "size" }) {
			t.Fatal("origin grants not projected", tc)
		}
	}
}

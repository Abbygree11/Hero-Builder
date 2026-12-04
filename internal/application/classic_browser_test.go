package application

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// This opt-in test drives the embedded UI in a real browser against the real
// owner/revision/receipt HTTP handlers and PostgreSQL. Identity is a fixture.
func TestClassicBrowser(t *testing.T) {
	if os.Getenv("HB_BROWSER_TEST") != "1" {
		t.Skip("set HB_BROWSER_TEST=1 to run Chromium integration")
	}
	chrome, err := exec.LookPath("google-chrome")
	if err != nil {
		chrome, err = exec.LookPath("chromium")
	}
	if err != nil {
		t.Fatal("Chromium executable required", err)
	}
	if os.Getenv("HB_TEST_POSTGRES_DSN") == "" {
		t.Fatal("browser test requires PostgreSQL fixture")
	}
	db, _ := postgresFixture(t)
	ctx := context.Background()
	provider := &fakeIdentity{subject: "browser-owner"}
	auth := NewAuthService(NewPostgresAuthStore(db), provider, time.Now)
	login, err := auth.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	session, err := auth.Complete(ctx, provider.state, login.BrowserToken, "valid")
	if err != nil {
		t.Fatal(err)
	}
	service := New(NewPostgresStore(db))
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		id := "browser-" + string(edition)
		d := completeApplicationDraft(edition)
		if _, err := service.CreateBuilderDraft(ctx, session.Session.OwnerID, "create", id, "Browser Hero "+string(edition), d); err != nil {
			t.Fatal(err)
		}
		createBrowserMonk(t, ctx, service, session.Session.OwnerID, edition)
	}
	mux := http.NewServeMux()
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeaders(w)
		mux.ServeHTTP(w, r)
	}))
	origin := "http://" + server.Listener.Addr().String()
	h, err := NewAuthHTTP(auth, origin, true)
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewCharacterHTTP(service, h)
	if err != nil {
		t.Fatal(err)
	}
	h.Register(mux)
	api.Register(mux)
	api.RegisterStarterPreview(mux)
	registerLocalization(mux)
	registerStarterUI(mux)
	registerCharacterMedia(mux, h, NewCharacterMediaStore(db))
	server.Start()
	defer server.Close()
	runCtx, cancel := context.WithTimeout(ctx, 180*time.Second)
	defer cancel()
	cmd := exec.CommandContext(runCtx, "node", "../webui/classic.browser.mjs")
	cmd.Env = append(os.Environ(), "HB_BROWSER_CHROME="+chrome, "HB_BROWSER_ORIGIN="+origin, "HB_BROWSER_SESSION="+session.Token)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("browser test failed: %v\n%s", err, output)
	} else {
		t.Logf("%s", output)
	}
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		sheet, err := service.LoadStarterSheetForVerification(ctx, session.Session.OwnerID, "browser-"+string(edition))
		if err != nil || len(sheet.RollHistory) == 0 || sheet.Level != 2 {
			t.Fatal("browser state not persisted", err)
		}
	}
}

func createBrowserMonk(t *testing.T, ctx context.Context, service *Service, owner string, edition ruleset.EditionID) {
	t.Helper()
	id := "browser-monk-" + string(edition)
	d := completeApplicationDraft(edition)
	p := d.Progression.Profile
	d.Progression.Steps[0] = character.BuilderLevel{ClassID: "monk", HPMode: health.First, ToolGrants: []string{"lute"}}
	d.Choices.Skills = []check.Skill{check.Acrobatics, check.Stealth}
	catalog, err := character.ProjectCreatorCatalog(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range catalog.Classes {
		if class.ID != "monk" {
			continue
		}
		if edition == ruleset.DnD2014 {
			d.Choices.Equipment = &character.StarterEquipmentChoices{ClassPackage: "gold", GoldRolls: make([]int, class.GoldDice)}
			for i := range d.Choices.Equipment.GoldRolls {
				d.Choices.Equipment.GoldRolls[i] = 4
			}
		} else {
			d.Choices.Equipment = &character.StarterEquipmentChoices{ClassPackage: class.GoldPackage}
		}
	}
	if _, err := service.CreateBuilderDraft(ctx, owner, "create", id, "Browser Monk "+string(edition), d); err != nil {
		t.Fatal(err)
	}
	r, err := service.ExecuteStarterForVerification(ctx, owner, id, StarterVerificationCommand{OperationID: "init", ExpectedRevision: 1, Profile: p, Kind: InitializeStarter})
	if err != nil {
		t.Fatal(err)
	}
	for _, subclass := range []string{"", "open-hand"} {
		step := character.BuilderLevel{ClassID: "monk", HPMode: health.Fixed, SubclassID: subclass}
		plan, err := character.ProjectStarterAdvancementPlan(r.Document, step)
		if err != nil {
			t.Fatal(err)
		}
		hp := health.PreserveMissing
		policies := character.StarterAdvancementPolicies{Resize: character.ResizePolicies{HP: &hp, Resources: map[string]resource.ResizeMode{}}, NewRemaining: map[string]int64{}}
		for _, pool := range plan.Pools {
			if pool.Before == nil {
				policies.NewRemaining[pool.ID] = int64(pool.After)
			} else {
				policies.Resize.Resources[pool.ID] = resource.PreserveSpent
			}
		}
		r, err = service.ExecuteStarterAdvancementForVerification(ctx, owner, id, StarterAdvancementCommand{OperationID: "advance-" + subclass, ExpectedRevision: r.Revision, Profile: p, Change: character.StarterLevelChange{Level: step, Policies: policies}})
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := service.ExecuteStarterInventoryForVerification(ctx, owner, id, StarterInventoryCommand{OperationID: "buy-club", ExpectedRevision: r.Revision, Profile: p, Change: character.StarterInventoryChange{Acquire: &character.StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "club", Quantity: 1, TotalCP: 10}}}); err != nil {
		t.Fatal(err)
	}
}

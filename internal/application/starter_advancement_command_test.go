package application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func testPersistedAdvancement(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		id := "advance-" + string(edition)
		d := completeApplicationDraft(edition)
		d.Progression.AllowMulticlass = true
		p := d.Progression.Profile
		if _, err := s.CreateBuilderDraft(ctx, "owner", "create", id, "Hero", d); err != nil {
			t.Fatal(err)
		}
		if _, err := s.ExecuteStarterForVerification(ctx, "owner", id, StarterVerificationCommand{OperationID: "init", ExpectedRevision: 1, Profile: p, Kind: InitializeStarter}); err != nil {
			t.Fatal(err)
		}
		r, err := s.ExecuteStarterInventoryForVerification(ctx, "owner", id, StarterInventoryCommand{OperationID: "buy", ExpectedRevision: 2, Profile: p, Change: character.StarterInventoryChange{Acquire: &character.StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "longsword", Quantity: 1, TotalCP: 1500}}})
		if err != nil {
			t.Fatal(err)
		}
		r, err = s.ExecuteStarterForVerification(ctx, "owner", id, StarterVerificationCommand{OperationID: "wind", ExpectedRevision: 3, Profile: p, Kind: StarterSecondWind, Face: 1, Eligible: true})
		if err != nil {
			t.Fatal(err)
		}
		before := r
		hp := health.PreserveMissing
		advance := StarterAdvancementCommand{OperationID: "level2", ExpectedRevision: 4, Profile: p, Change: character.StarterLevelChange{
			Level:    character.BuilderLevel{ClassID: "fighter", HPMode: health.Fixed},
			Policies: character.StarterAdvancementPolicies{Resize: character.ResizePolicies{HP: &hp, Resources: map[string]resource.ResizeMode{"hit-dice:fighter": resource.PreserveSpent}}, NewRemaining: map[string]int64{progression.ActionSurgePoolID: 1}},
		}}
		r, err = s.ExecuteStarterAdvancementForVerification(ctx, "owner", id, advance)
		if err != nil || r.Revision != 5 || len(r.Document.Draft.Progression.Steps) != 2 || r.Document.Starter.CurrentHP <= before.Document.Starter.CurrentHP ||
			r.Document.Starter.Remaining[progression.SecondWindPoolID] != before.Document.Starter.Remaining[progression.SecondWindPoolID] ||
			!reflect.DeepEqual(r.Document.Starter.Items, before.Document.Starter.Items) || r.Document.Starter.CoinsCP != before.Document.Starter.CoinsCP {
			t.Fatal(r, err)
		}
		if replay, err := s.ExecuteStarterAdvancementForVerification(ctx, "owner", id, advance); err != nil || !reflect.DeepEqual(replay, r) {
			t.Fatal(replay, err)
		}
		if _, err := s.ExecuteStarterAdvancementForVerification(ctx, "other", id, advance); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
		plan, err := character.ProjectStarterAdvancementPlan(r.Document, character.BuilderLevel{ClassID: "wizard", HPMode: health.Fixed})
		if err != nil || plan.Wizard == nil || !plan.Wizard.NewCatalog || plan.Wizard.CantripCount != 3 || plan.Wizard.BookCount != 6 || len(plan.Pools) != 2 {
			t.Fatal("incorrect first wizard acquisition plan", plan, err)
		}
		advance.OperationID, advance.ExpectedRevision = "wizard1", 5
		advance.Change = character.StarterLevelChange{
			Level: character.BuilderLevel{ClassID: "wizard", HPMode: health.Fixed},
			Wizard: character.WizardLevelAdditions{
				CatalogVersion: "v2",
				Cantrips:       []string{"fire-bolt", "mage-hand", "ray-of-frost"},
				Book:           []string{"shield", "burning-hands", "thunderwave", "magic-missile", "mage-armor", "detect-magic"},
			},
			PreparedAdditions: []string{"shield", "burning-hands", "magic-missile", "detect-magic"},
			Policies:          character.StarterAdvancementPolicies{Resize: character.ResizePolicies{HP: &hp}, NewRemaining: map[string]int64{"hit-dice:wizard": 1, "magic:slot:1": 1}},
		}
		if edition == ruleset.DnD2014 {
			advance.Change.PreparedAdditions = advance.Change.PreparedAdditions[:3]
		}
		r, err = s.ExecuteStarterAdvancementForVerification(ctx, "owner", id, advance)
		if err != nil || r.Revision != 6 || len(r.Document.Draft.Progression.Steps) != 3 || r.Document.Starter.Remaining["magic:slot:1"] != 1 {
			t.Fatal(r, err)
		}
		wizard1 := r
		view, err := character.ProjectStarterSheet(r.Document, r.Revision)
		if err != nil || view.Development.Wizard == nil || len(view.Development.Wizard.Book) != 6 || len(view.Development.Wizard.Prepared) != len(r.Document.Draft.Choices.Wizard.Prepared) {
			t.Fatal("wizard book not projected", err)
		}
		advance.OperationID, advance.ExpectedRevision = "wizard2", 6
		advance.Change = character.StarterLevelChange{
			Level:    character.BuilderLevel{ClassID: "wizard", HPMode: health.Fixed},
			Wizard:   character.WizardLevelAdditions{Book: []string{"charm-person", "feather-fall"}},
			Policies: character.StarterAdvancementPolicies{Resize: character.ResizePolicies{HP: &hp, Resources: map[string]resource.ResizeMode{"hit-dice:wizard": resource.PreserveSpent, "magic:slot:1": resource.PreserveSpent}}},
		}
		if edition == ruleset.DnD2014 {
			advance.Change.Level.SubclassID = "evocation"
		} else {
			advance.Change.Level.Scholar = check.Religion
			if _, err := s.ExecuteStarterAdvancementForVerification(ctx, "owner", id, advance); !errors.Is(err, ErrInvalid) {
				t.Fatal("missing prepared addition accepted", err)
			}
			advance.Change.PreparedAdditions = []string{"charm-person"}
		}
		r, err = s.ExecuteStarterAdvancementForVerification(ctx, "owner", id, advance)
		if err != nil || r.Revision != 7 || len(r.Document.Draft.Choices.Wizard.Book) != 8 || r.Document.Starter.Remaining["magic:slot:1"] != 2 ||
			!reflect.DeepEqual(r.Document.Starter.Items, wizard1.Document.Starter.Items) || r.Document.Starter.CoinsCP != wizard1.Document.Starter.CoinsCP {
			t.Fatal(r, err)
		}
		want := len(wizard1.Document.Draft.Choices.Wizard.Prepared)
		if edition == ruleset.DnD2024 {
			want++
		}
		if len(r.Document.Draft.Choices.Wizard.Prepared) != want {
			t.Fatal(r.Document.Draft.Choices.Wizard)
		}
	}
}

func TestPersistedAdvancementMemory(t *testing.T) {
	testPersistedAdvancement(t, NewMemoryStore())
}

func TestPersistedAdvancementPostgres(t *testing.T) {
	db, _ := postgresFixture(t)
	testPersistedAdvancement(t, NewPostgresStore(db))
}

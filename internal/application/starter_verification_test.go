package application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func completeApplicationDraft(edition ruleset.EditionID) character.BuilderDraft {
	d := applicationBuilderDraft(edition)
	d.Choices.Skills = append(d.Choices.Skills, check.Perception)
	d.Progression.Steps[0].FightingStyle = "defense"
	if edition == ruleset.DnD2014 {
		d.Choices.Equipment = &character.StarterEquipmentChoices{ClassPackage: "gold", GoldRolls: []int{1, 2, 3, 4, 4}}
	} else {
		d.Origin.Selection.CatalogVersion = "v2"
		d.Origin.Selection.Choices["acolyte"]["equipment"] = []string{"package"}
		d.Choices.Languages = []string{"dwarvish", "elvish"}
		d.Progression.Steps[0].WeaponMastery = []string{"longsword", "dagger", "longbow"}
		d.Choices.MagicInitiate = &magic.MagicInitiateChoices{Ability: check.WIS, Cantrips: []string{"sacred-flame", "guidance"}, Spell: "bless"}
		d.Choices.Equipment = &character.StarterEquipmentChoices{ClassPackage: "c"}
	}
	return d
}

func testStarterVerification(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		id := "starter-" + string(edition)
		d := completeApplicationDraft(edition)
		if _, err := s.CreateBuilderDraft(ctx, "owner", "create", id, "Hero", d); err != nil {
			t.Fatal(err)
		}
		c := StarterVerificationCommand{OperationID: "init", ExpectedRevision: 1, Profile: d.Progression.Profile, Kind: InitializeStarter}
		if _, err := s.ExecuteStarterForVerification(ctx, "other", id, c); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
		first, err := s.ExecuteStarterForVerification(ctx, "owner", id, c)
		if err != nil || first.Revision != 2 || first.Document.Starter == nil {
			t.Fatal(first, err)
		}
		if _, err := s.LoadBuilderDraft(ctx, "owner", id); !errors.Is(err, ErrNotFound) {
			t.Fatal("initialized state exposed as draft", err)
		}
		if _, err := s.ReplaceBuilderDraft(ctx, "owner", "replace", id, "New", 2, d); !errors.Is(err, ErrNotFound) {
			t.Fatal("initialized document overwritten", err)
		}
		initAgain := c
		initAgain.OperationID, initAgain.ExpectedRevision = "new-init", 2
		if _, err := s.ExecuteStarterForVerification(ctx, "owner", id, initAgain); !errors.Is(err, ErrInvalid) {
			t.Fatal("second grant accepted", err)
		}
		hp := first.Document.Starter.CurrentHP
		uses := first.Document.Starter.Remaining[progression.SecondWindPoolID]
		hurt := StarterVerificationCommand{OperationID: "hurt", ExpectedRevision: 2, Profile: c.Profile, Kind: StarterManualHP, Value: hp - 4}
		r, err := s.ExecuteStarterForVerification(ctx, "owner", id, hurt)
		if err != nil || r.Revision != 3 || r.Document.Starter.CurrentHP != hp-4 {
			t.Fatal(r, err)
		}
		wind := StarterVerificationCommand{OperationID: "wind", ExpectedRevision: 3, Profile: c.Profile, Kind: StarterSecondWind, Face: 10, Eligible: true}
		r, err = s.ExecuteStarterForVerification(ctx, "owner", id, wind)
		if err != nil || r.Revision != 4 || r.Document.Starter.CurrentHP != hp || r.Document.Starter.Remaining[progression.SecondWindPoolID] != uses-1 {
			t.Fatal(r, err)
		}
		replay, err := s.ExecuteStarterForVerification(ctx, "owner", id, c)
		if err != nil || replay.Revision != 2 || !reflect.DeepEqual(replay.Document, first.Document) {
			t.Fatal(replay, err)
		}
		replay, err = s.ExecuteStarterForVerification(ctx, "owner", id, wind)
		if err != nil || replay.Revision != 4 || !reflect.DeepEqual(replay.Document, r.Document) {
			t.Fatal(replay, err)
		}
		wind.Face = 9
		if _, err := s.ExecuteStarterForVerification(ctx, "owner", id, wind); !errors.Is(err, ErrOperationReuse) {
			t.Fatal(err)
		}
		r, err = s.LoadStarterForVerification(ctx, "owner", id)
		if err != nil || r.Revision != 4 || r.Document.Starter.Remaining[progression.SecondWindPoolID] != uses-1 ||
			!reflect.DeepEqual(r.Document.Starter.Items, first.Document.Starter.Items) || r.Document.Starter.CoinsCP != first.Document.Starter.CoinsCP {
			t.Fatal(r, err)
		}
		if _, err := s.LoadStarterForVerification(ctx, "other", id); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
	}
}

func TestStarterVerificationMemory(t *testing.T) {
	testStarterVerification(t, NewMemoryStore())
}

func TestStarterVerificationPostgres(t *testing.T) {
	db, _ := postgresFixture(t)
	testStarterVerification(t, NewPostgresStore(db))
}

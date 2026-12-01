package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func originV2Fixture(t *testing.T) SavedStarterBuild {
	t.Helper()
	d := builderDraftFixture(t, ruleset.DnD2024)
	d.Origin.Selection.CatalogVersion = "v2"
	d.Choices.Languages = []string{"dwarvish", "elvish"}
	p, err := PreviewBuilderDraft(d)
	if err != nil {
		t.Fatal(err)
	}
	s, err := CaptureStarterBuild(d, p.Starter.Session, Conditions{Status: health.ActiveLife})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestOriginV2StonecunningSpendExpireAndRecover(t *testing.T) {
	s := originV2Fixture(t)
	if s.Remaining[StonecunningPoolID] != 3 || s.Remaining[MagicInitiatePoolID] != 1 {
		t.Fatal(s)
	}
	s.Remaining["magic:slot:1"] = 0
	turn, err := action.NewState(s.Draft.Progression.Profile, action.Tracked, "hero")
	if err != nil {
		t.Fatal(err)
	}
	turn, err = action.StartTurn(turn, 1, "hero", action.Allowance{AttacksPerAction: 1})
	if err != nil {
		t.Fatal(err)
	}
	r, err := UseSavedStonecunning(s, turn, lifecycle.State{}, true)
	if err != nil || r.Build.Remaining[StonecunningPoolID] != 2 || r.Build.Remaining["magic:slot:1"] != 0 || r.Turn.BonusAvailable || s.Remaining[StonecunningPoolID] != 3 {
		t.Fatal(r, err)
	}
	for _, onStone := range []bool{false, true} {
		want := 0
		if onStone {
			want = 60
		}
		if n, err := StonecunningRange(r.Build, r.Lifecycle, onStone); err != nil || n != want {
			t.Fatal(n, err)
		}
	}
	if _, err := UseSavedStonecunning(r.Build, r.Turn, r.Lifecycle, true); err == nil {
		t.Fatal("second bonus action accepted")
	}
	elapsed, err := lifecycle.Advance(r.Lifecycle, lifecycle.Event{Sequence: 1, Kind: lifecycle.GameSeconds, Amount: 599})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := StonecunningRange(r.Build, elapsed.State, true); err != nil || n != 60 {
		t.Fatal(n, err)
	}
	elapsed, err = lifecycle.Advance(elapsed.State, lifecycle.Event{Sequence: 2, Kind: lifecycle.GameSeconds, Amount: 1})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := StonecunningRange(r.Build, elapsed.State, true); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	short, err := CompleteSavedStarterRest(r.Build, ConfirmedStarterRest{Event: resource.ShortRest})
	if err != nil || short.Build.Remaining[StonecunningPoolID] != 2 {
		t.Fatal(short, err)
	}
	long, err := CompleteSavedStarterRest(short.Build, ConfirmedStarterRest{Event: resource.LongRest})
	if err != nil || long.Build.Remaining[StonecunningPoolID] != 3 {
		t.Fatal(long, err)
	}
	b, err := EncodeSavedStarterBuild(r.Build)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeSavedStarterBuild(b)
	if err != nil || !reflect.DeepEqual(decoded, r.Build) {
		t.Fatal(decoded, err)
	}
}

func TestOriginResourceVersionIsolation(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s := savedTransitionFixture(t, edition)
		if _, ok := s.Remaining[StonecunningPoolID]; ok {
			t.Fatal("v1 acquired new pool")
		}
		turn, err := action.NewState(s.Draft.Progression.Profile, action.Untracked, "hero")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := UseSavedStonecunning(s, turn, lifecycle.State{}, true); err == nil {
			t.Fatal("v1 feature accepted")
		}
	}
	s := originV2Fixture(t)
	delete(s.Remaining, StonecunningPoolID)
	if _, err := RestoreStarterBuild(s); err == nil {
		t.Fatal("missing pool silently restored")
	}
}

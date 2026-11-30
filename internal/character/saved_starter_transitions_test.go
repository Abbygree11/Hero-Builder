package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func savedTransitionFixture(t *testing.T, edition ruleset.EditionID) SavedStarterBuild {
	t.Helper()
	d := builderDraftFixture(t, edition)
	p, err := PreviewBuilderDraft(d)
	if err != nil {
		t.Fatal(err)
	}
	s := copySession(p.Starter.Session)
	s.HP.Current -= 7
	s.HP.Temporary = 3
	saved, err := CaptureStarterBuild(d, s, Conditions{Status: health.ActiveLife})
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func TestSavedStarterActionsUseActualBalances(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s := savedTransitionFixture(t, edition)
		turn, err := action.NewState(s.Draft.Progression.Profile, action.Tracked, "hero")
		if err != nil {
			t.Fatal(err)
		}
		turn, err = action.StartTurn(turn, 1, "hero", action.Allowance{AttacksPerAction: 1})
		if err != nil {
			t.Fatal(err)
		}
		view, err := RestoreStarterBuild(s)
		if err != nil {
			t.Fatal(err)
		}
		slot := view.Preview.Spells[1].Modes[0].Options[0].PoolID
		if r, err := CastSavedStarterSpell(s, turn, "wizard:burning-hands", slot, action.Gate{Eligible: true}); err == nil || !reflect.DeepEqual(r, SavedStarterCastResult{}) {
			t.Fatal("unacquired spell accepted")
		}
		if _, err := CastSavedStarterSpell(s, turn, "wizard:shield", slot, action.Gate{Eligible: true}); err == nil {
			t.Fatal("reaction without trigger")
		}
		cast, err := CastSavedStarterSpell(s, turn, "wizard:shield", slot, action.Gate{Eligible: true, ReactionConfirmed: true})
		if err != nil || cast.Turn.ReactionAvailable || cast.Build.Remaining[slot] != s.Remaining[slot]-1 || cast.Build.CurrentHP != s.CurrentHP || cast.Build.Remaining[progression.SecondWindPoolID] != s.Remaining[progression.SecondWindPoolID] {
			t.Fatal(cast, err)
		}
		if _, err := CastSavedStarterSpell(cast.Build, cast.Turn, "wizard:shield", slot, action.Gate{Eligible: true, ReactionConfirmed: true}); err == nil {
			t.Fatal("reaction budget reused")
		}
		cantrip, err := CastSavedStarterSpell(cast.Build, cast.Turn, "wizard:fire-bolt", "", action.Gate{Eligible: true})
		if err != nil || cantrip.Turn.MainAvailable || !reflect.DeepEqual(cantrip.Build.Remaining, cast.Build.Remaining) {
			t.Fatal(cantrip, err)
		}
		wind, err := UseSavedStarterSecondWind(cantrip.Build, cantrip.Turn, 3, true)
		if err != nil || wind.Healed != 7 || wind.Turn.BonusAvailable || wind.Build.Remaining[progression.SecondWindPoolID] != s.Remaining[progression.SecondWindPoolID]-1 || wind.Build.Remaining[slot] != cast.Build.Remaining[slot] || wind.Build.Temporary != 3 {
			t.Fatal(wind, err)
		}
		if _, err := UseSavedStarterSecondWind(wind.Build, wind.Turn, 3, true); err == nil {
			t.Fatal("bonus budget reused")
		}
		if !turn.MainAvailable || !turn.ReactionAvailable || s.Remaining[slot] != cast.Build.Remaining[slot]+1 || s.CurrentHP != wind.Build.CurrentHP-7 {
			t.Fatal("source state mutated")
		}
		b, err := EncodeSavedStarterBuild(wind.Build)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := DecodeSavedStarterBuild(b)
		if err != nil || !reflect.DeepEqual(decoded, wind.Build) {
			t.Fatal(decoded, err)
		}
	}
}

func TestAdvanceSavedStarterBuildAcquiresOnlyNewLevel(t *testing.T) {
	s := savedTransitionFixture(t, ruleset.DnD2024)
	s.Remaining[progression.SecondWindPoolID] = 0
	p, err := RestoreStarterBuild(s)
	if err != nil {
		t.Fatal(err)
	}
	slot := p.Preview.Spells[1].Modes[0].Options[0].PoolID
	s.Remaining[slot] = 0
	mode := health.ClampCurrent
	policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{"hit-dice:wizard": resource.PreserveSpent, slot: resource.PreserveRemaining}}}
	step := BuilderLevel{ClassID: "wizard", HPMode: health.Fixed}
	r, err := AdvanceSavedStarterBuild(s, step, WizardLevelAdditions{Book: []string{"burning-hands"}}, policies)
	if err != nil {
		t.Fatal(err)
	}
	if r.CurrentHP != s.CurrentHP || r.Temporary != s.Temporary || r.Remaining[slot] != 0 || r.Remaining[progression.SecondWindPoolID] != 0 || len(r.Draft.Progression.Steps) != 6 || !reflect.DeepEqual(r.Draft.Progression.Steps[:5], s.Draft.Progression.Steps) {
		t.Fatal(r)
	}
	w := r.Draft.Choices.Wizard
	if len(w.Book) != 2 || w.Book[1] != (magic.LearnedWizardSpell{SpellID: "burning-hands", ClassLevel: 2}) || !reflect.DeepEqual(w.Prepared, s.Draft.Choices.Wizard.Prepared) || len(s.Draft.Choices.Wizard.Book) != 1 {
		t.Fatal(w)
	}
	for _, additions := range []WizardLevelAdditions{{Book: []string{"shield"}}, {Cantrips: []string{"fire-bolt"}}, {Book: []string{"unknown"}}} {
		if bad, err := AdvanceSavedStarterBuild(s, step, additions, policies); err == nil || !reflect.DeepEqual(bad, SavedStarterBuild{}) {
			t.Fatal("invalid acquisition accepted", additions)
		}
	}
	v, err := RestoreStarterBuild(r)
	if err != nil || len(v.Preview.Spells) != 2 {
		t.Fatal("unprepared new spell was granted", v, err)
	}
}

func TestSavedStarterRestUsesEditionPolicy(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s := savedTransitionFixture(t, edition)
		for id := range s.Remaining {
			s.Remaining[id] = 0
		}
		afterShort, err := CompleteSavedStarterRest(s, ConfirmedStarterRest{Event: resource.ShortRest})
		if err != nil || afterShort.Build.CurrentHP != s.CurrentHP || afterShort.Build.Temporary != s.Temporary || afterShort.Build.Remaining[progression.SecondWindPoolID] != 1 {
			t.Fatal(afterShort, err)
		}
		req := ConfirmedStarterRest{Event: resource.LongRest}
		wantDice := int64(4)
		if edition == ruleset.DnD2014 {
			if _, err := CompleteSavedStarterRest(afterShort.Build, req); err == nil {
				t.Fatal("missing 2014 allocation accepted")
			}
			req.Allocation = map[string]int64{"hit-dice:fighter": 2}
			wantDice = 2
		}
		r, err := CompleteSavedStarterRest(afterShort.Build, req)
		if err != nil || r.Build.Temporary != 0 || r.Build.Remaining["hit-dice:fighter"] != wantDice || r.Build.CurrentHP != r.View.AfterHP.Maximum || s.Remaining["hit-dice:fighter"] != 0 {
			t.Fatal(r, err)
		}
		s.CurrentHP = 0
		s.Conditions = Conditions{Status: health.TerminalLife}
		if _, err := CompleteSavedStarterRest(s, ConfirmedStarterRest{Event: resource.ShortRest}); err == nil {
			t.Fatal("terminal rest accepted")
		}
	}
}

package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func preparationFixture(t *testing.T, edition ruleset.EditionID) SavedStarterBuild {
	t.Helper()
	d := builderDraftFixture(t, edition)
	d.Choices.Wizard = &magic.WizardChoices{
		CatalogID: "srd-spells", Version: "v2",
		Cantrips: []string{"fire-bolt", "mage-hand", "ray-of-frost"},
		Book: []magic.LearnedWizardSpell{
			{SpellID: "shield", ClassLevel: 1}, {SpellID: "burning-hands", ClassLevel: 1},
			{SpellID: "thunderwave", ClassLevel: 1}, {SpellID: "magic-missile", ClassLevel: 1},
			{SpellID: "mage-armor", ClassLevel: 1}, {SpellID: "detect-magic", ClassLevel: 1},
		},
		Prepared: []string{"shield", "mage-armor", "magic-missile", "detect-magic"},
	}
	p, err := PreviewBuilderDraft(d)
	if err != nil {
		t.Fatal(err)
	}
	s := copySession(p.Starter.Session)
	s.HP.Current -= 3
	s.HP.Temporary = 2
	s.Resources[0].Pool.State.Remaining = 0
	s.HitDice[0].Pool.State.Remaining--
	saved, err := CaptureStarterBuild(d, s, Conditions{Status: health.ActiveLife})
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func TestSavedPreparationAfterLongRest(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s := preparationFixture(t, edition)
		change := magic.WizardPreparation{Prepared: []string{"burning-hands", "thunderwave", "magic-missile", "detect-magic"}}
		if edition == ruleset.DnD2014 {
			change.StudyMinutes = 4
		}
		req := ConfirmedStarterRest{Event: resource.LongRest, Preparation: &change}
		r, err := CompleteSavedStarterRest(s, req)
		if err != nil {
			t.Fatal(r, err)
		}
		w := r.Build.Draft.Choices.Wizard
		old := s.Draft.Choices.Wizard
		if !reflect.DeepEqual(w.Prepared, change.Prepared) || !reflect.DeepEqual(w.Book, old.Book) || !reflect.DeepEqual(w.Cantrips, old.Cantrips) || w.Version != old.Version || !reflect.DeepEqual(r.Build.Draft.Progression, s.Draft.Progression) {
			t.Fatal("acquisitions changed", w)
		}
		ordinary, err := CompleteSavedStarterRest(s, ConfirmedStarterRest{Event: resource.LongRest})
		if err != nil || !reflect.DeepEqual(r.Build.Remaining, ordinary.Build.Remaining) || r.Build.CurrentHP != ordinary.Build.CurrentHP || r.Build.Temporary != ordinary.Build.Temporary {
			t.Fatal("preparation changed rest recovery", ordinary, err)
		}
		turn, err := action.NewState(s.Draft.Progression.Profile, action.Untracked, "hero")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := CastSavedStarterSpell(r.Build, turn, "wizard:shield", "magic:slot:1", action.Gate{Eligible: true, ReactionConfirmed: true}); err == nil {
			t.Fatal("removed spell is still castable")
		}
		cast, err := CastSavedStarterSpell(r.Build, turn, "wizard:burning-hands", "magic:slot:1", action.Gate{Eligible: true})
		if err != nil || cast.Build.Remaining["magic:slot:1"] != r.Build.Remaining["magic:slot:1"]-1 {
			t.Fatal(cast, err)
		}
		change.Prepared[0] = "unknown"
		if w.Prepared[0] != "burning-hands" || old.Prepared[0] != "shield" || s.Remaining["magic:slot:1"] != 0 {
			t.Fatal("aliased preparation or balances")
		}
		b, err := EncodeSavedStarterBuild(cast.Build)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := DecodeSavedStarterBuild(b)
		if err != nil || !reflect.DeepEqual(cast.Build, decoded) {
			t.Fatal(decoded, err)
		}
	}
}

func TestSavedPreparationRejectsInvalidRequestWithoutRecovery(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s := preparationFixture(t, edition)
		before, err := EncodeSavedStarterBuild(s)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"short", "quota", "duplicate", "unlearned", "cantrip", "study", "negative", "rest allocation"} {
			t.Run(string(edition)+"/"+name, func(t *testing.T) {
				change := magic.WizardPreparation{Prepared: []string{"burning-hands", "thunderwave", "magic-missile", "detect-magic"}}
				if edition == ruleset.DnD2014 {
					change.StudyMinutes = 4
				}
				req := ConfirmedStarterRest{Event: resource.LongRest, Preparation: &change}
				switch name {
				case "short":
					req.Event = resource.ShortRest
				case "quota":
					change.Prepared = change.Prepared[:3]
				case "duplicate":
					change.Prepared[0] = change.Prepared[1]
				case "unlearned":
					change.Prepared[0] = "feather-fall"
				case "cantrip":
					change.Prepared[0] = "mage-hand"
				case "study":
					if edition == ruleset.DnD2014 {
						change.StudyMinutes = 3
					} else {
						change.StudyMinutes = 1
					}
				case "negative":
					change.StudyMinutes = -1
				case "rest allocation":
					req.Allocation = map[string]int64{"unknown": 1}
				}
				r, err := CompleteSavedStarterRest(s, req)
				if err == nil || !reflect.DeepEqual(r, SavedStarterRestResult{}) {
					t.Fatal("invalid transition accepted", r, err)
				}
				after, err := EncodeSavedStarterBuild(s)
				if err != nil || string(before) != string(after) {
					t.Fatal("source state changed", err)
				}
			})
		}
	}
}

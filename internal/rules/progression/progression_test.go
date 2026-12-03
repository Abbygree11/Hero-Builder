package progression

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func starter(edition ruleset.EditionID) Selection {
	return Selection{
		Profile:         ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion},
		CatalogID:       "srd-progression",
		Version:         "v1",
		AllowMulticlass: true,
	}
}

func scores() ability.Scores {
	return ability.Scores{STR: 13, DEX: 12, CON: 14, INT: 13, WIS: 10, CHA: 10}
}

func fighterFour(edition ruleset.EditionID) Selection {
	s := starter(edition)
	s.Steps = []Step{
		{ClassID: "fighter", HPMode: health.First},
		{ClassID: "fighter", HPMode: health.Fixed},
		{ClassID: "fighter", HPMode: health.Fixed, SubclassID: "champion"},
		{ClassID: "fighter", HPMode: health.Fixed, ASI: []Increase{{Stat: effect.CON, Amount: 2}}},
	}
	return s
}

func TestSubclassTimingByEdition(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s := starter(edition)
		s.Steps = []Step{{ClassID: "wizard", HPMode: health.First}, {ClassID: "wizard", HPMode: health.Fixed}}
		if edition == ruleset.DnD2014 {
			if _, err := Resolve(scores(), s); err == nil {
				t.Fatal("missing subclass accepted")
			}
			s.Steps[1].SubclassID = "evocation"
		}
		r, err := Resolve(scores(), s)
		if err != nil || len(r.Classes) != 1 || r.Classes[0].Level != 2 || r.HP.Maximum != 14 {
			t.Fatal(r, err)
		}
		if edition == ruleset.DnD2024 {
			s.Steps[1].SubclassID = "evoker"
			if _, err := Resolve(scores(), s); err == nil {
				t.Fatal("premature subclass accepted")
			}
			s.Steps[1].SubclassID = ""
			s.Steps = append(s.Steps, Step{ClassID: "wizard", HPMode: health.Fixed, SubclassID: "evoker"})
			r, err = Resolve(scores(), s)
			if err != nil || r.Classes[0].SubclassID != "evoker" || r.Slots.EffectiveCasterLevel != 3 {
				t.Fatal(r, err)
			}
		}
	}
}

func TestImprovementAndFuturePlan(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s := fighterFour(edition)
		r, err := Resolve(scores(), s)
		if err != nil || r.Scores.CON != 16 || r.HP.Maximum != 40 || r.History[3].Constitution != 14 || r.AttacksPerAction != 1 {
			t.Fatal(r, err)
		}
		plan := []Step{{ClassID: "fighter", HPMode: health.Fixed}, {ClassID: "wizard", HPMode: health.Rolled, HPRaw: 6}}
		future, err := PreviewPlan(scores(), s, plan)
		if err != nil || future.HP.Maximum != 58 || future.AttacksPerAction != 2 ||
			future.Classes[0].Level != 5 || future.Classes[1].Level != 1 || future.Slots.EffectiveCasterLevel != 1 {
			t.Fatal(future, err)
		}
		again, err := Resolve(scores(), s)
		if err != nil || !reflect.DeepEqual(r, again) || len(s.Steps) != 4 {
			t.Fatal("actual history changed", again, err)
		}
		plan[1].HPRaw = 7
		if invalid, err := PreviewPlan(scores(), s, plan); err == nil || !reflect.DeepEqual(invalid, Result{}) {
			t.Fatal("invalid future accepted", invalid, err)
		}
	}
}

func TestToughScaling(t *testing.T) {
	s := fighterFour(ruleset.DnD2024)
	s.Steps[3].ASI = nil
	s.Steps[3].FeatID = "tough"
	r, err := Resolve(scores(), s)
	if err != nil || r.HP.Maximum != 44 || len(r.Sources) != 1 || r.Sources[0].Bonuses[0].PerLevel != 2 {
		t.Fatal(r, err)
	}
	s.Steps = append(s.Steps, Step{ClassID: "wizard", HPMode: health.Fixed})
	r, err = Resolve(scores(), s)
	if err != nil || r.HP.Maximum != 52 {
		t.Fatal(r, err)
	}
	s.Steps = append(s.Steps, Step{ClassID: "fighter", HPMode: health.Fixed}, Step{ClassID: "fighter", HPMode: health.Fixed, FeatID: "tough"})
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("nonrepeatable feat accepted twice")
	}
}

func TestPrerequisitesAndOptions(t *testing.T) {
	start := scores()
	start.INT = 12
	s := fighterFour(ruleset.DnD2024)
	s.Steps = s.Steps[:3]
	options, err := NextOptions(start, s)
	if err != nil || len(options) != 12 || !options[0].RequiresASI || len(options[0].Improvements) != 21 ||
		len(options[0].Feats) != 8 || options[1].Blocked != "new_class_prerequisite" {
		t.Fatal(options, err)
	}
	if _, err := PreviewPlan(start, s, []Step{{ClassID: "wizard", HPMode: health.Fixed}}); err == nil {
		t.Fatal("future ASI used for earlier prerequisite")
	}
	s.Steps = append(s.Steps, Step{ClassID: "fighter", HPMode: health.Fixed, ASI: []Increase{{Stat: effect.INT, Amount: 2}}})
	options, err = NextOptions(start, s)
	if err != nil || options[1].Blocked != "" {
		t.Fatal(options, err)
	}
	if _, err := PreviewPlan(start, s, []Step{{ClassID: "wizard", HPMode: health.Fixed}}); err != nil {
		t.Fatal(err)
	}
	s.AllowMulticlass = false
	if _, err := PreviewPlan(start, s, []Step{{ClassID: "wizard", HPMode: health.Fixed}}); err == nil {
		t.Fatal("campaign multiclass restriction ignored")
	}
}

func TestInvalidProgression(t *testing.T) {
	for _, change := range []func(*Selection){
		func(s *Selection) { s.Version = "latest" },
		func(s *Selection) { s.Steps[2].SubclassID = "evoker" },
		func(s *Selection) { s.Steps[3].ASI = nil },
		func(s *Selection) { s.Steps[3].ASI[0].Amount = 3 },
		func(s *Selection) { s.Steps[0].HPMode = health.Fixed },
		func(s *Selection) { s.Steps[1].HPMode = health.First },
		func(s *Selection) { s.Steps[1].HPRaw = 1 },
		func(s *Selection) { s.Steps[3].FeatID = "tough" },
	} {
		s := fighterFour(ruleset.DnD2024)
		change(&s)
		if out, err := Resolve(scores(), s); err == nil || !reflect.DeepEqual(out, Result{}) {
			t.Fatal("accepted invalid history", out, err)
		}
	}
	start := scores()
	start.CON = 19
	if _, err := Resolve(start, fighterFour(ruleset.DnD2024)); err == nil {
		t.Fatal("ASI exceeded cap")
	}
}

func TestPrimalChampionEditionCaps(t *testing.T) {
	for _, tc := range []struct {
		edition ruleset.EditionID
		cap     int
	}{{ruleset.DnD2014, 24}, {ruleset.DnD2024, 25}} {
		source := primalChampionSource(starter(tc.edition).Profile, 20)
		for _, e := range source.Effects {
			if e.Cap == nil || *e.Cap != tc.cap || e.Amount != 4 || e.Priority != 20 {
				t.Fatal(tc, e)
			}
		}
	}
}

func TestAlertAdvancement(t *testing.T) {
	s := fighterFour(ruleset.DnD2024)
	s.Steps[3].ASI = nil
	s.Steps[3].FeatID = "alert"
	r, err := Resolve(scores(), s)
	if err != nil || len(r.Feats) != 1 || r.Feats[0] != "alert" {
		t.Fatal(r, err)
	}
	s.Steps = append(s.Steps, Step{ClassID: "fighter", HPMode: health.Fixed}, Step{ClassID: "fighter", HPMode: health.Fixed, FeatID: "alert"})
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("duplicate Alert accepted")
	}
}

func TestAdvancementFeatCatalog(t *testing.T) {
	for _, tc := range []struct {
		edition ruleset.EditionID
		id      string
	}{
		{ruleset.DnD2014, "grappler"},
		{ruleset.DnD2024, "savage-attacker"},
	} {
		s := fighterFour(tc.edition)
		s.Steps[3].ASI = nil
		s.Steps[3].FeatID = tc.id
		r, err := Resolve(scores(), s)
		if err != nil || len(r.Feats) != 1 || r.Feats[0] != tc.id {
			t.Fatal("acquired feat", tc, r, err)
		}
		options, err := NextOptions(scores(), Selection{
			Profile: s.Profile, CatalogID: s.CatalogID, Version: s.Version,
			AllowMulticlass: true, Steps: s.Steps[:3],
		})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, id := range options[0].Feats {
			found = found || id == tc.id
		}
		if !found {
			t.Fatal("acquisition and options disagree", tc)
		}
		s.Steps = append(s.Steps, Step{ClassID: "fighter", HPMode: health.Fixed}, Step{ClassID: "fighter", HPMode: health.Fixed, FeatID: tc.id})
		if _, err := Resolve(scores(), s); err == nil {
			t.Fatal("repeatable acquisition of nonrepeatable feat", tc)
		}
	}
	s := fighterFour(ruleset.DnD2014)
	s.Steps[3].ASI = nil
	s.Steps[3].FeatID = "grappler"
	low := scores()
	low.STR = 12
	if _, err := Resolve(low, s); err == nil {
		t.Fatal("missing Strength prerequisite")
	}
	s.Steps[3].FeatID = "savage-attacker"
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("2024 feat leaked into 2014")
	}
}

func TestModernFeatAbilityChoice(t *testing.T) {
	s := fighterFour(ruleset.DnD2024)
	s.Steps[3].FeatID = "grappler"
	s.Steps[3].ASI = []Increase{{Stat: effect.DEX, Amount: 1}}
	r, err := Resolve(scores(), s)
	if err != nil || r.Scores.DEX != 13 || len(r.Feats) != 1 || r.Feats[0] != "grappler" {
		t.Fatal(r, err)
	}
	for _, invalid := range [][]Increase{nil, {{Stat: effect.CON, Amount: 1}}, {{Stat: effect.DEX, Amount: 2}}} {
		s.Steps[3].ASI = invalid
		if _, err := Resolve(scores(), s); err == nil {
			t.Fatal("invalid feat increase", invalid)
		}
	}
}

func TestMagicInitiateExchangeChronology(t *testing.T) {
	s := fighterFour(ruleset.DnD2024)
	s.Steps[3].ASI = nil
	s.Steps[3].FeatID = "magic-initiate-druid"
	s.Steps[3].FeatMagic = &magic.MagicInitiateChoices{Ability: check.WIS, Cantrips: []string{"guidance", "produce-flame"}, Spell: "cure-wounds"}
	s.Steps = append(s.Steps, Step{ClassID: "fighter", HPMode: health.Fixed, MagicExchanges: []magic.MagicInitiateExchange{{PoolID: "feat:magic-initiate-druid", From: "produce-flame", To: "druidcraft"}}})
	r, err := Resolve(scores(), s)
	if err != nil || len(r.MagicInitiates) != 1 || r.MagicInitiates[0].Selection.Access[1].SpellID != "druidcraft" || s.Steps[3].FeatMagic.Cantrips[1] != "produce-flame" {
		t.Fatal(r, err)
	}
	s.Steps[4].MagicExchanges[0].To = "cure-wounds"
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("wrong spell level accepted")
	}
	s.Steps[4].MagicExchanges[0].To = "druidcraft"
	s.Steps[4].MagicExchanges[0].PoolID = "feat:magic-initiate-wizard"
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("unacquired source accepted")
	}
}

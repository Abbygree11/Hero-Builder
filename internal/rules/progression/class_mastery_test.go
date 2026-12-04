package progression

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestClassMasteryQuotasAndEligibility(t *testing.T) {
	profile := ruleset.Ref{Edition: ruleset.DnD2024}
	for _, tc := range []struct {
		id    string
		total int
	}{{"fighter", 6}, {"barbarian", 4}, {"paladin", 2}, {"ranger", 2}, {"rogue", 2}, {"monk", 0}} {
		total := 0
		for i := 1; i <= 20; i++ {
			total += newMasteryChoices(profile, tc.id, i)
		}
		if total != tc.total || newMasteryChoices(ruleset.Ref{Edition: ruleset.DnD2014}, tc.id, 1) != 0 {
			t.Fatal("wrong mastery quota", tc.id, total)
		}
	}
	s := fighterFour(ruleset.DnD2024)
	s.Steps = s.Steps[:1]
	s.Steps[0].WeaponMastery = []string{"dagger", "longsword", "greatsword"}
	s.Steps = append(s.Steps, Step{ClassID: "barbarian", HPMode: health.Fixed, WeaponMastery: []string{"dagger", "handaxe"}})
	r, err := Resolve(scores(), s)
	if err != nil || r.WeaponMastery.Limit != 5 || len(r.WeaponMastery.Selections) != 5 ||
		len(r.WeaponMastery.Weapons) != 4 || !r.WeaponMastery.HasForClass("barbarian", "dagger") || !r.WeaponMastery.HasForClass("fighter", "dagger") {
		t.Fatal("independent multiclass selections", r.WeaponMastery, err)
	}
	s.MasteryChanges = []MasteryChange{{AfterLevel: 2, ClassID: "barbarian", From: "dagger", To: "mace"}}
	r, err = Resolve(scores(), s)
	if err != nil || !r.WeaponMastery.Has("dagger") || !r.WeaponMastery.Has("mace") || r.WeaponMastery.HasForClass("barbarian", "dagger") {
		t.Fatal("replacement affected other class", r.WeaponMastery, err)
	}
	s.MasteryChanges[0].ClassID = ""
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("ambiguous replacement accepted")
	}
	s.MasteryChanges = nil
	s.Steps[1].WeaponMastery[1] = "longbow"
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("barbarian acquired ranged weapon")
	}
	s.Steps = s.Steps[:1]
	r, err = Resolve(scores(), s)
	if err != nil {
		t.Fatal(err)
	}
	options, err := MasteryOptions(r, "barbarian")
	if err != nil || !slices.Contains(options, "dagger") || slices.Contains(options, "longbow") {
		t.Fatal("prospective class options", options, err)
	}
	s.Steps[0] = Step{ClassID: "rogue", HPMode: health.First, WeaponMastery: []string{"dagger", "shortbow"}}
	r, err = Resolve(scores(), s)
	if err != nil || r.WeaponMastery.Limit != 2 {
		t.Fatal("rogue mastery", err)
	}
	s.Steps[0].WeaponMastery[1] = "greatsword"
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("untrained rogue weapon accepted")
	}
}

func TestMasteryRestClassLimits(t *testing.T) {
	s := fighterFour(ruleset.DnD2024)
	s.Steps = s.Steps[:1]
	s.Steps[0].WeaponMastery = []string{"dagger", "longsword", "greatsword"}
	s.Steps = append(s.Steps, Step{ClassID: "rogue", HPMode: health.Fixed, WeaponMastery: []string{"dagger", "shortbow"}})
	start := scores()
	start.DEX = 14
	r, err := Resolve(start, s)
	if err != nil {
		t.Fatal(err)
	}
	valid := []MasteryChange{{ClassID: "fighter", From: "dagger", To: "mace"}, {ClassID: "rogue", From: "dagger", To: "rapier"}, {ClassID: "rogue", From: "shortbow", To: "shortsword"}}
	if _, err := ValidateMasteryRestChanges(r, valid); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range [][]MasteryChange{
		{{ClassID: "fighter", From: "dagger", To: "mace"}, {ClassID: "fighter", From: "longsword", To: "rapier"}},
		{{ClassID: "rogue", From: "dagger", To: "mace"}, {ClassID: "rogue", From: "dagger", To: "rapier"}},
		{{ClassID: "rogue", From: "dagger", To: "rapier"}, {ClassID: "rogue", From: "shortbow", To: "rapier"}},
		{{From: "dagger", To: "rapier"}},
		{{ClassID: "rogue", From: "dagger", To: "longsword"}, {ClassID: "rogue", From: "longsword", To: "mace"}},
	} {
		if _, err := ValidateMasteryRestChanges(r, invalid); err == nil {
			t.Fatal("invalid rest accepted", invalid)
		}
	}
	if !r.WeaponMastery.HasForClass("rogue", "dagger") || r.WeaponMastery.Has("mace") {
		t.Fatal("rest validation mutated input")
	}
}

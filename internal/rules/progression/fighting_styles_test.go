package progression

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestFightingStyleEditionAndChampionTiming(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s := fighterFour(edition)
		s.Steps[0].FightingStyle = "defense"
		for n := 5; n <= 10; n++ {
			step := Step{ClassID: "fighter", HPMode: health.Fixed}
			if n == 6 || n == 8 {
				step.ASI = []Increase{{Stat: effect.STR, Amount: 2}}
			}
			s.Steps = append(s.Steps, step)
		}
		level := 10
		if edition == ruleset.DnD2024 {
			level = 7
		}
		r, err := Resolve(scores(), s)
		if err != nil || !reflect.DeepEqual(r.FightingStyles.MissingLevels, []int{level}) || r.FightingStyles.Primary != "defense" {
			t.Fatal(r, err)
		}
		s.Steps[level-1].FightingStyle = "archery"
		r, err = Resolve(scores(), s)
		if err != nil || len(r.FightingStyles.MissingLevels) != 0 || !r.FightingStyles.Has("archery") {
			t.Fatal(r, err)
		}
		s.Steps[level-1].FightingStyle = "defense"
		if _, err := Resolve(scores(), s); err == nil {
			t.Fatal("duplicate style accepted")
		}
		s.Steps[level-1].FightingStyle = ""
		s.Steps[4].FightingStyle = "archery"
		if _, err := Resolve(scores(), s); err == nil {
			t.Fatal("style acquired at wrong level")
		}
	}
}

func TestFightingStyleReplacementAndCatalogIsolation(t *testing.T) {
	s := fighterFour(ruleset.DnD2024)
	s.Steps[0].FightingStyle = "defense"
	s.Steps[1].ReplaceFightingStyle = "archery"
	r, err := Resolve(scores(), s)
	if err != nil || r.FightingStyles.Primary != "archery" || r.FightingStyles.Has("defense") || s.Steps[0].FightingStyle != "defense" {
		t.Fatal(r, err)
	}
	s.Steps[1].ReplaceFightingStyle = "defense"
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("same style replacement")
	}
	s.Steps[1].ReplaceFightingStyle = "archery"
	s.Profile.Edition = ruleset.DnD2014
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("2024 replacement accepted in 2014")
	}
	s.Steps[1].ReplaceFightingStyle = ""
	s.Steps[0].FightingStyle = "protection"
	if _, err := Resolve(scores(), s); err != nil {
		t.Fatal(err)
	}
	s.Profile.Edition = ruleset.DnD2024
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("unavailable SRD style accepted")
	}
	s.Steps[0].FightingStyle = ""
	s.Steps[1].ReplaceFightingStyle = "archery"
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("missing initial style silently filled")
	}
	a, err := StarterFightingStyles(s.Profile)
	if err != nil {
		t.Fatal(err)
	}
	a[0].ID = "unknown"
	b, err := StarterFightingStyles(s.Profile)
	if err != nil || b[0].ID != "archery" {
		t.Fatal("shared mutable catalog", b, err)
	}
}

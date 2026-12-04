package progression

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestExpandedClassResourceRecovery(t *testing.T) {
	for _, tc := range []struct {
		edition ruleset.EditionID
		class   string
		level   int
		id      string
		cap     int64
		short   resource.RecoveryMode
	}{
		{ruleset.DnD2014, "monk", 5, "ki", 5, resource.FullRecovery},
		{ruleset.DnD2024, "monk", 5, "focus", 5, resource.FullRecovery},
		{ruleset.DnD2024, "monk", 2, "uncanny-metabolism", 1, ""},
		{ruleset.DnD2024, "barbarian", 6, "rage", 4, resource.FixedRecovery},
		{ruleset.DnD2024, "barbarian", 15, "persistent-rage", 1, ""},
		{ruleset.DnD2014, "barbarian", 1, "rage", 2, ""},
		{ruleset.DnD2014, "barbarian", 19, "rage", 6, ""},
		{ruleset.DnD2014, "druid", 2, "wild-shape", 2, resource.FullRecovery},
		{ruleset.DnD2014, "druid", 19, "wild-shape", 2, resource.FullRecovery},
		{ruleset.DnD2024, "druid", 6, "wild-shape", 3, resource.FixedRecovery},
		{ruleset.DnD2024, "druid", 5, "wild-resurgence", 1, ""},
		{ruleset.DnD2014, "cleric", 6, "channel-divinity", 2, resource.FullRecovery},
		{ruleset.DnD2024, "cleric", 6, "channel-divinity", 3, resource.FixedRecovery},
		{ruleset.DnD2014, "paladin", 5, "lay-on-hands", 25, ""},
		{ruleset.DnD2014, "paladin", 1, "divine-sense", 4, ""},
		{ruleset.DnD2024, "ranger", 10, "tireless", 3, ""},
		{ruleset.DnD2014, "rogue", 20, "stroke-of-luck", 1, resource.FullRecovery},
		{ruleset.DnD2024, "rogue", 20, "stroke-of-luck", 1, resource.FullRecovery},
		{ruleset.DnD2024, "sorcerer", 4, "sorcery-points", 4, ""},
		{ruleset.DnD2024, "sorcerer", 5, "sorcerous-restoration", 1, ""},
		{ruleset.DnD2014, "sorcerer", 19, "sorcery-points", 19, ""},
		{ruleset.DnD2014, "sorcerer", 20, "sorcery-points", 20, resource.FixedRecovery},
		{ruleset.DnD2024, "warlock", 2, "pact-recovery", 1, ""},
		{ruleset.DnD2014, "warlock", 20, "pact-recovery", 1, ""},
		{ruleset.DnD2024, "bard", 5, "bardic-inspiration", 3, resource.FullRecovery},
	} {
		r := Result{Profile: starter(tc.edition).Profile, Scores: ability.Scores{CHA: 16, WIS: 16}}
		pools := expandedClassPools(r, magic.ClassLevel{ClassID: tc.class, Level: tc.level})
		found := false
		for _, p := range pools {
			if p.Pool.Definition.ID != "class:"+tc.class+":"+tc.id {
				continue
			}
			found = true
			if p.Pool.State.Capacity != tc.cap || p.Pool.State.Remaining != tc.cap {
				t.Fatal(tc, p)
			}
			var short resource.RecoveryMode
			for _, rule := range p.Rules {
				if err := rule.Validate(); err != nil {
					t.Fatal(err)
				}
				if rule.Event == resource.ShortRest {
					short = rule.Mode
				}
			}
			if short != tc.short {
				t.Fatal(tc, p)
			}
		}
		if !found {
			t.Fatal("missing pool", tc)
		}
	}
}

func TestLegacyWildShapeCapstoneHasNoFinitePool(t *testing.T) {
	r := Result{Profile: starter(ruleset.DnD2014).Profile}
	for _, p := range expandedClassPools(r, magic.ClassLevel{ClassID: "druid", Level: 20}) {
		if p.Pool.Definition.ID == "class:druid:wild-shape" {
			t.Fatal("unlimited Wild Shape represented by finite uses")
		}
	}
}

func TestDarkLuckPoolByEdition(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		r := Result{Profile: starter(edition).Profile, Scores: ability.Scores{CHA: 16}}
		pools := expandedClassPools(r, magic.ClassLevel{ClassID: "warlock", Level: 6, SubclassID: "fiend"})
		want := int64(1)
		if edition == ruleset.DnD2024 {
			want = 3
		}
		found := false
		for _, p := range pools {
			if p.Pool.Definition.ID != "class:warlock:dark-luck" {
				continue
			}
			found = true
			if p.Pool.State.Capacity != want {
				t.Fatal("dark luck capacity or recovery", p)
			}
			if edition == ruleset.DnD2024 && len(p.Rules) != 1 || edition == ruleset.DnD2014 && len(p.Rules) != 2 {
				t.Fatal("dark luck recovery", p)
			}
		}
		if !found {
			t.Fatal("missing dark luck")
		}
	}
}

func TestPersistentRagePoolAcquisition(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		for _, level := range []int{14, 15, 20} {
			r := Result{Profile: starter(edition).Profile}
			found := false
			for _, p := range expandedClassPools(r, magic.ClassLevel{ClassID: "barbarian", Level: level}) {
				if p.Pool.Definition.ID == "class:barbarian:persistent-rage" {
					found = true
					if p.Pool.State.Capacity != 1 || len(p.Rules) != 1 || p.Rules[0].Event != resource.LongRest || p.Rules[0].Mode != resource.FullRecovery {
						t.Fatal("wrong recovery", p)
					}
				}
			}
			if found != (edition == ruleset.DnD2024 && level >= 15) {
				t.Fatal("wrong edition or level", edition, level)
			}
		}
	}
}

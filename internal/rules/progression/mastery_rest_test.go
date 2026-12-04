package progression

import (
	"reflect"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestMasteryChangesReplayBetweenLevels(t *testing.T) {
	s := fighterFour(ruleset.DnD2024)
	s.Steps[0].WeaponMastery = []string{"dagger", "longsword", "greatsword"}
	s.Steps[3].WeaponMastery = []string{"dagger"}
	s.MasteryChanges = []MasteryChange{
		{AfterLevel: 1, From: "dagger", To: "mace"},
		{AfterLevel: 1, From: "mace", To: "longbow"},
		{AfterLevel: 4, From: "longsword", To: "trident"},
	}
	r, err := Resolve(scores(), s)
	if err != nil || !reflect.DeepEqual(r.WeaponMastery.Weapons, []string{"longbow", "trident", "greatsword", "dagger"}) || r.WeaponMastery.Limit != 4 || len(r.WeaponMastery.Missing) != 0 {
		t.Fatal(r, err)
	}
	m, err := r.ActiveWeaponMastery("trident")
	if err != nil || m != weapon.Topple {
		t.Fatal(m, err)
	}
	m, err = r.ActiveWeaponMastery("longsword")
	if err != nil || m != "" {
		t.Fatal(m, err)
	}
	r.WeaponMastery.Weapons[0] = "unknown"
	if s.Steps[0].WeaponMastery[0] != "dagger" || s.MasteryChanges[1].To != "longbow" {
		t.Fatal("input history changed")
	}
	actual := s
	actual.Steps = slices.Clone(s.Steps[:3])
	actual.MasteryChanges = slices.Clone(s.MasteryChanges[:2])
	opts, err := NextOptions(scores(), actual)
	if err != nil || !slices.Contains(opts[0].WeaponMasteryOptions, "dagger") || slices.Contains(opts[0].WeaponMasteryOptions, "longbow") {
		t.Fatal(opts, err)
	}
	planned, err := PreviewPlan(scores(), actual, s.Steps[3:])
	if err != nil || !planned.WeaponMastery.Has("dagger") || len(actual.Steps) != 3 {
		t.Fatal(planned, err)
	}
}

func TestInvalidMasteryChangeHistory(t *testing.T) {
	for _, changes := range [][]MasteryChange{
		{{AfterLevel: 0, From: "dagger", To: "mace"}},
		{{AfterLevel: 5, From: "dagger", To: "mace"}},
		{{AfterLevel: 1, From: "dagger", To: "dagger"}},
		{{AfterLevel: 1, From: "dagger", To: "longsword"}},
		{{AfterLevel: 1, From: "dagger", To: "unknown"}},
		{{AfterLevel: 1, From: "trident", To: "mace"}},
		{{AfterLevel: 2, From: "dagger", To: "mace"}, {AfterLevel: 1, From: "mace", To: "longbow"}},
	} {
		s := fighterFour(ruleset.DnD2024)
		s.Steps[0].WeaponMastery = []string{"dagger", "longsword", "greatsword"}
		s.Steps[3].WeaponMastery = []string{"trident"}
		s.MasteryChanges = changes
		if r, err := Resolve(scores(), s); err == nil || !reflect.DeepEqual(r, Result{}) {
			t.Fatal("invalid changes accepted", changes, r)
		}
	}
	s := fighterFour(ruleset.DnD2014)
	s.MasteryChanges = []MasteryChange{{AfterLevel: 1, From: "dagger", To: "mace"}}
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("2014 replacement accepted")
	}
	s = fighterFour(ruleset.DnD2024)
	s.Steps[0].WeaponMastery = []string{"dagger"}
	s.MasteryChanges = []MasteryChange{{AfterLevel: 1, From: "dagger", To: "mace"}}
	r, err := Resolve(scores(), s)
	if err != nil || !reflect.DeepEqual(r.WeaponMastery.Missing, []MasteryGap{{ClassID: "fighter", ClassLevel: 1, Missing: 2}, {ClassID: "fighter", ClassLevel: 4, Missing: 1}}) || !reflect.DeepEqual(r.WeaponMastery.Weapons, []string{"mace"}) {
		t.Fatal("replacement changed quota or filled gaps", r, err)
	}
}

package progression

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestWeaponMasteryQuotaAndClassLevels(t *testing.T) {
	s := fighterFour(ruleset.DnD2024)
	s.Steps[0].WeaponMastery = []string{"dagger", "longsword", "greatsword"}
	s.Steps[3].WeaponMastery = []string{"longbow"}
	for n := 5; n <= 16; n++ {
		step := Step{ClassID: "fighter", HPMode: health.Fixed}
		switch n {
		case 6, 8, 12:
			step.ASI = []Increase{{Stat: effect.STR, Amount: 2}}
		case 14, 16:
			step.ASI = []Increase{{Stat: effect.DEX, Amount: 2}}
		}
		if n == 10 {
			step.WeaponMastery = []string{"trident"}
		}
		if n == 16 {
			step.WeaponMastery = []string{"shortbow"}
		}
		s.Steps = append(s.Steps, step)
	}
	r, err := Resolve(scores(), s)
	if err != nil || r.WeaponMastery.Limit != 6 || len(r.WeaponMastery.Weapons) != 6 || len(r.WeaponMastery.Missing) != 0 {
		t.Fatal(r, err)
	}
	m, err := r.ActiveWeaponMastery("dagger")
	if err != nil || m != weapon.Nick {
		t.Fatal(m, err)
	}
	m, err = r.ActiveWeaponMastery("mace")
	if err != nil || m != "" {
		t.Fatal("unlearned mastery", m, err)
	}
	r.WeaponMastery.Weapons[0] = "unknown"
	if s.Steps[0].WeaponMastery[0] != "dagger" {
		t.Fatal("history aliased")
	}
	s.Steps = s.Steps[:4]
	s.Steps[0].WeaponMastery = []string{"dagger"}
	r, err = Resolve(scores(), s)
	if err != nil || !reflect.DeepEqual(r.WeaponMastery.Missing, []MasteryGap{{ClassID: "fighter", ClassLevel: 1, Missing: 2}}) {
		t.Fatal(r, err)
	}
	s.Steps[3].WeaponMastery = []string{"dagger"}
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("duplicate mastery accepted")
	}
	s.Steps[3].WeaponMastery = []string{"mace", "sling"}
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("old gaps silently filled")
	}
	s.Steps[3].WeaponMastery = []string{"unknown"}
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("unknown weapon accepted")
	}
	s.Steps[3].WeaponMastery = nil
	s.Steps[1].WeaponMastery = []string{"mace"}
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("wrong level accepted")
	}
	s.Steps[1].WeaponMastery = nil
	s.Profile.Edition = ruleset.DnD2014
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("2024 mastery accepted in 2014")
	}
}

func TestWeaponMasteryOptionsUseFighterNotCharacterLevel(t *testing.T) {
	s := fighterFour(ruleset.DnD2024)
	s.Steps = s.Steps[:3]
	s.Steps[0].WeaponMastery = []string{"dagger", "longsword", "greatsword"}
	s.Steps = append(s.Steps, Step{ClassID: "wizard", HPMode: health.Fixed})
	opts, err := NextOptions(scores(), s)
	if err != nil || opts[0].ClassLevel != 4 || opts[0].WeaponMasteryRequired != 1 || len(opts[0].WeaponMasteryOptions) != 34 || opts[1].WeaponMasteryRequired != 0 {
		t.Fatal(opts, err)
	}
	for _, id := range opts[0].WeaponMasteryOptions {
		if id == "dagger" || id == "longsword" || id == "greatsword" {
			t.Fatal("already chosen weapon offered")
		}
	}
	s.Steps[3].WeaponMastery = []string{"longbow"}
	if _, err := Resolve(scores(), s); err == nil {
		t.Fatal("mastery accepted on wizard level")
	}
}

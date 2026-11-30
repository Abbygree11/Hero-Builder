package character

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
)

func fixture(t *testing.T) Input {
	t.Helper()
	item, err := inventory.NewCustom("axe", inventory.Details{Name: "Axe", Kind: inventory.Weapon, Damage: damage.Formula{{Type: damage.Force, Ability: &damage.AbilityTerm{Stat: damage.DEX, Coefficient: 2}}}, Attacks: []inventory.Attack{{ID: "normal", Name: "Normal", Mode: inventory.InheritDamage}, {ID: "utility", Name: "Utility", Mode: inventory.NoDamage}}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	return Input{Base: ability.Scores{STR: 10, DEX: 17, CON: 14, INT: 16, WIS: 12, CHA: 10}, History: health.History{{ClassID: "fighter", HitDie: 10, Mode: health.First, Constitution: 14}, {ClassID: "wizard", HitDie: 6, Mode: health.Fixed, Constitution: 14}}, Items: []inventory.Instance{item}, SelectedAC: "equipment:unarmored", Checks: []check.Request{{Kind: check.SkillCheck, Skill: check.Investigation, Rank: check.Expertise, Bonuses: []check.Bonus{{ID: "manual", Name: "Manual", Value: 2}}}, {Kind: check.SavingThrow, Stat: check.DEX, Rank: check.Proficient}, {Kind: check.AbilityCheck, Stat: check.INT}}, BaseCapacities: map[string]int64{"wind": 2}, External: map[string]bool{"equipped": true}, Derived: []effect.DerivedFact{{ID: "active", When: effect.FactCondition{All: []string{"equipped"}}}}, Sources: []effect.Source{
		{ID: "feat", Name: "Feat", Kind: effect.Feat, Effects: []effect.AbilityEffect{{ID: "dex", Stat: effect.DEX, Amount: 1}, {ID: "con", Stat: effect.CON, Amount: 2}}, Bonuses: []effect.NumericEffect{{ID: "hp", Target: effect.Target{Kind: effect.MaximumHP}, PerLevel: 2}}},
		{ID: "ring", Name: "Ring", Kind: effect.Item, Bonuses: []effect.NumericEffect{{ID: "skill", Target: effect.Target{Kind: effect.SkillBonus, ID: "investigation"}, Fixed: 3, Condition: "active"}, {ID: "int", Target: effect.Target{Kind: effect.AbilityCheckBonus, ID: "int"}, Fixed: 1}, {ID: "save", Target: effect.Target{Kind: effect.SaveBonus, ID: "dex"}, Fixed: 2}, {ID: "ac", Target: effect.Target{Kind: effect.ArmorClass}, Fixed: 1}, {ID: "pool", Target: effect.Target{Kind: effect.ResourceCapacity, ID: "wind"}, Fixed: 1}}},
	}}
}
func TestSnapshot(t *testing.T) {
	in := fixture(t)
	before, _ := json.Marshal(in)
	a, e := Calculate(in)
	if e != nil {
		t.Fatal(e)
	}
	if a.Level != 2 || a.Proficiency != 2 || a.Abilities.Scores.DEX != 18 || a.HP.Maximum != 24 || a.AC.AC != 15 || a.Checks[0].Total != 13 || a.Checks[1].Total != 8 || a.Checks[2].Total != 4 || a.Capacities["wind"] != 3 || a.Attacks[0].Formula[0].Flat != 8 || a.Attacks[1].Formula != nil {
		t.Fatalf("%+v", a)
	}
	b, e := Calculate(in)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal("not repeatable", e)
	}
	a.Attacks[0].Formula[0].Flat = 100
	a.Facts.Values["equipped"] = false
	a.Capacities["wind"] = 0
	after, _ := json.Marshal(in)
	if string(before) != string(after) {
		t.Fatal("mutated input")
	}
	in.Sources = in.Sources[1:]
	in.External["equipped"] = false
	b, e = Calculate(in)
	if e != nil || b.HP.Maximum != 18 || b.AC.AC != 14 || b.Checks[0].Total != 10 || b.Attacks[0].Formula[0].Flat != 6 || b.Capacities["wind"] != 3 {
		t.Fatalf("%+v %v", b, e)
	}
}
func TestSnapshotErrors(t *testing.T) {
	for _, change := range []func(*Input){
		func(i *Input) { i.External = nil }, func(i *Input) { i.History = nil }, func(i *Input) { i.SelectedAC = "missing" }, func(i *Input) { i.BaseCapacities = nil }, func(i *Input) { i.Items = append(i.Items, i.Items[0]) }, func(i *Input) { i.Checks[0].Stat = "bad" }, func(i *Input) { i.BaseCapacities["wind"] = -2 }, func(i *Input) { i.Sources[1].Bonuses[4].Fixed = -3 }, func(i *Input) { i.Sources[1].Bonuses[3].Fixed = 1000; i.Sources[1].Bonuses[3].PerLevel = 1 },
	} {
		in := fixture(t)
		change(&in)
		r, e := Calculate(in)
		if e == nil || !reflect.DeepEqual(r, Snapshot{}) {
			t.Fatalf("partial result %+v %v", r, e)
		}
	}
}

package inventory

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
)

func attackTemplate() Template {
	t := sample()
	t.Details.Attacks = []Attack{
		{ID: "normal", Name: "Normal", Mode: InheritDamage},
		{ID: "special", Name: "Special", Mode: OverrideDamage, Damage: damage.Formula{{Type: damage.Force, Dice: &dice.Pool{Count: 3, Sides: 10}}}},
	}
	return t
}

func TestAttackInheritance(t *testing.T) {
	tpl := attackTemplate()
	i, err := FromTemplate("item", tpl, 1)
	if err != nil {
		t.Fatal(err)
	}
	d := i.Details.Clone()
	d.Damage = damage.Formula{{Type: damage.Force, Dice: &dice.Pool{Count: 2, Sides: 8}}, {Type: damage.Fire, Dice: &dice.Pool{Count: 2, Sides: 4}}, {Type: damage.Psychic, Dice: &dice.Pool{Count: 1, Sides: 6}}}
	changed, err := i.Edit(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id   string
		want damage.Formula
		mean int64
	}{
		{"normal", d.Damage, 35}, {"special", tpl.Details.Attacks[1].Damage, 33},
	} {
		f, err := changed.Details.AttackDamage(tc.id)
		if err != nil || !reflect.DeepEqual(f, tc.want) {
			t.Fatalf("%s: %+v %v", tc.id, f, err)
		}
		s, err := f.Summarize()
		if err != nil || s.Total.MeanTwice != tc.mean {
			t.Fatalf("%+v %v", s, err)
		}
		f[0].Dice.Count = 99
		again, err := changed.Details.AttackDamage(tc.id)
		if err != nil || !reflect.DeepEqual(again, tc.want) {
			t.Fatal("aliased resolved formula")
		}
	}
	if i.Details.Damage[0].Dice.Sides != 12 || tpl.Details.Attacks[1].Damage[0].Dice.Count != 3 {
		t.Fatal("mutated original")
	}
}

func TestAttackCRUD(t *testing.T) {
	i, err := FromTemplate("item", attackTemplate(), 1)
	if err != nil {
		t.Fatal(err)
	}
	a := Attack{ID: "custom", Name: "Custom", Mode: OverrideDamage, Damage: damage.Formula{{Type: damage.Cold, Dice: &dice.Pool{Count: 4, Sides: 6}}}}
	added, err := i.AddAttack(a)
	if err != nil || !added.Customized || len(added.Details.Attacks) != 3 || len(i.Details.Attacks) != 2 {
		t.Fatalf("%+v %v", added, err)
	}
	a.Damage[0].Dice.Count = 99
	if added.Details.Attacks[2].Damage[0].Dice.Count != 4 {
		t.Fatal("aliased input")
	}
	edited, err := added.EditAttack(Attack{ID: "custom", Name: "Utility", Mode: NoDamage})
	if err != nil {
		t.Fatal(err)
	}
	f, err := edited.Details.AttackDamage("custom")
	if err != nil || f != nil {
		t.Fatalf("no damage %+v %v", f, err)
	}
	removed, err := edited.RemoveAttack("normal")
	if err != nil || len(removed.Details.Attacks) != 2 || removed.Details.Attacks[0].ID != "special" {
		t.Fatalf("%+v %v", removed, err)
	}
	b, err := json.Marshal(removed)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Instance
	if err = json.Unmarshal(b, &decoded); err != nil || decoded.Validate() != nil || !reflect.DeepEqual(removed, decoded) {
		t.Fatalf("roundtrip %+v %v", decoded, err)
	}
	d := decoded.Details.Clone()
	d.Damage[0].Dice.Count = 2
	next, err := decoded.Edit(d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = next.Details.AttackDamage("normal"); err == nil {
		t.Fatal("deleted attack resurrected")
	}
	copy, err := next.Copy("copy", 1)
	if err != nil {
		t.Fatal(err)
	}
	copy.Details.Attacks[0].Damage[0].Dice.Count = 7
	if next.Details.Attacks[0].Damage[0].Dice.Count != 3 {
		t.Fatal("copy alias")
	}
}

func TestAttackValidation(t *testing.T) {
	tpl := attackTemplate()
	i, _ := FromTemplate("item", tpl, 1)
	for _, a := range []Attack{
		{ID: "normal", Name: "Duplicate", Mode: InheritDamage},
		{ID: "", Name: "Invalid", Mode: NoDamage},
		{ID: "x", Name: "", Mode: NoDamage},
		{ID: "x", Name: "Invalid", Mode: "unknown"},
		{ID: "x", Name: "Invalid", Mode: OverrideDamage},
		{ID: "x", Name: "Invalid", Mode: OverrideDamage, Damage: damage.Formula{{Type: "bad"}}},
		{ID: "x", Name: "Invalid", Mode: InheritDamage, Damage: tpl.Details.Damage},
		{ID: "x", Name: "Invalid", Mode: NoDamage, Damage: tpl.Details.Damage},
	} {
		if got, err := i.AddAttack(a); err == nil || !reflect.DeepEqual(got, Instance{}) {
			t.Errorf("accepted %+v", a)
		}
	}
	if _, err := i.EditAttack(Attack{ID: "missing", Name: "Missing", Mode: NoDamage}); err == nil {
		t.Fatal("missing edit")
	}
	if _, err := i.RemoveAttack("missing"); err == nil {
		t.Fatal("missing delete")
	}
	d := i.Details.Clone()
	d.Damage = nil
	if _, err := i.Edit(d); err == nil {
		t.Fatal("inherit without base")
	}
	d.Attacks = nil
	if _, err := i.Edit(d); err != nil {
		t.Fatal(err)
	}
	d = i.Details.Clone()
	d.Attacks = append(d.Attacks, d.Attacks[0])
	if _, err := i.Edit(d); err == nil {
		t.Fatal("duplicate in bulk edit")
	}
	d.Attacks = make([]Attack, MaxAttacks+1)
	if _, err := i.Edit(d); err == nil {
		t.Fatal("too many attacks")
	}
}

func TestAttackSnapshotIsolation(t *testing.T) {
	tpl := attackTemplate()
	a, _ := FromTemplate("a", tpl, 1)
	b, _ := FromTemplate("b", tpl, 1)
	a.Details.Attacks[1].Damage[0].Dice.Sides = 4
	if b.Details.Attacks[1].Damage[0].Dice.Sides != 10 || tpl.Details.Attacks[1].Damage[0].Dice.Sides != 10 {
		t.Fatal("template alias")
	}
	next, err := b.EditAttack(b.Details.Attacks[1])
	if err != nil || next.Customized {
		t.Fatal("no-op edit customized")
	}
}

package inventory

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
)

func TestDynamicAttackInheritance(t *testing.T) {
	tpl := attackTemplate()
	tpl.Details.Damage[0].Ability = &damage.AbilityTerm{Stat: damage.DEX, Coefficient: 2}
	tpl.Details.Attacks[1].Damage[0].Ability = &damage.AbilityTerm{Stat: damage.INT, Coefficient: 1}
	a, e := FromTemplate("a", tpl, 1)
	if e != nil {
		t.Fatal(e)
	}
	b, e := FromTemplate("b", tpl, 1)
	if e != nil {
		t.Fatal(e)
	}
	d := a.Details.Clone()
	d.Damage[0].Ability.Coefficient = 3
	a, e = a.Edit(d)
	if e != nil {
		t.Fatal(e)
	}
	s := ability.Scores{STR: 10, DEX: 18, CON: 14, INT: 16, WIS: 12, CHA: 10}
	for _, tc := range []struct {
		d    Details
		id   string
		flat int
	}{{a.Details, "normal", 12}, {b.Details, "normal", 8}, {a.Details, "special", 3}} {
		f, e := tc.d.ResolveAttackDamage(tc.id, &s, ability.Standard)
		if e != nil || f[0].Flat != tc.flat {
			t.Fatalf("%+v %v", f, e)
		}
	}
	s.DEX = 20
	f, e := a.Details.ResolveAttackDamage("normal", &s, ability.Standard)
	if e != nil || f[0].Flat != 15 {
		t.Fatalf("%+v %v", f, e)
	}
	raw, e := a.Details.AttackDamage("normal")
	if e != nil {
		t.Fatal(e)
	}
	raw[0].Ability.Coefficient = 99
	if a.Details.Damage[0].Ability.Coefficient != 3 || tpl.Details.Damage[0].Ability.Coefficient != 2 {
		t.Fatal("alias")
	}
	data, e := json.Marshal(a)
	if e != nil {
		t.Fatal(e)
	}
	var decoded Instance
	if e = json.Unmarshal(data, &decoded); e != nil || decoded.Validate() != nil || !reflect.DeepEqual(a, decoded) {
		t.Fatalf("%+v %v", decoded, e)
	}
	copy, e := decoded.Copy("copy", 1)
	if e != nil {
		t.Fatal(e)
	}
	copy.Details.Attacks[1].Damage[0].Ability.Coefficient = 9
	if decoded.Details.Attacks[1].Damage[0].Ability.Coefficient != 1 {
		t.Fatal("copy alias")
	}
	if f, e = decoded.Details.ResolveAttackDamage("normal", nil, ability.Standard); e == nil || f != nil {
		t.Fatal("missing context")
	}
	decoded, e = decoded.AddAttack(Attack{ID: "utility", Name: "Utility", Mode: NoDamage})
	if e != nil {
		t.Fatal(e)
	}
	if f, e = decoded.Details.ResolveAttackDamage("utility", nil, ability.Standard); e != nil || f != nil {
		t.Fatal("no damage")
	}
	if f, e = decoded.Details.ResolveAttackDamage("missing", &s, ability.Standard); e == nil || f != nil {
		t.Fatal("missing attack")
	}
}

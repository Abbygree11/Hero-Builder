package inventory

import (
	"encoding/json"
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"reflect"
	"testing"
)

func acNumber(v int) *int { return &v }
func TestEquippedAC(t *testing.T) {
	a, e := NewCustom("armor", Details{Name: "Custom medium", Kind: Armor, Armor: &ArmorSpec{Category: MediumArmor, Formula: armor.Formula{Base: 14, Terms: []armor.Term{{Stat: armor.DEX, Cap: acNumber(2)}}}}}, 1)
	if e != nil {
		t.Fatal(e)
	}
	sh, e := NewCustom("shield", Details{Name: "Custom shield", Kind: Shield, ShieldAC: acNumber(3)}, 1)
	if e != nil {
		t.Fatal(e)
	}
	s := ability.Scores{STR: 10, DEX: 18, CON: 14, INT: 16, WIS: 12, CHA: 10}
	items := []Instance{a, sh}
	for _, tc := range []struct {
		eq       Equipment
		selected string
		want     int64
	}{{Equipment{ArmorID: "armor", ShieldID: "shield", ShieldTrained: true}, "equipment:armor", 19}, {Equipment{ArmorID: "armor", ShieldID: "shield"}, "equipment:armor", 16}, {Equipment{ArmorID: "armor"}, "equipment:armor", 16}, {Equipment{}, "equipment:unarmored", 14}} {
		r, e := tc.eq.CalculateAC(items, s, ability.Standard, nil, tc.selected, nil)
		if e != nil || r.AC != tc.want {
			t.Fatalf("%+v %v want %d", r, e, tc.want)
		}
	}
	data, e := json.Marshal(a)
	if e != nil {
		t.Fatal(e)
	}
	var decoded Instance
	if e = json.Unmarshal(data, &decoded); e != nil || !reflect.DeepEqual(a, decoded) || decoded.Validate() != nil {
		t.Fatalf("roundtrip %+v %v", decoded, e)
	}
	cp, e := a.Copy("copy", 1)
	if e != nil {
		t.Fatal(e)
	}
	*cp.Details.Armor.Formula.Terms[0].Cap = 7
	if *a.Details.Armor.Formula.Terms[0].Cap != 2 {
		t.Fatal("alias")
	}
}
func TestInvalidEquipment(t *testing.T) {
	for _, d := range []Details{{Name: "wrong", Kind: Other, ShieldAC: acNumber(2)}, {Name: "wrong", Kind: Shield, ShieldAC: acNumber(-1)}, {Name: "wrong", Kind: Armor, Armor: &ArmorSpec{Category: "bad"}}, {Name: "wrong", Kind: Armor, Armor: &ArmorSpec{Category: HeavyArmor, Formula: armor.Formula{Base: -1}}}} {
		if d.Validate() == nil {
			t.Fatal("invalid details")
		}
	}
	a, _ := NewCustom("a", Details{Name: "Unknown armor", Kind: Armor}, 1)
	s := ability.Scores{STR: 10, DEX: 18, CON: 14, INT: 16, WIS: 12, CHA: 10}
	for _, tc := range []struct {
		eq    Equipment
		items []Instance
	}{{Equipment{ArmorID: "a"}, []Instance{a}}, {Equipment{ShieldID: "a"}, []Instance{a}}, {Equipment{ArmorID: "missing"}, []Instance{a}}, {Equipment{}, []Instance{a, a}}} {
		if _, e := tc.eq.CalculateAC(tc.items, s, ability.Standard, nil, "equipment:unarmored", nil); e == nil {
			t.Fatal("invalid equipment")
		}
	}
}

package inventory

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
)

func number(v int64) *int64 { return &v }
func sample() Template {
	return Template{Ref: Reference{ID: "axe", Version: "1", SourceID: "srd", Origin: Official}, Details: Details{Name: "Axe", Kind: Weapon, WeightMilliLB: number(7000), ValueCP: number(3000), Tags: []string{"heavy"}, Damage: damage.Formula{{Type: damage.Slashing, Dice: &dice.Pool{Count: 1, Sides: 12}}}}}
}
func TestTemplateIsolation(t *testing.T) {
	tpl := sample()
	a, e := FromTemplate("a", tpl, 1)
	if e != nil {
		t.Fatal(e)
	}
	b, e := FromTemplate("b", tpl, 1)
	if e != nil {
		t.Fatal(e)
	}
	d := a.Details.Clone()
	d.Name = "Force axe"
	d.Damage = damage.Formula{{Type: damage.Force, Dice: &dice.Pool{Count: 2, Sides: 8}}, {Type: damage.Fire, Dice: &dice.Pool{Count: 2, Sides: 4}}}
	d.Tags[0] = "custom"
	*d.ValueCP = 0
	changed, e := a.Edit(d)
	if e != nil {
		t.Fatal(e)
	}
	if !changed.Customized || changed.Origin == nil || *changed.Origin != tpl.Ref || a.Customized || a.Details.Name != "Axe" {
		t.Fatal("provenance or edit")
	}
	sum, e := changed.Details.Damage.Summarize()
	if e != nil || sum.Total.MeanTwice != 28 {
		t.Fatalf("damage %+v %v", sum, e)
	}
	d.Damage[0].Dice.Count = 9
	d.Tags[0] = "mutated"
	*d.ValueCP = 99
	if changed.Details.Damage[0].Dice.Count != 2 || changed.Details.Tags[0] != "custom" || *changed.Details.ValueCP != 0 {
		t.Fatal("input alias")
	}
	a.Details.Damage[0].Dice.Sides = 4
	a.Details.Tags[0] = "x"
	*a.Details.WeightMilliLB = 0
	a.Origin.Version = "2"
	if !reflect.DeepEqual(b.Details, tpl.Details) || tpl.Details.Damage[0].Dice.Sides != 12 || tpl.Ref.Version != "1" || changed.Origin.Version != "1" {
		t.Fatal("template or instance alias")
	}
}
func TestCustomAndCopy(t *testing.T) {
	a, e := NewCustom("armor", Details{Name: "Custom armor", Kind: Armor}, 1)
	if e != nil || !a.Customized || a.Origin != nil {
		t.Fatalf("%+v %v", a, e)
	}
	b, e := a.Copy("armor2", 2)
	if e != nil || b.ID != "armor2" || b.Quantity != 2 {
		t.Fatalf("%+v %v", b, e)
	}
	if _, e = a.Copy("armor", 1); e == nil {
		t.Fatal("same ID")
	}
	if _, e = a.WithQuantity(0); e == nil {
		t.Fatal("zero quantity")
	}
	b, e = b.WithQuantity(3)
	if e != nil || b.Quantity != 3 || a.Quantity != 1 {
		t.Fatal("quantity")
	}
	data, e := json.Marshal(b)
	if e != nil {
		t.Fatal(e)
	}
	var decoded Instance
	if e = json.Unmarshal(data, &decoded); e != nil || decoded.Validate() != nil || !reflect.DeepEqual(b, decoded) {
		t.Fatalf("roundtrip %+v %v", decoded, e)
	}
}
func TestValidation(t *testing.T) {
	for _, k := range []Kind{Weapon, Armor, Shield, Accessory, Tool, Consumable, Container, Other} {
		if e := (Details{Name: "x", Kind: k}).Validate(); e != nil {
			t.Fatal(e)
		}
	}
	for _, d := range []Details{{Name: "", Kind: Other}, {Name: "x", Kind: "bad"}, {Name: "x", Kind: Other, WeightMilliLB: number(-1)}, {Name: "x", Kind: Other, ValueCP: number(-1)}, {Name: "x", Kind: Other, Tags: []string{"x", "x"}}, {Name: "x", Kind: Other, Tags: []string{" "}}, {Name: "x", Kind: Other, Damage: damage.Formula{{Type: "bad"}}}} {
		if _, e := NewCustom("a", d, 1); e == nil {
			t.Errorf("accepted %+v", d)
		}
	}
	tpl := sample()
	for _, r := range []Reference{{}, {ID: "x", Version: "1", SourceID: "s", Origin: "bad"}} {
		bad := tpl
		bad.Ref = r
		if _, e := FromTemplate("a", bad, 1); e == nil {
			t.Error("bad reference")
		}
	}
	for _, q := range []int64{0, -1, MaxQuantity + 1} {
		if _, e := FromTemplate("a", tpl, q); e == nil {
			t.Error("bad quantity")
		}
	}
	a, _ := FromTemplate("a", tpl, 1)
	a.Origin = nil
	if a.Validate() == nil {
		t.Error("missing origin")
	}
	if _, e := a.Edit(tpl.Details); e == nil {
		t.Error("invalid instance edit")
	}
	if _, e := NewCustom(" bad", tpl.Details, 1); e == nil {
		t.Error("bad ID")
	}
}
func TestCopyAndNoOp(t *testing.T) {
	tpl := sample()
	a, _ := FromTemplate("a", tpl, 1)
	b, e := a.Edit(a.Details)
	if e != nil || b.Customized {
		t.Fatal("no-op customized")
	}
	c, e := a.Copy("c", 1)
	if e != nil || c.Customized {
		t.Fatal("copy")
	}
	c.Details.Damage[0].Dice.Count = 2
	c.Origin.Version = "changed"
	if a.Details.Damage[0].Dice.Count != 1 || a.Origin.Version != "1" {
		t.Fatal("copy alias")
	}
}

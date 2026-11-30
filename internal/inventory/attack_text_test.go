package inventory

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestAttackTextInheritance(t *testing.T) {
	tpl := attackTemplate()
	tpl.Details.Description = "Item rules"
	tpl.Details.Attacks[0].InheritDescription = true
	tpl.Details.Attacks[1].Description = "Special rules"
	tpl.Details.Attacks[1].Notes = "Reminder"
	a, err := FromTemplate("a", tpl, 1)
	if err != nil {
		t.Fatal(err)
	}
	b, err := FromTemplate("b", tpl, 1)
	if err != nil {
		t.Fatal(err)
	}
	d := a.Details.Clone()
	d.Description = "Updated item rules"
	a, err = a.Edit(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		d    Details
		id   string
		want AttackText
	}{
		{a.Details, "normal", AttackText{Description: "Updated item rules", Inherited: true}},
		{b.Details, "normal", AttackText{Description: "Item rules", Inherited: true}},
		{a.Details, "special", AttackText{Description: "Special rules", Notes: "Reminder"}},
	} {
		got, err := tc.d.AttackText(tc.id)
		if err != nil || got != tc.want {
			t.Fatalf("%+v %v; want %+v", got, err, tc.want)
		}
	}
}

func TestAttackTextEditAndRoundTrip(t *testing.T) {
	tpl := attackTemplate()
	tpl.Details.Attacks[0].Description = "Original"
	a, err := FromTemplate("a", tpl, 1)
	if err != nil {
		t.Fatal(err)
	}
	attack := a.Details.Attacks[0]
	attack.Description = "New rules"
	attack.Notes = "Personal note\nSecond line"
	b, err := a.EditAttack(attack)
	if err != nil || !b.Customized {
		t.Fatalf("%+v %v", b, err)
	}
	if tpl.Details.Attacks[0].Description != "Original" || a.Details.Attacks[0].Description != "Original" {
		t.Fatal("mutated origin")
	}
	data, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Instance
	if err = json.Unmarshal(data, &decoded); err != nil || decoded.Validate() != nil || !reflect.DeepEqual(b, decoded) {
		t.Fatalf("roundtrip %+v %v", decoded, err)
	}
	got, err := decoded.Details.AttackText("normal")
	if err != nil || got != (AttackText{Description: attack.Description, Notes: attack.Notes}) {
		t.Fatalf("%+v %v", got, err)
	}
	copy, err := decoded.Copy("copy", 1)
	if err != nil {
		t.Fatal(err)
	}
	attack.Description = ""
	attack.Notes = ""
	copy, err = copy.EditAttack(attack)
	if err != nil {
		t.Fatal(err)
	}
	got, err = copy.Details.AttackText("normal")
	if err != nil || got != (AttackText{}) || decoded.Details.Attacks[0].Description != "New rules" {
		t.Fatalf("clear %+v %v", got, err)
	}
}

func TestAttackTextValidation(t *testing.T) {
	i, err := FromTemplate("a", attackTemplate(), 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []Attack{
		{ID: "x", Name: "x", Mode: NoDamage, Description: strings.Repeat("a", MaxAttackText+1)},
		{ID: "x", Name: "x", Mode: NoDamage, Notes: strings.Repeat("a", MaxAttackText+1)},
		{ID: "x", Name: "x", Mode: NoDamage, InheritDescription: true, Description: "Ambiguous"},
	} {
		if got, err := i.AddAttack(a); err == nil || !reflect.DeepEqual(got, Instance{}) {
			t.Errorf("invalid text accepted")
		}
	}
	if _, err := i.Details.AttackText("missing"); err == nil {
		t.Fatal("unknown attack")
	}
	d := i.Details.Clone()
	d.Name = ""
	if _, err := d.AttackText("normal"); err == nil {
		t.Fatal("invalid item")
	}
	i, err = i.AddAttack(Attack{ID: "utility", Name: "Utility", Mode: NoDamage, Description: "Support", Notes: "Reminder"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := i.Details.AttackText("utility")
	if err != nil || got.Description != "Support" || got.Notes != "Reminder" {
		t.Fatalf("%+v %v", got, err)
	}
}

package character

import (
	"reflect"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterEquipment2024Packages(t *testing.T) {
	d := starterDraft(ruleset.DnD2024)
	d.Selection.Choices["acolyte"]["equipment"] = []string{"package"}
	r, err := PreviewStarterEquipment(d, "fighter", &StarterEquipmentChoices{ClassPackage: "b"})
	if err != nil || r.GoldGP != 19 || len(r.Items) != 12 || len(r.Missing) != 0 || len(r.Pending) != 1 {
		t.Fatal(r, err)
	}
	found := false
	for _, i := range r.Items {
		if i.Origin.ID == "arrow" && i.Quantity == 20 {
			found = true
		}
	}
	if !found {
		t.Fatal("arrows not granted")
	}
	r, err = PreviewStarterEquipment(d, "fighter", &StarterEquipmentChoices{ClassPackage: "a"})
	if err != nil || r.GoldGP != 12 || len(r.Pending) != 3 || r.Pending[1].ItemID != "javelin" || r.Pending[1].Quantity != 8 {
		t.Fatal(r, err)
	}
	d.Selection.Choices["acolyte"]["equipment"] = []string{"gold"}
	r, err = PreviewStarterEquipment(d, "fighter", &StarterEquipmentChoices{ClassPackage: "c"})
	if err != nil || r.GoldGP != 205 || len(r.Items) != 0 || len(r.Pending) != 0 {
		t.Fatal(r, err)
	}
	d.Selection.BackgroundID = "sage"
	d.Selection.BackgroundASI = []origin.Increase{{Stat: effect.INT, Amount: 2}, {Stat: effect.WIS, Amount: 1}}
	d.Selection.Choices = map[string]map[string][]string{"sage": {"equipment": {"package"}}}
	r, err = PreviewStarterEquipment(d, "wizard", &StarterEquipmentChoices{ClassPackage: "a"})
	if err != nil || r.GoldGP != 13 || r.FocusItemID != "starter:class:quarterstaff:1" || len(r.Pending) != 1 {
		t.Fatal(r, err)
	}
	ids := map[string]bool{}
	daggers, staves := 0, 0
	for _, i := range r.Items {
		if ids[i.ID] {
			t.Fatal("duplicate instance ID")
		}
		ids[i.ID] = true
		switch i.Origin.ID {
		case "dagger":
			daggers++
		case "quarterstaff":
			staves++
		}
	}
	if daggers != 2 || staves != 2 {
		t.Fatal(r)
	}
}

func TestStarterEquipment2014AndDraft(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2014)
	d.Choices.Equipment = &StarterEquipmentChoices{AcolytePrayer: "wheel"}
	p, err := PreviewBuilderDraft(d)
	if err != nil || p.CreationEquipment.GoldGP != 15 || len(p.CreationEquipment.Items) != 6 || !reflect.DeepEqual(p.CreationEquipment.Missing, []string{"class-equipment-2014"}) {
		t.Fatal(p, err)
	}
	if !slices.ContainsFunc(p.CreationEquipment.Items, func(i inventory.Instance) bool { return i.Origin.ID == "prayer-wheel" }) {
		t.Fatal("prayer choice missing")
	}
	b, err := EncodeBuilderDraft(d)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeBuilderDraft(b)
	if err != nil || !reflect.DeepEqual(decoded, d) {
		t.Fatal(decoded, err)
	}
	d.Choices.Equipment.ClassPackage = "a"
	if _, err := PreviewBuilderDraft(d); err == nil {
		t.Fatal("2024 class package accepted in 2014")
	}
}

package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func Test2014StarterClassPackagesAndGold(t *testing.T) {
	d := starterDraft(ruleset.DnD2014)
	choices := StarterEquipmentChoices{ClassPackage: "standard", AcolytePrayer: "book", Legacy: &LegacyClassEquipment{
		Armor: "leather-armor", Martial: []string{"longbow", "longbow"}, Ranged: "handaxes", Pack: "explorer-pack",
	}}
	p, err := PreviewStarterEquipment(d, "fighter", &choices)
	if err != nil || p.GoldGP != 15 || len(p.Missing) != 0 || len(p.Pending) != 0 {
		t.Fatal(p, err)
	}
	seen := map[string]bool{}
	bows, axes, arrows := 0, 0, int64(0)
	for _, i := range p.Items {
		if seen[i.ID] {
			t.Fatal("duplicate owned ID")
		}
		seen[i.ID] = true
		switch i.Origin.ID {
		case "longbow":
			bows++
		case "handaxe":
			axes++
		case "arrow":
			arrows += i.Quantity
		}
	}
	if bows != 3 || axes != 2 || arrows != 20 {
		t.Fatal(p)
	}
	choices.Legacy = &LegacyClassEquipment{Armor: "chain-mail", Martial: []string{"longsword"}, Shield: true, Ranged: "light-crossbow", Pack: "dungeoneer-pack"}
	p, err = PreviewStarterEquipment(d, "fighter", &choices)
	if err != nil || len(p.Missing) != 0 || len(p.Pending) != 0 {
		t.Fatal(p, err)
	}
	choices.Legacy.Martial[0] = "dagger"
	if _, err := PreviewStarterEquipment(d, "fighter", &choices); err == nil {
		t.Fatal("simple weapon accepted as martial")
	}
	choices.Legacy = &LegacyClassEquipment{Weapon: "dagger", Focus: "wand", Pack: "scholar-pack"}
	p, err = PreviewStarterEquipment(d, "wizard", &choices)
	if err != nil || p.FocusItemID != "starter:class:arcane-focus-wand:1" || p.GoldGP != 15 || len(p.Pending) != 0 {
		t.Fatal(p, err)
	}
	choices = StarterEquipmentChoices{ClassPackage: "gold", GoldRolls: []int{1, 2, 3, 4, 4}}
	p, err = PreviewStarterEquipment(d, "fighter", &choices)
	if err != nil || p.GoldGP != 140 || len(p.Items) != 0 || len(p.Pending) != 0 || len(p.Missing) != 0 {
		t.Fatal(p, err)
	}
	choices.GoldRolls = []int{1, 2, 3, 4}
	p, err = PreviewStarterEquipment(d, "wizard", &choices)
	if err != nil || p.GoldGP != 100 || len(p.Items) != 0 {
		t.Fatal(p, err)
	}
	choices.GoldRolls[0] = 5
	if _, err := PreviewStarterEquipment(d, "wizard", &choices); err == nil {
		t.Fatal("invalid d4 accepted")
	}
	choices.GoldRolls[0] = 1
	choices.AcolytePrayer = "book"
	if _, err := PreviewStarterEquipment(d, "wizard", &choices); err == nil {
		t.Fatal("gold plus background equipment")
	}
}

func Test2014ClassGearSavedChoices(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2014)
	d.Choices.Equipment = &StarterEquipmentChoices{ClassPackage: "gold", GoldRolls: []int{1, 2, 3, 4, 4}}
	b, err := EncodeBuilderDraft(d)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeBuilderDraft(b)
	if err != nil || !reflect.DeepEqual(decoded, d) {
		t.Fatal(decoded, err)
	}
	p, err := PreviewBuilderDraft(decoded)
	if err != nil || p.CreationEquipment.GoldGP != 140 || len(p.CreationEquipment.Items) != 0 {
		t.Fatal(p, err)
	}
	d = builderDraftFixture(t, ruleset.DnD2024)
	d.Choices.Equipment = &StarterEquipmentChoices{ClassPackage: "c", GoldRolls: []int{4}}
	if _, err := PreviewBuilderDraft(d); err == nil {
		t.Fatal("2014 roll accepted in 2024")
	}
}

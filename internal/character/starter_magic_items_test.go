package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterPassiveMagicItems(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		base, err := ProjectStarterSheet(d, 1)
		if err != nil {
			t.Fatal(err)
		}
		apply := func(c StarterInventoryChange, id string) {
			t.Helper()
			next, err := ApplyStarterInventory(d, c, id)
			if err != nil {
				t.Fatal(err)
			}
			d = next
		}
		ids := make([]string, 4)
		for i, name := range []string{"cloak-of-protection", "ring-of-protection", "bracers-of-defense", "stone-of-good-luck-luckstone"} {
			ids[i] = fmt.Sprintf("acquired:%064x", i+1)
			apply(StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-magic-items", ItemID: name, Quantity: 1}}, ids[i])
		}
		if _, err := ApplyStarterInventory(d, StarterInventoryChange{ActivateMagic: &ids[0]}, ""); err == nil {
			t.Fatal("unattuned item activated")
		}
		for i := 0; i < 3; i++ {
			apply(StarterInventoryChange{Attune: &ids[i]}, "")
			apply(StarterInventoryChange{ActivateMagic: &ids[i]}, "")
		}
		sheet, err := ProjectStarterSheet(d, 1)
		if err != nil || sheet.ArmorClass != base.ArmorClass+4 {
			t.Fatal("worn item bonuses", sheet.ArmorClass, err)
		}
		var saveBase int64
		for i, c := range base.Checks {
			if c.Kind == check.SavingThrow && c.ID == "wis" {
				saveBase = int64(c.Total)
				if sheet.Checks[i].Total != c.Total+2 {
					t.Fatal("save bonuses missing")
				}
			}
		}
		rolled, err := ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SavingThrow, ID: "wis", Faces: &roll.Faces{D20: []int{10}}}, nil)
		if err != nil || rolled.Starter.RollHistory[0].Free.Result.Total != 12+saveBase {
			t.Fatal("save roll bonus missing", err)
		}
		apply(StarterInventoryChange{Unattune: &ids[1]}, "")
		apply(StarterInventoryChange{Attune: &ids[3]}, "")
		apply(StarterInventoryChange{ActivateMagic: &ids[3]}, "")
		sheet, err = ProjectStarterSheet(d, 1)
		if err != nil || sheet.ArmorClass != base.ArmorClass+3 || sheet.Initiative.Total != base.Initiative.Total+1 {
			t.Fatal("luckstone or release", err)
		}
		armorID := fmt.Sprintf("acquired:%064x", 5)
		apply(StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-starter-gear", ItemID: "chain-mail", Quantity: 1}}, armorID)
		apply(StarterInventoryChange{Equip: &StarterEquipmentSelection{ArmorID: armorID}}, "")
		sheet, err = ProjectStarterSheet(d, 1)
		if err != nil || sheet.ArmorClass != 18 {
			t.Fatal("bracers must not work with armor", sheet.ArmorClass, err)
		}
		apply(StarterInventoryChange{Remove: &StarterItemRemoval{InstanceID: ids[0], Quantity: 1}}, "")
		sheet, err = ProjectStarterSheet(d, 1)
		if err != nil || sheet.ArmorClass != 17 || len(sheet.ActiveMagicItemIDs) != 2 {
			t.Fatal("removed item still grants effects", err)
		}
	}
}

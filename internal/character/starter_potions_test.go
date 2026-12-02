package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestDrinkStarterPotion(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		const id = "acquired:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		catalog, name := "srd-magic-items", "potion-of-healing-common"
		if edition == ruleset.DnD2024 {
			catalog, name = "srd-gear", "potion-of-healing"
		}
		d, err = ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: catalog, ItemID: name, Quantity: 2}}, id)
		if err != nil {
			t.Fatal(err)
		}
		maxHP := d.Starter.CurrentHP
		d, err = ApplyStarterManualHP(d, maxHP-3)
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 25)
		if err != nil {
			t.Fatal(err)
		}
		bad := StarterInventoryChange{DrinkPotion: &StarterPotionUse{InstanceID: id, Faces: []int{5, 1}}}
		if _, err := ApplyStarterInventory(d, bad, ""); err == nil {
			t.Fatal("invalid potion dice accepted")
		}
		use := StarterInventoryChange{DrinkPotion: &StarterPotionUse{InstanceID: id, Faces: []int{2, 3}}}
		next, err := ApplyStarterInventory(d, use, "")
		if err != nil || next.Starter.CurrentHP != maxHP || next.Starter.Items[len(next.Starter.Items)-1].Quantity != 1 || next.Starter.RollHistory[0].Free.Result.Total != 7 {
			t.Fatal("potion transition", err)
		}
		if next.Starter.Turn.MainAvailable != (edition == ruleset.DnD2024) || next.Starter.Turn.BonusAvailable != (edition == ruleset.DnD2014) {
			t.Fatal("wrong edition action cost")
		}
		if _, err := ApplyStarterInventory(next, use, ""); err == nil {
			t.Fatal("second potion spent unavailable action")
		}
		next, err = ApplyStarterTracking(next, action.Untracked)
		if err != nil {
			t.Fatal(err)
		}
		use.DrinkPotion.Faces = nil
		next, err = ApplyStarterInventoryWithRNG(next, use, "", func(sides int) (int, error) { return 1, nil })
		if err != nil || next.Starter.RollHistory[1].Free.Result.Source != roll.DigitalSource || len(next.Starter.Items) != len(d.Starter.Items)-1 {
			t.Fatal("digital potion or stack removal", err)
		}
	}
}

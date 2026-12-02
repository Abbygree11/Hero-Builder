package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterItemCharges(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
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
		ids := []string{fmt.Sprintf("acquired:%064x", 1), fmt.Sprintf("acquired:%064x", 2), fmt.Sprintf("acquired:%064x", 3)}
		for i, name := range []string{"wand-of-magic-missiles", "wand-of-secrets", "wand-of-web"} {
			apply(StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-magic-items", ItemID: name, Quantity: 1}}, ids[i])
		}
		if d.Starter.ItemCharges[ids[0]] != 7 || d.Starter.ItemCharges[ids[1]] != 3 {
			t.Fatal("initial capacity")
		}
		if _, err := ApplyStarterInventory(d, StarterInventoryChange{SpendCharges: &StarterChargeSpend{InstanceID: ids[2], Amount: 1}}, ""); err == nil {
			t.Fatal("unattuned wand used")
		}
		apply(StarterInventoryChange{Attune: &ids[2]}, "")
		d, err = ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 25)
		if err != nil {
			t.Fatal(err)
		}
		apply(StarterInventoryChange{SpendCharges: &StarterChargeSpend{InstanceID: ids[0], Amount: 3}}, "")
		if d.Starter.ItemCharges[ids[0]] != 4 || d.Starter.Turn.MainAvailable {
			t.Fatal("actual action and charges")
		}
		if _, err := ApplyStarterInventory(d, StarterInventoryChange{SpendCharges: &StarterChargeSpend{InstanceID: ids[1], Amount: 1}}, ""); err == nil {
			t.Fatal("second action accepted")
		}
		d, err = ApplyStarterTracking(d, action.Untracked)
		if err != nil {
			t.Fatal(err)
		}
		apply(StarterInventoryChange{SpendCharges: &StarterChargeSpend{InstanceID: ids[1], Amount: 1}}, "")
		apply(StarterInventoryChange{SpendCharges: &StarterChargeSpend{InstanceID: ids[2], Amount: 1}}, "")
		dawn := StarterInventoryChange{ItemDawn: &StarterItemDawn{Sequence: 1, RecoveryFaces: map[string]int{ids[0]: 1, ids[1]: 3, ids[2]: 6}}}
		apply(dawn, "")
		if d.Starter.ItemCharges[ids[0]] != 6 || d.Starter.ItemCharges[ids[1]] != 3 || d.Starter.ItemCharges[ids[2]] != 7 || len(d.Starter.RollHistory) != 3 {
			t.Fatal("daily recovery/cap")
		}
		if _, err := ApplyStarterInventory(d, dawn, ""); err == nil {
			t.Fatal("repeated dawn accepted")
		}
		if edition == ruleset.DnD2024 {
			if _, err := ApplyStarterInventory(d, StarterInventoryChange{SpendCharges: &StarterChargeSpend{InstanceID: ids[0], Amount: 4}}, ""); err == nil {
				t.Fatal("2024 spend cap ignored")
			}
		}
		apply(StarterInventoryChange{SpendCharges: &StarterChargeSpend{InstanceID: ids[0], Amount: 3}}, "")
		one := 1
		apply(StarterInventoryChange{SpendCharges: &StarterChargeSpend{InstanceID: ids[0], Amount: 3, LastFace: &one}}, "")
		if _, exists := d.Starter.ItemCharges[ids[0]]; exists {
			t.Fatal("destroyed wand retained")
		}
		apply(StarterInventoryChange{Remove: &StarterItemRemoval{InstanceID: ids[2], Quantity: 1}}, "")
		if len(d.Starter.ItemCharges) != 1 || len(d.Starter.AttunedItemIDs) != 0 {
			t.Fatal("removed wand retained state")
		}
		sheet, err := ProjectStarterSheet(d, 1)
		if err != nil || len(sheet.ItemCharges) != 1 || sheet.ItemDawnSequence != 1 {
			t.Fatal("charge projection", err)
		}
	}
}

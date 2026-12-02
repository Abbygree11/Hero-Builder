package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterPearlOfPower(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := scrollWizard(t, edition)
		const id = "acquired:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		const pool = "magic:slot:1"
		d, err := ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-magic-items", ItemID: "pearl-of-power", Quantity: 1}}, id)
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterInventory(d, StarterInventoryChange{Attune: stringPointerForPearl(id)}, "")
		if err != nil {
			t.Fatal(err)
		}
		use := StarterInventoryChange{RestoreSlot: &StarterSlotRestore{InstanceID: id, PoolID: pool}}
		if _, err := ApplyStarterInventory(d, use, ""); err == nil {
			t.Fatal("full slot restored")
		}
		before := d.Starter.Remaining[pool]
		d, err = ApplyStarterCast(d, "wizard:burning-hands", pool, action.Gate{Eligible: true})
		if err != nil || d.Starter.Remaining[pool] != before-1 {
			t.Fatal("spell slot expenditure", err)
		}
		d, err = ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 25)
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterInventory(d, use, "")
		if err != nil || d.Starter.Remaining[pool] != before || d.Starter.ItemCharges[id] != 0 || d.Starter.Turn.MainAvailable {
			t.Fatal("pearl recovery", err)
		}
		d, err = ApplyStarterTracking(d, action.Untracked)
		if err != nil {
			t.Fatal(err)
		}
		dawn := StarterInventoryChange{ItemDawn: &StarterItemDawn{Sequence: 1}}
		d, err = ApplyStarterInventory(d, dawn, "")
		if err != nil || d.Starter.ItemCharges[id] != 1 || len(d.Starter.RollHistory) != 0 {
			t.Fatal("fixed dawn recovery", err)
		}
		if _, err := ApplyStarterInventory(d, dawn, ""); err == nil {
			t.Fatal("duplicate dawn accepted")
		}
	}
}

func stringPointerForPearl(id string) *string { return &id }

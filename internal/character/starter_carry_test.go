package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestCarryingCapacity(t *testing.T) {
	for _, tc := range []struct {
		size     string
		powerful bool
		want     int64
	}{
		{"tiny", false, 75000},
		{"small", false, 150000},
		{"medium", false, 150000},
		{"medium", true, 300000},
		{"large", false, 300000},
		{"huge", false, 600000},
		{"gargantuan", false, 1200000},
	} {
		if got := carryingCapacityMilliLB(10, tc.size, tc.powerful); got != tc.want {
			t.Fatal(tc, got)
		}
	}
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		before, err := ProjectStarterSheet(d, 1)
		if err != nil {
			t.Fatal(err)
		}
		if int64(before.InventoryWeight.CapacityMilliLB) != int64(before.Abilities.STR)*15000 {
			t.Fatal("wrong capacity")
		}
		const id = "acquired:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		ration := "rations"
		if edition == ruleset.DnD2014 {
			ration = "rations-1-day"
		}
		d, err = ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-gear", ItemID: ration, Quantity: 1000}}, id)
		if err != nil {
			t.Fatal(err)
		}
		after, err := ProjectStarterSheet(d, 1)
		if err != nil || !after.InventoryWeight.KnownOverloaded || after.InventoryWeight.KnownMilliLB-before.InventoryWeight.KnownMilliLB != 2000000 {
			t.Fatal("known overload", err)
		}
	}
}

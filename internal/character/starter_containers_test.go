package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterContainerPlacement(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		acquire := func(id string, quantity int64) string {
			n++
			instance := fmt.Sprintf("acquired:%064x", n)
			d, err = ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-gear", ItemID: id, Quantity: quantity}}, instance)
			if err != nil {
				t.Fatal(edition, id, err)
			}
			return instance
		}
		backpack := acquire("backpack", 1)
		pouch := acquire("pouch", 1)
		rationID := "rations-1-day"
		if edition == ruleset.DnD2024 {
			rationID = "rations"
		}
		rations := acquire(rationID, 2)
		heavy := acquire(rationID, 20)
		move := func(id, parent string, valid bool) {
			next, e := ApplyStarterInventory(d, StarterInventoryChange{Move: &StarterContainerMove{InstanceID: id, ContainerID: parent}}, "")
			if (e == nil) != valid {
				t.Fatal(edition, id, parent, e)
			}
			if valid {
				d = next
			}
		}
		before, err := ProjectStarterSheet(d, 1)
		if err != nil {
			t.Fatal(err)
		}
		move(rations, pouch, true)
		move(pouch, backpack, true)
		move(backpack, pouch, false)
		move(heavy, backpack, false)
		move(rations, "missing", false)
		move(backpack, backpack, false)
		after, err := ProjectStarterSheet(d, 2)
		if err != nil || after.InventoryWeight != before.InventoryWeight {
			t.Fatal("placement changed carried load", err)
		}
		for _, c := range after.Containers {
			if c.ItemID == pouch && c.KnownMilliLB != 4000 {
				t.Fatal("wrong pouch contents", c)
			}
			if c.ItemID == backpack && c.KnownMilliLB <= 4000 {
				t.Fatal("missing nested container weight", c)
			}
		}
		b, err := EncodeDocument(d)
		if err != nil {
			t.Fatal(err)
		}
		d, err = DecodeDocument(b)
		if err != nil || d.Starter.ItemContainers[rations] != pouch {
			t.Fatal("placement not persisted", err)
		}
		d, err = ApplyStarterInventory(d, StarterInventoryChange{Remove: &StarterItemRemoval{InstanceID: pouch, Quantity: 1}}, "")
		if err != nil || d.Starter.ItemContainers[rations] != "" {
			t.Fatal("container removal did not release contents", err)
		}
		found := false
		for _, item := range d.Starter.Items {
			if item.ID == rations && item.Quantity == 2 {
				found = true
			}
		}
		if !found {
			t.Fatal("container removal destroyed contents")
		}
	}
}

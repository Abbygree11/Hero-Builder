package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestAllStarterPackRecipes(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
		table := starterPacks2014
		if edition == ruleset.DnD2024 {
			table = starterPacks2024
		}
		if len(table) != 7 {
			t.Fatal("missing packs")
		}
		for id, recipe := range table {
			if _, err := equipmentCatalogTemplate(p, "srd-gear", id); err != nil {
				t.Fatal(id, err)
			}
			items, err := acquiredStarterPack(p, "acquired:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", recipe)
			if err != nil {
				t.Fatal(edition, id, err)
			}
			seen := map[string]bool{}
			counts := map[string]int64{}
			for _, item := range items {
				if seen[item.ID] || item.Origin.ID == id {
					t.Fatal("duplicate ID or phantom pack")
				}
				seen[item.ID] = true
				counts[item.Origin.ID] += item.Quantity
			}
			for _, part := range recipe {
				if counts[part.ID] != part.Quantity {
					t.Fatal(id, part, counts)
				}
			}
		}
	}
}

func TestAcquireStarterPack(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		pack := "dungeoneers-pack"
		if edition == ruleset.DnD2024 {
			pack = "dungeoneer-pack"
		}
		const id = "acquired:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		change := StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-gear", ItemID: pack, Quantity: 1, TotalCP: 1200}}
		next, err := ApplyStarterInventory(d, change, id)
		if err != nil || next.Starter.CoinsCP != d.Starter.CoinsCP-1200 {
			t.Fatal("pack acquisition", err)
		}
		if _, err := ApplyStarterInventory(next, change, id); err == nil {
			t.Fatal("duplicate pack issued")
		}
		var rationID string
		for _, item := range next.Starter.Items {
			if item.Origin.ID == pack {
				t.Fatal("phantom pack")
			}
			if item.Origin.ID == "rations" || item.Origin.ID == "rations-1-day" {
				if item.Quantity != 10 {
					t.Fatal("ration quantity")
				}
				rationID = item.ID
			}
		}
		if rationID == "" {
			t.Fatal("missing rations")
		}
		next, err = ApplyStarterInventory(next, StarterInventoryChange{Remove: &StarterItemRemoval{InstanceID: rationID, Quantity: 1}}, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range next.Starter.Items {
			if item.ID == rationID && item.Quantity != 9 {
				t.Fatal("ration not consumed")
			}
		}
		b, err := EncodeDocument(next)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := DecodeDocument(b); err != nil {
			t.Fatal(err)
		}
	}
}

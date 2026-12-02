package character

import (
	"crypto/sha256"
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Independent equipment-pack recipes. A pack is a purchase bundle, not
// a second owned object with weight in addition to its contents.
var starterPacks2014 = map[string][]equipmentQuantity{
	"burglars-pack":     {{ID: "backpack", Quantity: 1}, {ID: "ball-bearings-bag-of-1000", Quantity: 1}, {ID: "string-10-feet", Quantity: 1}, {ID: "bell", Quantity: 1}, {ID: "candle", Quantity: 5}, {ID: "crowbar", Quantity: 1}, {ID: "hammer", Quantity: 1}, {ID: "piton", Quantity: 10}, {ID: "lantern-hooded", Quantity: 1}, {ID: "oil-flask", Quantity: 2}, {ID: "rations-1-day", Quantity: 5}, {ID: "tinderbox", Quantity: 1}, {ID: "waterskin", Quantity: 1}, {ID: "rope-hempen-50-feet", Quantity: 1}},
	"diplomats-pack":    {{ID: "chest", Quantity: 1}, {ID: "case-map-or-scroll", Quantity: 2}, {ID: "clothes-fine", Quantity: 1}, {ID: "ink-1-ounce-bottle", Quantity: 1}, {ID: "ink-pen", Quantity: 1}, {ID: "lamp", Quantity: 1}, {ID: "oil-flask", Quantity: 2}, {ID: "paper-one-sheet", Quantity: 5}, {ID: "perfume-vial", Quantity: 1}, {ID: "sealing-wax", Quantity: 1}, {ID: "soap", Quantity: 1}},
	"dungeoneers-pack":  {{ID: "backpack", Quantity: 1}, {ID: "crowbar", Quantity: 1}, {ID: "hammer", Quantity: 1}, {ID: "piton", Quantity: 10}, {ID: "torch", Quantity: 10}, {ID: "tinderbox", Quantity: 1}, {ID: "rations-1-day", Quantity: 10}, {ID: "waterskin", Quantity: 1}, {ID: "rope-hempen-50-feet", Quantity: 1}},
	"entertainers-pack": {{ID: "backpack", Quantity: 1}, {ID: "bedroll", Quantity: 1}, {ID: "clothes-costume", Quantity: 2}, {ID: "candle", Quantity: 5}, {ID: "rations-1-day", Quantity: 5}, {ID: "waterskin", Quantity: 1}, {ID: "disguise-kit", Quantity: 1}},
	"explorers-pack":    {{ID: "backpack", Quantity: 1}, {ID: "bedroll", Quantity: 1}, {ID: "mess-kit", Quantity: 1}, {ID: "tinderbox", Quantity: 1}, {ID: "torch", Quantity: 10}, {ID: "rations-1-day", Quantity: 10}, {ID: "waterskin", Quantity: 1}, {ID: "rope-hempen-50-feet", Quantity: 1}},
	"priests-pack":      {{ID: "backpack", Quantity: 1}, {ID: "blanket", Quantity: 1}, {ID: "candle", Quantity: 10}, {ID: "tinderbox", Quantity: 1}, {ID: "alms-box", Quantity: 1}, {ID: "block-of-incense", Quantity: 2}, {ID: "censer", Quantity: 1}, {ID: "vestments", Quantity: 1}, {ID: "rations-1-day", Quantity: 2}, {ID: "waterskin", Quantity: 1}},
	"scholars-pack":     {{ID: "backpack", Quantity: 1}, {ID: "book", Quantity: 1}, {ID: "ink-1-ounce-bottle", Quantity: 1}, {ID: "ink-pen", Quantity: 1}, {ID: "parchment-one-sheet", Quantity: 10}, {ID: "little-bag-of-sand", Quantity: 1}, {ID: "small-knife", Quantity: 1}},
}

var starterPacks2024 = map[string][]equipmentQuantity{
	"burglars-pack":     {{ID: "backpack", Quantity: 1}, {ID: "ball-bearings", Quantity: 1}, {ID: "bell", Quantity: 1}, {ID: "candle", Quantity: 10}, {ID: "crowbar", Quantity: 1}, {ID: "lantern-hooded", Quantity: 1}, {ID: "oil", Quantity: 7}, {ID: "rations", Quantity: 5}, {ID: "rope", Quantity: 1}, {ID: "tinderbox", Quantity: 1}, {ID: "waterskin", Quantity: 1}},
	"diplomat-pack":     {{ID: "chest", Quantity: 1}, {ID: "clothes-fine", Quantity: 1}, {ID: "ink", Quantity: 1}, {ID: "ink-pen", Quantity: 5}, {ID: "lamp", Quantity: 1}, {ID: "case-map-or-scroll", Quantity: 2}, {ID: "oil", Quantity: 4}, {ID: "paper", Quantity: 5}, {ID: "parchment", Quantity: 5}, {ID: "perfume", Quantity: 1}, {ID: "tinderbox", Quantity: 1}},
	"dungeoneer-pack":   {{ID: "backpack", Quantity: 1}, {ID: "caltrops", Quantity: 1}, {ID: "crowbar", Quantity: 1}, {ID: "oil", Quantity: 2}, {ID: "rations", Quantity: 10}, {ID: "rope", Quantity: 1}, {ID: "tinderbox", Quantity: 1}, {ID: "torch", Quantity: 10}, {ID: "waterskin", Quantity: 1}},
	"entertainers-pack": {{ID: "backpack", Quantity: 1}, {ID: "bedroll", Quantity: 1}, {ID: "bell", Quantity: 1}, {ID: "lantern-bullseye", Quantity: 1}, {ID: "costume", Quantity: 3}, {ID: "mirror", Quantity: 1}, {ID: "oil", Quantity: 8}, {ID: "rations", Quantity: 9}, {ID: "tinderbox", Quantity: 1}, {ID: "waterskin", Quantity: 1}},
	"explorers-pack":    {{ID: "backpack", Quantity: 1}, {ID: "bedroll", Quantity: 1}, {ID: "oil", Quantity: 2}, {ID: "rations", Quantity: 10}, {ID: "rope", Quantity: 1}, {ID: "tinderbox", Quantity: 1}, {ID: "torch", Quantity: 10}, {ID: "waterskin", Quantity: 1}},
	"priests-pack":      {{ID: "backpack", Quantity: 1}, {ID: "blanket", Quantity: 1}, {ID: "holy-water", Quantity: 1}, {ID: "lamp", Quantity: 1}, {ID: "rations", Quantity: 7}, {ID: "robe", Quantity: 1}, {ID: "tinderbox", Quantity: 1}},
	"scholars-pack":     {{ID: "backpack", Quantity: 1}, {ID: "book", Quantity: 1}, {ID: "ink", Quantity: 1}, {ID: "ink-pen", Quantity: 1}, {ID: "lamp", Quantity: 1}, {ID: "oil", Quantity: 10}, {ID: "parchment", Quantity: 10}, {ID: "tinderbox", Quantity: 1}},
}

func starterPackContents(p ruleset.Ref, id string) ([]equipmentQuantity, bool) {
	var table map[string][]equipmentQuantity
	switch p.Edition {
	case ruleset.DnD2014:
		table = starterPacks2014
		switch id {
		case "dungeoneer-pack":
			id = "dungeoneers-pack"
		case "explorer-pack":
			id = "explorers-pack"
		case "scholar-pack":
			id = "scholars-pack"
		}
	case ruleset.DnD2024:
		table = starterPacks2024
		switch id {
		case "explorer-pack":
			id = "explorers-pack"
		case "scholar-pack":
			id = "scholars-pack"
		}
	}
	parts, ok := table[id]
	return parts, ok
}

// Every component receives a canonical template and an independently
// addressable instance. Nonstackable multiples are separate objects.
func acquiredStarterPack(p ruleset.Ref, id string, parts []equipmentQuantity) ([]inventory.Instance, error) {
	var out []inventory.Instance
	for _, part := range parts {
		t, err := equipmentCatalogTemplate(p, "srd-gear", part.ID)
		if err != nil {
			return nil, err
		}
		count, quantity := int64(1), part.Quantity
		if t.Details.Kind != inventory.Consumable {
			count, quantity = part.Quantity, 1
		}
		for i := int64(0); i < count; i++ {
			instanceID := id
			if len(out) > 0 {
				instanceID = fmt.Sprintf("acquired:%x", sha256.Sum256([]byte(fmt.Sprintf("%s:pack:%d", id, len(out)))))
			}
			item, err := inventory.FromTemplate(instanceID, t, quantity)
			if err != nil {
				return nil, err
			}
			if err := validateAcquiredStarterItem(p, item); err != nil {
				return nil, err
			}
			out = append(out, item)
		}
	}
	return out, nil
}

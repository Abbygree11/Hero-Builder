package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// LegacyClassEquipment contains explicit choices for the 2014 equipment
// packages. Weapon types are limited to the currently pinned starter catalog.
type LegacyClassEquipment struct {
	Armor   string   `json:"armor,omitempty"`
	Martial []string `json:"martial,omitempty"`
	Shield  bool     `json:"shield,omitempty"`
	Ranged  string   `json:"ranged,omitempty"`
	Pack    string   `json:"pack"`
	Weapon  string   `json:"weapon,omitempty"`
	Focus   string   `json:"focus,omitempty"`
}

type equipmentQuantity struct {
	ID       string
	Quantity int64
}

type legacyEquipmentPlan struct {
	Weapons     []equipmentQuantity
	Ammunition  []equipmentQuantity
	Gear        []startingItem
	FocusItemID string
}

func legacyStartingGold(first string, faces []int) (int64, error) {
	want := 4
	if first == "fighter" {
		want = 5
	} else if first != "wizard" {
		return 0, fmt.Errorf("unsupported initial class")
	}
	if len(faces) != want {
		return 0, fmt.Errorf("starting wealth requires %d d4 faces", want)
	}
	var total int64
	for _, v := range faces {
		if v < 1 || v > 4 {
			return 0, fmt.Errorf("invalid starting wealth die")
		}
		total += int64(v)
	}
	return 10 * total, nil
}

func legacyClassPlan(profile ruleset.Ref, first string, c LegacyClassEquipment) (legacyEquipmentPlan, error) {
	if profile.Edition != ruleset.DnD2014 {
		return legacyEquipmentPlan{}, fmt.Errorf("2014 equipment profile required")
	}
	var out legacyEquipmentPlan
	addWeapon := func(id string, quantity int64) {
		for i := range out.Weapons {
			if out.Weapons[i].ID == id {
				out.Weapons[i].Quantity += quantity
				return
			}
		}
		out.Weapons = append(out.Weapons, equipmentQuantity{ID: id, Quantity: quantity})
	}
	addGear := func(id, name string, kind inventory.Kind) {
		out.Gear = append(out.Gear, startingItem{id, name, kind, 1})
	}
	switch first {
	case "fighter":
		if c.Weapon != "" || c.Focus != "" {
			return legacyEquipmentPlan{}, fmt.Errorf("wizard equipment choice on fighter")
		}
		switch c.Armor {
		case "chain-mail":
			addGear("chain-mail", "Chain Mail", inventory.Armor)
		case "leather-armor":
			addGear("leather-armor", "Leather Armor", inventory.Armor)
			addWeapon("longbow", 1)
			out.Ammunition = append(out.Ammunition, equipmentQuantity{ID: "arrow", Quantity: 20})
		default:
			return legacyEquipmentPlan{}, fmt.Errorf("invalid fighter armor choice")
		}
		want := 2
		if c.Shield {
			want = 1
			addGear("shield", "Shield", inventory.Shield)
		}
		if len(c.Martial) != want {
			return legacyEquipmentPlan{}, fmt.Errorf("invalid martial weapon quantity")
		}
		for _, id := range c.Martial {
			w, err := weapon.Lookup(profile, weapon.StarterCatalogID, weapon.StarterVersion, id)
			if err != nil || w.Category != weapon.Martial {
				return legacyEquipmentPlan{}, fmt.Errorf("unavailable martial weapon: %q", id)
			}
			addWeapon(id, 1)
		}
		switch c.Ranged {
		case "light-crossbow":
			addWeapon("light-crossbow", 1)
			out.Ammunition = append(out.Ammunition, equipmentQuantity{ID: "bolt", Quantity: 20})
		case "handaxes":
			addWeapon("handaxe", 2)
		default:
			return legacyEquipmentPlan{}, fmt.Errorf("invalid fighter secondary equipment")
		}
		if c.Pack != "dungeoneer-pack" && c.Pack != "explorer-pack" {
			return legacyEquipmentPlan{}, fmt.Errorf("invalid fighter pack")
		}
	case "wizard":
		if c.Armor != "" || len(c.Martial) != 0 || c.Shield || c.Ranged != "" {
			return legacyEquipmentPlan{}, fmt.Errorf("fighter equipment choice on wizard")
		}
		if c.Weapon != "quarterstaff" && c.Weapon != "dagger" {
			return legacyEquipmentPlan{}, fmt.Errorf("invalid wizard weapon")
		}
		addWeapon(c.Weapon, 1)
		if c.Focus == "component-pouch" {
			addGear("component-pouch", "Component Pouch", inventory.Container)
		} else if slices.Contains([]string{"crystal", "orb", "rod", "staff", "wand"}, c.Focus) {
			id := "arcane-focus-" + c.Focus
			addGear(id, "Arcane Focus ("+c.Focus+")", inventory.Other)
			out.FocusItemID = "starter:class:" + id + ":1"
		} else {
			return legacyEquipmentPlan{}, fmt.Errorf("invalid wizard spellcasting equipment")
		}
		if c.Pack != "scholar-pack" && c.Pack != "explorer-pack" {
			return legacyEquipmentPlan{}, fmt.Errorf("invalid wizard pack")
		}
		addGear("spellbook", "Spellbook", inventory.Other)
	default:
		return legacyEquipmentPlan{}, fmt.Errorf("unsupported initial class")
	}
	switch c.Pack {
	case "dungeoneer-pack":
		addGear(c.Pack, "Dungeoneer's Pack", inventory.Container)
	case "explorer-pack":
		addGear(c.Pack, "Explorer's Pack", inventory.Container)
	case "scholar-pack":
		addGear(c.Pack, "Scholar's Pack", inventory.Container)
	}
	return out, nil
}

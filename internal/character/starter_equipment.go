package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterEquipmentChoices struct {
	ClassPackage  string                `json:"classPackage,omitempty"`
	AcolytePrayer string                `json:"acolytePrayer,omitempty"`
	Legacy        *LegacyClassEquipment `json:"legacy,omitempty"`
	GoldRolls     []int                 `json:"goldRolls,omitempty"`
}

type PendingEquipment struct {
	Source   string
	ItemID   string
	Quantity int64
}

// StarterEquipmentPreview describes creation entitlements only. It is not
// the current inventory, equipment selection or a wallet balance. A future
// creation transaction must grant it once, never during restore/level-up.
type StarterEquipmentPreview struct {
	Items       []inventory.Instance
	GoldGP      int64
	Missing     []string
	Pending     []PendingEquipment
	FocusItemID string
}

type startingItem struct {
	id, name string
	kind     inventory.Kind
	quantity int64
}

// starterGear materializes bounded equipment snapshots with known data.
// Unknown value/weight and unsupported special properties remain absent.
func starterGear(profile ruleset.Ref, item startingItem) inventory.Template {
	if item.kind == inventory.Armor || item.kind == inventory.Shield {
		if t, err := equipmentCatalogTemplate(profile, "srd-starter-gear", item.id); err == nil {
			return t
		}
	}
	d := inventory.Details{Name: item.name, Kind: item.kind}
	switch item.id {
	case "chain-mail":
		d.Armor = &inventory.ArmorSpec{Category: inventory.HeavyArmor, Formula: armor.Formula{Base: 16}}
	case "leather-armor":
		d.Armor = &inventory.ArmorSpec{Category: inventory.LightArmor, Formula: armor.Formula{Base: 11, Terms: []armor.Term{{Stat: armor.DEX}}}}
	case "shield":
		bonus := 2
		d.ShieldAC = &bonus
	case "studded-leather":
		d.Armor = &inventory.ArmorSpec{Category: inventory.LightArmor, Formula: armor.Formula{Base: 12, Terms: []armor.Term{{Stat: armor.DEX}}}}
	}
	return inventory.Template{Ref: starterItemReference(profile, "srd-starter-gear", item.id), Details: d}
}

func PreviewStarterEquipment(d OriginDraft, firstClass string, c *StarterEquipmentChoices) (StarterEquipmentPreview, error) {
	catalog, err := d.catalog()
	if err != nil {
		return StarterEquipmentPreview{}, err
	}
	o, err := origin.Resolve(catalog, d.Selection, 1)
	if err != nil {
		return StarterEquipmentPreview{}, err
	}
	profile := o.Profile
	_, _, modernGold, err := classStartingGold(firstClass)
	if err != nil {
		return StarterEquipmentPreview{}, err
	}
	var choices StarterEquipmentChoices
	if c != nil {
		choices = *c
	}
	var out StarterEquipmentPreview
	add := func(source string, t inventory.Template, n int64, individual bool) error {
		count, quantity := int64(1), n
		if individual {
			count, quantity = n, 1
		}
		for i := int64(0); i < count; i++ {
			item, err := inventory.FromTemplate(fmt.Sprintf("starter:%s:%s:%d", source, t.Ref.ID, i+1), t, quantity)
			if err != nil {
				return err
			}
			out.Items = append(out.Items, item)
		}
		return nil
	}
	gear := func(source string, items ...startingItem) error {
		for _, item := range items {
			if parts, ok := starterPackContents(profile, item.id); ok {
				if item.quantity != 1 {
					return fmt.Errorf("starter pack must be singular")
				}
				for _, part := range parts {
					t, err := equipmentCatalogTemplate(profile, "srd-gear", part.ID)
					if err != nil {
						return err
					}
					if err := add(source+":pack-"+item.id, t, part.Quantity, t.Details.Kind != inventory.Consumable); err != nil {
						return err
					}
				}
				continue
			}
			if err := add(source, starterGear(profile, item), item.quantity, false); err != nil {
				return err
			}
		}
		return nil
	}
	weapons := func(source string, id string, quantity int64) error {
		t, err := StarterWeaponTemplate(profile, id)
		if err != nil {
			return err
		}
		return add(source, t, quantity, true)
	}
	if profile.Edition == ruleset.DnD2014 {
		if choices.ClassPackage == "gold" {
			if choices.Legacy != nil || choices.AcolytePrayer != "" {
				return StarterEquipmentPreview{}, fmt.Errorf("starting wealth replaces class and background equipment")
			}
			gold, err := legacyStartingGold(firstClass, choices.GoldRolls)
			if err != nil {
				return StarterEquipmentPreview{}, err
			}
			out.GoldGP = gold
			return out, nil
		}
		if len(choices.GoldRolls) != 0 || (choices.ClassPackage != "" && choices.ClassPackage != "standard") || choices.ClassPackage == "" && choices.Legacy != nil {
			return StarterEquipmentPreview{}, fmt.Errorf("invalid 2014 equipment mode")
		}
		if choices.Legacy == nil {
			out.Missing = append(out.Missing, "class-equipment-2014")
		}
		if d.Selection.BackgroundID != "acolyte" {
			return StarterEquipmentPreview{}, fmt.Errorf("unsupported 2014 background equipment")
		}
		out.GoldGP = 15
		if err := gear("background",
			startingItem{"holy-symbol", "Holy Symbol", inventory.Other, 1},
			startingItem{"incense", "Incense Stick", inventory.Consumable, 5},
			startingItem{"vestments", "Vestments", inventory.Other, 1},
			startingItem{"common-clothes", "Common Clothes", inventory.Other, 1},
			startingItem{"pouch", "Pouch", inventory.Container, 1},
		); err != nil {
			return StarterEquipmentPreview{}, err
		}
		switch choices.AcolytePrayer {
		case "":
			out.Missing = append(out.Missing, "acolyte-prayer")
		case "book":
			err = gear("background", startingItem{"prayer-book", "Prayer Book", inventory.Other, 1})
		case "wheel":
			err = gear("background", startingItem{"prayer-wheel", "Prayer Wheel", inventory.Other, 1})
		default:
			return StarterEquipmentPreview{}, fmt.Errorf("invalid acolyte prayer choice")
		}
		if err != nil {
			return StarterEquipmentPreview{}, err
		}
		if choices.Legacy != nil {
			plan, err := legacyClassPlan(profile, firstClass, *choices.Legacy)
			if err != nil {
				return StarterEquipmentPreview{}, err
			}
			for _, w := range plan.Weapons {
				if err := weapons("class", w.ID, w.Quantity); err != nil {
					return StarterEquipmentPreview{}, err
				}
			}
			for _, ammo := range plan.Ammunition {
				t, err := StarterAmmunitionTemplate(profile, ammo.ID)
				if err != nil {
					return StarterEquipmentPreview{}, err
				}
				if err := add("class", t, ammo.Quantity, false); err != nil {
					return StarterEquipmentPreview{}, err
				}
			}
			if err := gear("class", plan.Gear...); err != nil {
				return StarterEquipmentPreview{}, err
			}
			out.FocusItemID = plan.FocusItemID
		}
		return out, nil
	}
	if profile.Edition != ruleset.DnD2024 || choices.AcolytePrayer != "" || choices.Legacy != nil || len(choices.GoldRolls) != 0 {
		return StarterEquipmentPreview{}, fmt.Errorf("invalid equipment profile or choice")
	}
	pick := d.Selection.Choices[d.Selection.BackgroundID]["equipment"]
	if len(pick) != 1 {
		return StarterEquipmentPreview{}, fmt.Errorf("missing background equipment choice")
	}
	switch pick[0] {
	case "gold":
		out.GoldGP = 50
	case "package":
		out.GoldGP = 8
		book, parchment := "Book (prayers)", int64(10)
		switch d.Selection.BackgroundID {
		case "acolyte":
			if err := gear("background", startingItem{"holy-symbol", "Holy Symbol", inventory.Other, 1}); err != nil {
				return StarterEquipmentPreview{}, err
			}
		case "sage":
			book, parchment = "Book (history)", 8
			if err := weapons("background", "quarterstaff", 1); err != nil {
				return StarterEquipmentPreview{}, err
			}
		default:
			return StarterEquipmentPreview{}, fmt.Errorf("unsupported background package")
		}
		if err := gear("background",
			startingItem{"calligrapher-supplies", "Calligrapher's Supplies", inventory.Tool, 1},
			startingItem{"book-" + d.Selection.BackgroundID, book, inventory.Other, 1},
			startingItem{"parchment", "Parchment Sheet", inventory.Consumable, parchment},
			startingItem{"robe", "Robe", inventory.Other, 1},
		); err != nil {
			return StarterEquipmentPreview{}, err
		}
	default:
		return StarterEquipmentPreview{}, fmt.Errorf("invalid background equipment choice")
	}
	if choices.ClassPackage == "" {
		out.Missing = append(out.Missing, "class-equipment-2024")
		return out, nil
	}
	if firstClass == "fighter" {
		switch choices.ClassPackage {
		case "a":
			out.GoldGP += 4
			if err := weapons("class", "greatsword", 1); err != nil {
				return StarterEquipmentPreview{}, err
			}
			if err := weapons("class", "flail", 1); err != nil {
				return StarterEquipmentPreview{}, err
			}
			if err := weapons("class", "javelin", 8); err != nil {
				return StarterEquipmentPreview{}, err
			}
			err = gear("class", startingItem{"chain-mail", "Chain Mail", inventory.Armor, 1}, startingItem{"dungeoneer-pack", "Dungeoneer's Pack", inventory.Container, 1})
		case "b":
			out.GoldGP += 11
			for _, id := range []string{"scimitar", "shortsword", "longbow"} {
				if err := weapons("class", id, 1); err != nil {
					return StarterEquipmentPreview{}, err
				}
			}
			t, err := StarterAmmunitionTemplate(profile, "arrow")
			if err != nil {
				return StarterEquipmentPreview{}, err
			}
			if err := add("class", t, 20, false); err != nil {
				return StarterEquipmentPreview{}, err
			}
			err = gear("class", startingItem{"studded-leather", "Studded Leather Armor", inventory.Armor, 1}, startingItem{"quiver", "Quiver", inventory.Container, 1}, startingItem{"dungeoneer-pack", "Dungeoneer's Pack", inventory.Container, 1})
			if err != nil {
				return StarterEquipmentPreview{}, err
			}
		case "c":
			out.GoldGP += 155
		default:
			return StarterEquipmentPreview{}, fmt.Errorf("invalid fighter package")
		}
	} else if firstClass == "wizard" {
		switch choices.ClassPackage {
		case "a":
			out.GoldGP += 5
			if err := weapons("class", "dagger", 2); err != nil {
				return StarterEquipmentPreview{}, err
			}
			if err := weapons("class", "quarterstaff", 1); err != nil {
				return StarterEquipmentPreview{}, err
			}
			out.FocusItemID = "starter:class:quarterstaff:1"
			err = gear("class", startingItem{"robe", "Robe", inventory.Other, 1}, startingItem{"spellbook", "Spellbook", inventory.Other, 1}, startingItem{"scholar-pack", "Scholar's Pack", inventory.Container, 1})
		case "b":
			out.GoldGP += 55
		default:
			return StarterEquipmentPreview{}, fmt.Errorf("invalid wizard package")
		}
	} else {
		if choices.ClassPackage != "b" {
			return StarterEquipmentPreview{}, fmt.Errorf("unsupported class package; choose starting gold")
		}
		out.GoldGP += modernGold
	}
	if err != nil {
		return StarterEquipmentPreview{}, err
	}
	return out, nil
}

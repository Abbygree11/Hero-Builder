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
	GearChoice    string                `json:"gearChoice,omitempty"`

	LegacyPicks map[string]string `json:"legacyPicks,omitempty"`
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
	return previewStarterEquipment(d, firstClass, "", c)
}

func previewStarterEquipment(d OriginDraft, firstClass, firstSubclass string, c *StarterEquipmentChoices) (StarterEquipmentPreview, error) {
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
		if choices.GearChoice != "" {
			return StarterEquipmentPreview{}, fmt.Errorf("modern equipment choice in 2014")
		}
		if choices.ClassPackage == "gold" {
			if choices.Legacy != nil || choices.AcolytePrayer != "" || len(choices.LegacyPicks) != 0 {
				return StarterEquipmentPreview{}, fmt.Errorf("starting wealth replaces class and background equipment")
			}
			gold, err := legacyStartingGold(firstClass, choices.GoldRolls)
			if err != nil {
				return StarterEquipmentPreview{}, err
			}
			out.GoldGP = gold
			return out, nil
		}
		if len(choices.GoldRolls) != 0 || (choices.ClassPackage != "" && choices.ClassPackage != "standard") || choices.ClassPackage == "" && (choices.Legacy != nil || len(choices.LegacyPicks) != 0) || choices.Legacy != nil && len(choices.LegacyPicks) != 0 {
			return StarterEquipmentPreview{}, fmt.Errorf("invalid 2014 equipment mode")
		}
		if choices.Legacy == nil && choices.ClassPackage != "standard" {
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
		} else if choices.ClassPackage == "standard" {
			plan, err := legacyCreatorPackage(profile, firstClass)
			if err != nil {
				return StarterEquipmentPreview{}, err
			}
			parts, missing, focus, err := resolveLegacyPackage(plan, choices.LegacyPicks, d.Selection.SpeciesID, firstSubclass)
			if err != nil {
				return StarterEquipmentPreview{}, err
			}
			out.Missing = append(out.Missing, missing...)
			for _, part := range parts {
				if _, ok := starterPackContents(profile, part.ID); ok && part.CatalogID == "srd-gear" {
					if err := gear("class", startingItem{part.ID, part.Name, inventory.Container, 1}); err != nil {
						return StarterEquipmentPreview{}, err
					}
					continue
				}
				t, err := starterAcquisitionTemplate(profile, part.CatalogID, part.ID)
				if err != nil {
					return StarterEquipmentPreview{}, err
				}
				if err := add("class", t, part.Quantity, t.Details.Kind != inventory.Consumable); err != nil {
					return StarterEquipmentPreview{}, err
				}
			}
			if focus != "" {
				out.FocusItemID = "starter:class:" + focus + ":1"
			}
		}
		return out, nil
	}
	if profile.Edition != ruleset.DnD2024 || choices.AcolytePrayer != "" || choices.Legacy != nil || len(choices.LegacyPicks) != 0 || len(choices.GoldRolls) != 0 {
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
		if choices.GearChoice != "" {
			return StarterEquipmentPreview{}, fmt.Errorf("equipment choice without a package")
		}
		out.Missing = append(out.Missing, "class-equipment-2024")
		return out, nil
	}
	goldPackage := "b"
	if firstClass == "fighter" {
		goldPackage = "c"
	}
	if choices.ClassPackage == goldPackage {
		if choices.GearChoice != "" {
			return StarterEquipmentPreview{}, fmt.Errorf("equipment choice with gold alternative")
		}
		out.GoldGP += modernGold
		return out, nil
	}
	plan, ok := modernStarterPackage(firstClass, choices.ClassPackage)
	if !ok {
		return StarterEquipmentPreview{}, fmt.Errorf("invalid class equipment package")
	}
	options, err := modernEquipmentChoices(profile, plan.choice)
	if err != nil {
		return StarterEquipmentPreview{}, err
	}
	if len(options) == 0 && choices.GearChoice != "" {
		return StarterEquipmentPreview{}, fmt.Errorf("unexpected equipment choice")
	}
	if len(options) != 0 && choices.GearChoice == "" {
		out.Missing = append(out.Missing, "class-equipment-choice")
	} else if len(options) != 0 {
		found := false
		for _, option := range options {
			if option.ID == choices.GearChoice {
				found = true
				break
			}
		}
		if !found {
			return StarterEquipmentPreview{}, fmt.Errorf("invalid equipment choice")
		}
	}
	out.GoldGP += plan.gold
	for _, part := range plan.weapons {
		if err := weapons("class", part.ID, part.Quantity); err != nil {
			return StarterEquipmentPreview{}, err
		}
	}
	for _, part := range plan.ammo {
		t, err := StarterAmmunitionTemplate(profile, part.ID)
		if err != nil {
			return StarterEquipmentPreview{}, err
		}
		if err := add("class", t, part.Quantity, false); err != nil {
			return StarterEquipmentPreview{}, err
		}
	}
	for _, id := range plan.gear {
		if _, ok := starterPackContents(profile, id); ok {
			if err := gear("class", startingItem{id, id, inventory.Container, 1}); err != nil {
				return StarterEquipmentPreview{}, err
			}
			continue
		}
		catalog := "srd-gear"
		if _, err := equipmentCatalogLookup(profile, "srd-starter-gear", id); err == nil {
			catalog = "srd-starter-gear"
		}
		t, err := equipmentCatalogTemplate(profile, catalog, id)
		if err != nil {
			return StarterEquipmentPreview{}, err
		}
		if err := add("class", t, 1, false); err != nil {
			return StarterEquipmentPreview{}, err
		}
	}
	if choices.GearChoice != "" {
		t, err := equipmentCatalogTemplate(profile, "srd-gear", choices.GearChoice)
		if err != nil {
			return StarterEquipmentPreview{}, err
		}
		if err := add("class", t, 1, false); err != nil {
			return StarterEquipmentPreview{}, err
		}
		if plan.choice == "holy-symbol" {
			out.FocusItemID = "starter:class:" + choices.GearChoice + ":1"
		}
	}
	if plan.focus != "" {
		out.FocusItemID = "starter:class:" + plan.focus + ":1"
	}
	return out, nil
}

package character

import (
	"fmt"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type modernEquipmentPlan struct {
	gold    int64
	weapons []equipmentQuantity
	ammo    []equipmentQuantity
	gear    []string
	choice  string
	focus   string
}

// Fixed SRD 5.2 class packages; all variable items are explicit choices.
func modernStarterPackage(classID, packageID string) (modernEquipmentPlan, bool) {
	switch classID + ":" + packageID {
	case "barbarian:a":
		return modernEquipmentPlan{gold: 15, weapons: []equipmentQuantity{{ID: "greataxe", Quantity: 1}, {ID: "handaxe", Quantity: 4}}, ammo: nil, gear: []string{"explorers-pack"}, choice: "", focus: ""}, true
	case "bard:a":
		return modernEquipmentPlan{gold: 19, weapons: []equipmentQuantity{{ID: "dagger", Quantity: 2}}, ammo: nil, gear: []string{"leather-armor", "entertainers-pack"}, choice: "instrument", focus: ""}, true
	case "cleric:a":
		return modernEquipmentPlan{gold: 7, weapons: []equipmentQuantity{{ID: "mace", Quantity: 1}}, ammo: nil, gear: []string{"chain-shirt", "shield", "priests-pack"}, choice: "holy-symbol", focus: ""}, true
	case "druid:a":
		return modernEquipmentPlan{gold: 9, weapons: []equipmentQuantity{{ID: "sickle", Quantity: 1}, {ID: "quarterstaff", Quantity: 1}}, ammo: nil, gear: []string{"leather-armor", "shield", "explorers-pack", "herbalism-kit"}, choice: "", focus: "quarterstaff"}, true
	case "fighter:a":
		return modernEquipmentPlan{gold: 4, weapons: []equipmentQuantity{{ID: "greatsword", Quantity: 1}, {ID: "flail", Quantity: 1}, {ID: "javelin", Quantity: 8}}, ammo: nil, gear: []string{"chain-mail", "dungeoneer-pack"}, choice: "", focus: ""}, true
	case "fighter:b":
		return modernEquipmentPlan{gold: 11, weapons: []equipmentQuantity{{ID: "scimitar", Quantity: 1}, {ID: "shortsword", Quantity: 1}, {ID: "longbow", Quantity: 1}}, ammo: []equipmentQuantity{{ID: "arrow", Quantity: 20}}, gear: []string{"studded-leather", "quiver", "dungeoneer-pack"}, choice: "", focus: ""}, true
	case "monk:a":
		return modernEquipmentPlan{gold: 11, weapons: []equipmentQuantity{{ID: "spear", Quantity: 1}, {ID: "dagger", Quantity: 5}}, ammo: nil, gear: []string{"explorers-pack"}, choice: "monk-tool", focus: ""}, true
	case "paladin:a":
		return modernEquipmentPlan{gold: 9, weapons: []equipmentQuantity{{ID: "longsword", Quantity: 1}, {ID: "javelin", Quantity: 6}}, ammo: nil, gear: []string{"chain-mail", "shield", "priests-pack"}, choice: "holy-symbol", focus: ""}, true
	case "ranger:a":
		return modernEquipmentPlan{gold: 7, weapons: []equipmentQuantity{{ID: "scimitar", Quantity: 1}, {ID: "shortsword", Quantity: 1}, {ID: "longbow", Quantity: 1}}, ammo: []equipmentQuantity{{ID: "arrow", Quantity: 20}}, gear: []string{"studded-leather", "quiver", "sprig-of-mistletoe", "explorers-pack"}, choice: "", focus: "sprig-of-mistletoe"}, true
	case "rogue:a":
		return modernEquipmentPlan{gold: 8, weapons: []equipmentQuantity{{ID: "dagger", Quantity: 2}, {ID: "shortsword", Quantity: 1}, {ID: "shortbow", Quantity: 1}}, ammo: []equipmentQuantity{{ID: "arrow", Quantity: 20}}, gear: []string{"leather-armor", "quiver", "thieves-tools", "burglars-pack"}, choice: "", focus: ""}, true
	case "sorcerer:a":
		return modernEquipmentPlan{gold: 28, weapons: []equipmentQuantity{{ID: "spear", Quantity: 1}, {ID: "dagger", Quantity: 2}}, ammo: nil, gear: []string{"crystal", "dungeoneer-pack"}, choice: "", focus: "crystal"}, true
	case "warlock:a":
		return modernEquipmentPlan{gold: 15, weapons: []equipmentQuantity{{ID: "sickle", Quantity: 1}, {ID: "dagger", Quantity: 2}}, ammo: nil, gear: []string{"leather-armor", "orb", "book", "scholars-pack"}, choice: "", focus: "orb"}, true
	case "wizard:a":
		return modernEquipmentPlan{gold: 5, weapons: []equipmentQuantity{{ID: "dagger", Quantity: 2}, {ID: "quarterstaff", Quantity: 1}}, ammo: nil, gear: []string{"robe", "spellbook", "scholars-pack"}, choice: "", focus: "quarterstaff"}, true
	}
	return modernEquipmentPlan{}, false
}

type CreatorEquipmentItem struct {
	CatalogID string `json:"catalogId"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	Quantity  int64  `json:"quantity"`
}

type CreatorEquipmentPackage struct {
	ID         string                 `json:"id"`
	GoldGP     int64                  `json:"goldGp"`
	Items      []CreatorEquipmentItem `json:"items"`
	ChoiceKind string                 `json:"choiceKind,omitempty"`
	Options    []CreatorEquipmentItem `json:"options,omitempty"`
}

func modernEquipmentChoices(p ruleset.Ref, kind string) ([]CreatorEquipmentItem, error) {
	if kind == "" {
		return nil, nil
	}
	idx, err := equipmentIndex(p)
	if err != nil {
		return nil, err
	}
	var out []CreatorEquipmentItem
	for _, row := range idx.rows {
		if row.Catalog != "srd-gear" || row.Family {
			continue
		}
		match := false
		switch kind {
		case "instrument":
			match = row.Kind == inventory.Tool && strings.HasPrefix(row.Category, "musical-instruments/")
		case "monk-tool":
			match = row.Kind == inventory.Tool && (strings.HasPrefix(row.Category, "musical-instruments/") || strings.HasPrefix(row.Category, "artisans-tools/"))
		case "holy-symbol":
			match = row.ID == "amulet" || row.ID == "emblem" || row.ID == "reliquary"
		default:
			return nil, fmt.Errorf("unknown class equipment choice")
		}
		if match {
			out = append(out, CreatorEquipmentItem{CatalogID: row.Catalog, ID: row.ID, Name: row.Name, Quantity: 1})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no class equipment choices")
	}
	return out, nil
}

func modernCreatorPackages(p ruleset.Ref, classID string) ([]CreatorEquipmentPackage, error) {
	var out []CreatorEquipmentPackage
	for _, id := range []string{"a", "b"} {
		plan, ok := modernStarterPackage(classID, id)
		if !ok {
			continue
		}
		row := CreatorEquipmentPackage{ID: id, GoldGP: plan.gold, ChoiceKind: plan.choice}
		add := func(catalog, id string, quantity int64) error {
			t, err := starterAcquisitionTemplate(p, catalog, id)
			if err != nil {
				return err
			}
			row.Items = append(row.Items, CreatorEquipmentItem{CatalogID: catalog, ID: id, Name: t.Details.Name, Quantity: quantity})
			return nil
		}
		for _, part := range plan.weapons {
			if err := add("srd-weapons", part.ID, part.Quantity); err != nil {
				return nil, err
			}
		}
		for _, part := range plan.ammo {
			if err := add("srd-ammunition", part.ID, part.Quantity); err != nil {
				return nil, err
			}
		}
		for _, id := range plan.gear {
			catalog := "srd-gear"
			if _, err := equipmentCatalogLookup(p, "srd-starter-gear", id); err == nil {
				catalog = "srd-starter-gear"
			}
			if err := add(catalog, id, 1); err != nil {
				return nil, err
			}
		}
		var err error
		row.Options, err = modernEquipmentChoices(p, plan.choice)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, nil
}

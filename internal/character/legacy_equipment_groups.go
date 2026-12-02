package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type CreatorLegacyOption struct {
	ID          string                 `json:"id"`
	Items       []CreatorEquipmentItem `json:"items"`
	Requirement string                 `json:"requirement,omitempty"`
	Focus       string                 `json:"focus,omitempty"`
}

type CreatorLegacyGroup struct {
	ID      string                `json:"id"`
	Options []CreatorLegacyOption `json:"options"`
}

type CreatorLegacyPackage struct {
	Fixed  []CreatorEquipmentItem `json:"fixed"`
	Groups []CreatorLegacyGroup   `json:"groups"`
}

// The SRD 5.1 starting-equipment choices are independently selectable groups.
// Only catalog-backed entries are offered; the three special weapons retain
// their manual-effect metadata instead of inventing an attack formula.
func legacyCreatorPackage(p ruleset.Ref, classID string) (CreatorLegacyPackage, error) {
	if p.Edition != ruleset.DnD2014 {
		return CreatorLegacyPackage{}, fmt.Errorf("2014 equipment profile required")
	}
	catalog, err := weapon.StarterCatalog(p, weapon.StarterCatalogID, weapon.StarterVersion)
	if err != nil {
		return CreatorLegacyPackage{}, err
	}
	var out CreatorLegacyPackage
	var buildErr error
	item := func(catalog, id string, quantity int64) CreatorEquipmentItem {
		t, err := starterAcquisitionTemplate(p, catalog, id)
		if err != nil {
			buildErr = err
		}
		return CreatorEquipmentItem{CatalogID: catalog, ID: id, Name: t.Details.Name, Quantity: quantity}
	}
	w := func(id string, quantity int64) CreatorEquipmentItem { return item("srd-weapons", id, quantity) }
	g := func(id string) CreatorEquipmentItem { return item("srd-gear", id, 1) }
	armor := func(id string) CreatorEquipmentItem { return item("srd-starter-gear", id, 1) }
	ammo := func(id string) CreatorEquipmentItem { return item("srd-ammunition", id, 20) }
	option := func(id string, items ...CreatorEquipmentItem) CreatorLegacyOption {
		return CreatorLegacyOption{ID: id, Items: items}
	}
	group := func(id string, opts ...CreatorLegacyOption) {
		out.Groups = append(out.Groups, CreatorLegacyGroup{ID: id, Options: opts})
	}
	weaponOptions := func(category weapon.Category, melee bool) []CreatorLegacyOption {
		var options []CreatorLegacyOption
		for _, def := range catalog.Weapons {
			if def.Category == category && (!melee || def.Kind == weapon.Melee) {
				options = append(options, option(def.ID, w(def.ID, 1)))
			}
		}
		if category == weapon.Martial {
			options = append(options, option("lance", g("lance")))
			if !melee {
				options = append(options, option("blowgun", g("blowgun")), option("net", g("net")))
			}
		}
		return options
	}
	simple := func() []CreatorLegacyOption { return weaponOptions(weapon.Simple, false) }
	simpleMelee := func() []CreatorLegacyOption { return weaponOptions(weapon.Simple, true) }
	martial := func() []CreatorLegacyOption { return weaponOptions(weapon.Martial, false) }
	weaponAndAmmo := func(id, ammunition string) CreatorLegacyOption {
		return option(id+"-with-ammo", w(id, 1), ammo(ammunition))
	}
	packs := func(ids ...string) []CreatorLegacyOption {
		var opts []CreatorLegacyOption
		for _, id := range ids {
			opts = append(opts, option(id, g(id)))
		}
		return opts
	}
	foci := func(ids ...string) []CreatorLegacyOption {
		var opts []CreatorLegacyOption
		for _, id := range ids {
			o := option(id, g(id))
			if id != "component-pouch" {
				o.Focus = id
			}
			opts = append(opts, o)
		}
		return opts
	}
	arcane := func() []CreatorLegacyOption { return foci("component-pouch", "crystal", "orb", "rod", "staff", "wand") }
	holy := func() []CreatorLegacyOption { return foci("amulet", "emblem", "reliquary") }
	explorer := "explorers-pack"
	dungeoneer := "dungeoneers-pack"
	scholar := "scholars-pack"
	priest := "priests-pack"
	leather := "leather-armor"
	switch classID {
	case "barbarian":
		group("primary", weaponOptions(weapon.Martial, true)...)
		group("secondary", append([]CreatorLegacyOption{option("two-handaxes", w("handaxe", 2))}, simple()...)...)
		out.Fixed = []CreatorEquipmentItem{g(explorer), w("javelin", 4)}
	case "bard":
		group("primary", append([]CreatorLegacyOption{option("rapier", w("rapier", 1)), option("longsword", w("longsword", 1))}, simple()...)...)
		group("pack", packs("diplomats-pack", "entertainers-pack")...)
		group("instrument", foci("bagpipes", "drum", "dulcimer", "flute", "horn", "lute", "lyre", "pan-flute", "shawm", "viol")...)
		out.Fixed = []CreatorEquipmentItem{armor(leather), w("dagger", 1)}
	case "cleric":
		warhammer := option("warhammer", w("warhammer", 1))
		warhammer.Requirement = "dwarf"
		chain := option("chain-mail", armor("chain-mail"))
		chain.Requirement = "life-domain"
		group("primary", option("mace", w("mace", 1)), warhammer)
		group("armor", option("scale-mail", armor("scale-mail")), option(leather, armor(leather)), chain)
		group("secondary", append([]CreatorLegacyOption{weaponAndAmmo("light-crossbow", "bolt")}, simple()...)...)
		group("pack", packs(priest, explorer)...)
		group("focus", holy()...)
		out.Fixed = []CreatorEquipmentItem{armor("shield")}
	case "druid":
		group("primary", append([]CreatorLegacyOption{option("shield", armor("shield"))}, simple()...)...)
		group("secondary", append([]CreatorLegacyOption{option("scimitar", w("scimitar", 1))}, simpleMelee()...)...)
		group("focus", foci("sprig-of-mistletoe", "wooden-staff", "yew-wand", "totem")...)
		out.Fixed = []CreatorEquipmentItem{armor(leather), g(explorer)}
	case "fighter":
		group("armor", option("chain-mail", armor("chain-mail")), option(leather, armor(leather), w("longbow", 1), ammo("arrow")))
		group("primary", martial()...)
		group("secondary", append([]CreatorLegacyOption{option("shield", armor("shield"))}, martial()...)...)
		group("ranged", weaponAndAmmo("light-crossbow", "bolt"), option("two-handaxes", w("handaxe", 2)))
		group("pack", packs(dungeoneer, explorer)...)
	case "monk":
		group("primary", append([]CreatorLegacyOption{option("shortsword", w("shortsword", 1))}, simple()...)...)
		group("pack", packs(dungeoneer, explorer)...)
		out.Fixed = []CreatorEquipmentItem{w("dart", 10)}
	case "paladin":
		group("primary", martial()...)
		group("secondary", append([]CreatorLegacyOption{option("shield", armor("shield"))}, martial()...)...)
		group("ranged", append([]CreatorLegacyOption{option("five-javelins", w("javelin", 5))}, simpleMelee()...)...)
		group("pack", packs(priest, explorer)...)
		group("focus", holy()...)
		out.Fixed = []CreatorEquipmentItem{armor("chain-mail")}
	case "ranger":
		group("armor", option("scale-mail", armor("scale-mail")), option(leather, armor(leather)))
		// Two independently chosen simple melee weapons or two shortswords.
		opts := simpleMelee()
		group("primary", append([]CreatorLegacyOption{option("shortsword", w("shortsword", 1))}, opts...)...)
		group("secondary", append([]CreatorLegacyOption{option("shortsword", w("shortsword", 1))}, simpleMelee()...)...)
		group("pack", packs(dungeoneer, explorer)...)
		out.Fixed = []CreatorEquipmentItem{w("longbow", 1), ammo("arrow"), g("quiver")}
	case "rogue":
		group("primary", option("rapier", w("rapier", 1)), option("shortsword", w("shortsword", 1)))
		group("secondary", option("shortbow-with-ammo", w("shortbow", 1), ammo("arrow"), g("quiver")), option("shortsword", w("shortsword", 1)))
		group("pack", packs("burglars-pack", dungeoneer, explorer)...)
		out.Fixed = []CreatorEquipmentItem{armor(leather), w("dagger", 2), g("thieves-tools")}
	case "sorcerer", "warlock":
		group("primary", append([]CreatorLegacyOption{weaponAndAmmo("light-crossbow", "bolt")}, simple()...)...)
		group("focus", arcane()...)
		if classID == "sorcerer" {
			group("pack", packs(dungeoneer, explorer)...)
			out.Fixed = []CreatorEquipmentItem{w("dagger", 2)}
		} else {
			group("pack", packs(scholar, dungeoneer)...)
			group("secondary", simple()...)
			out.Fixed = []CreatorEquipmentItem{armor(leather), w("dagger", 2)}
		}
	case "wizard":
		group("primary", option("quarterstaff", w("quarterstaff", 1)), option("dagger", w("dagger", 1)))
		group("focus", arcane()...)
		group("pack", packs(scholar, explorer)...)
		out.Fixed = []CreatorEquipmentItem{g("spellbook")}
	default:
		return CreatorLegacyPackage{}, fmt.Errorf("unsupported initial class")
	}
	return out, buildErr
}

// The renderer receives the choices but never supplies their quantities,
// mechanics, prerequisites, or a fabricated item snapshot.
func resolveLegacyPackage(plan CreatorLegacyPackage, picks map[string]string, species, subclass string) ([]CreatorEquipmentItem, []string, string, error) {
	parts := slices.Clone(plan.Fixed)
	var missing []string
	focus := ""
	used := 0
	for _, group := range plan.Groups {
		id, present := picks[group.ID]
		if !present {
			missing = append(missing, "class-equipment-"+group.ID)
			continue
		}
		used++
		at := slices.IndexFunc(group.Options, func(o CreatorLegacyOption) bool { return o.ID == id })
		if at < 0 {
			return nil, nil, "", fmt.Errorf("invalid equipment option")
		}
		opt := group.Options[at]
		if opt.Requirement == "dwarf" && species != "dwarf" || opt.Requirement == "life-domain" && subclass != "life-domain" {
			return nil, nil, "", fmt.Errorf("equipment proficiency prerequisite missing")
		}
		parts = append(parts, opt.Items...)
		if opt.Focus != "" {
			focus = opt.Focus
		}
	}
	if used != len(picks) {
		return nil, nil, "", fmt.Errorf("unexpected equipment choice group")
	}
	// The Ranger's shortsword option is a pair, not mix-and-match.
	if (picks["primary"] == "shortsword") != (picks["secondary"] == "shortsword") && slices.ContainsFunc(plan.Fixed, func(i CreatorEquipmentItem) bool { return i.ID == "quiver" }) && slices.ContainsFunc(plan.Fixed, func(i CreatorEquipmentItem) bool { return i.ID == "longbow" }) && picks["primary"] != "" && picks["secondary"] != "" {
		return nil, nil, "", fmt.Errorf("choose either two shortswords or two simple melee weapons")
	}
	var merged []CreatorEquipmentItem
	for _, part := range parts {
		at := slices.IndexFunc(merged, func(i CreatorEquipmentItem) bool { return i.CatalogID == part.CatalogID && i.ID == part.ID })
		if at < 0 {
			merged = append(merged, part)
		} else {
			merged[at].Quantity += part.Quantity
		}
	}
	return merged, missing, focus, nil
}

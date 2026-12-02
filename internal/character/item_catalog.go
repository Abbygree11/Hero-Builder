package character

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Independent source snapshots, generated from 5e-bits/5e-database
// a6212beb4b278917c2cff41c2b04c4ef4f3e0d6f. SRD 5.1/5.2.1, CC BY 4.0.
// Only factual metadata is included; see docs/modules/item-catalog.md.
//
//go:embed itemdata/2014.json
var gear2014JSON []byte

//go:embed itemdata/2024.json
var gear2024JSON []byte

type equipmentCatalogRow struct {
	Catalog    string
	ID         string
	Name       string
	Kind       inventory.Kind
	Category   string
	CP         *int64
	Weight     *int64
	AC         int
	Dex        bool
	Cap        *int
	Str        int
	Stealth    bool
	Manual     bool
	Rarity     string
	Attunement bool
	Family     bool
}

type equipmentCatalogIndex struct {
	rows  []equipmentCatalogRow
	byKey map[string]equipmentCatalogRow
}

func parseEquipmentCatalog(raw []byte) equipmentCatalogIndex {
	var rows []equipmentCatalogRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		panic(err)
	}
	idx := equipmentCatalogIndex{rows: rows, byKey: make(map[string]equipmentCatalogRow, len(rows))}
	for _, row := range rows {
		key := row.Catalog + "/" + row.ID
		if _, ok := idx.byKey[key]; ok {
			panic("duplicate equipment catalog entry: " + key)
		}
		idx.byKey[key] = row
	}
	return idx
}

var gear2014 = parseEquipmentCatalog(gear2014JSON)
var gear2024 = parseEquipmentCatalog(gear2024JSON)

func equipmentIndex(p ruleset.Ref) (equipmentCatalogIndex, error) {
	if _, err := ruleset.Resolve(p); err != nil {
		return equipmentCatalogIndex{}, err
	}
	switch p.Edition {
	case ruleset.DnD2014:
		return gear2014, nil
	case ruleset.DnD2024:
		return gear2024, nil
	default:
		return equipmentCatalogIndex{}, ruleset.ErrUnavailable
	}
}

func equipmentCatalogLookup(p ruleset.Ref, catalog, id string) (equipmentCatalogRow, error) {
	idx, err := equipmentIndex(p)
	if err != nil {
		return equipmentCatalogRow{}, err
	}
	r, ok := idx.byKey[catalog+"/"+id]
	if !ok || r.Family {
		return equipmentCatalogRow{}, fmt.Errorf("unknown or nonconcrete item %q in %q", id, catalog)
	}
	return r, nil
}

func equipmentCatalogTemplate(p ruleset.Ref, catalog, id string) (inventory.Template, error) {
	r, err := equipmentCatalogLookup(p, catalog, id)
	if err != nil {
		return inventory.Template{}, err
	}
	if catalog == "srd-weapons" {
		return inventory.Template{}, fmt.Errorf("weapon requires canonical weapon template")
	}
	d := inventory.Details{Name: r.Name, Kind: r.Kind, WeightMilliLB: r.Weight, ValueCP: r.CP, Rarity: r.Rarity, RequiresAttunement: r.Attunement}
	if r.Category != "" {
		d.Tags = append(d.Tags, "category:"+r.Category)
	}
	if r.Manual {
		d.Tags = append(d.Tags, "manual-effect")
	}
	if r.Stealth {
		d.Tags = append(d.Tags, "stealth-disadvantage")
	}
	if r.Str > 0 {
		d.Tags = append(d.Tags, fmt.Sprintf("minimum-strength:%d", r.Str))
	}
	switch r.Kind {
	case inventory.Armor:
		category := inventory.LightArmor
		switch r.Category {
		case "Medium":
			category = inventory.MediumArmor
		case "Heavy":
			category = inventory.HeavyArmor
		}
		f := armor.Formula{Base: r.AC}
		if r.Dex {
			f.Terms = []armor.Term{{Stat: armor.DEX, Cap: r.Cap}}
		}
		d.Armor = &inventory.ArmorSpec{Category: category, Formula: f}
	case inventory.Shield:
		ac := r.AC
		d.ShieldAC = &ac
	}
	t := inventory.Template{Ref: starterItemReference(p, catalog, id), Details: d.Clone()}
	return t, t.Validate()
}

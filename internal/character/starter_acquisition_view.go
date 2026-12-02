package character

import (
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// SheetAcquisition lists only the canonical items accepted by the current
// starter acquisition transition. Price remains an explicit table input.
type SheetAcquisition struct {
	CatalogID          string       `json:"catalogId"`
	CatalogVersion     string       `json:"catalogVersion"`
	ID                 string       `json:"id"`
	Name               string       `json:"name"`
	Kind               string       `json:"kind"`
	Stackable          bool         `json:"stackable"`
	ValueCP            *wireDecimal `json:"valueCp,omitempty"`
	WeightMilliLB      *wireDecimal `json:"weightMilliLb,omitempty"`
	Rarity             string       `json:"rarity,omitempty"`
	RequiresAttunement bool         `json:"requiresAttunement"`
	Manual             bool         `json:"manual"`
	Pack               bool         `json:"pack"`
}

func starterAcquisitionRows(p ruleset.Ref) ([]SheetAcquisition, error) {
	catalog, err := weapon.StarterCatalog(p, weapon.StarterCatalogID, weapon.StarterVersion)
	if err != nil {
		return nil, err
	}
	var out []SheetAcquisition
	add := func(catalog, id string) error {
		t, err := starterAcquisitionTemplate(p, catalog, id)
		if err != nil {
			return err
		}
		_, pack := starterPackContents(p, id)
		out = append(out, SheetAcquisition{
			CatalogID: catalog, CatalogVersion: t.Ref.Version, ID: t.Ref.ID,
			Name: t.Details.Name, Kind: string(t.Details.Kind), Stackable: t.Details.Kind == inventory.Consumable,
			ValueCP:       wirePointer(t.Details.ValueCP, func(v int64) wireDecimal { return wireDecimal(v) }),
			WeightMilliLB: wirePointer(t.Details.WeightMilliLB, func(v int64) wireDecimal { return wireDecimal(v) }),
			Rarity:        t.Details.Rarity, RequiresAttunement: t.Details.RequiresAttunement,
			Manual: slices.Contains(t.Details.Tags, "manual-effect"), Pack: catalog == "srd-gear" && pack,
		})
		return nil
	}
	for _, w := range catalog.Weapons {
		if err := add(catalog.ID, w.ID); err != nil {
			return nil, err
		}
	}
	idx, err := equipmentIndex(p)
	if err != nil {
		return nil, err
	}
	for _, row := range idx.rows {
		if row.Catalog == "srd-weapons" || row.Family || genericStarterScroll(row.Catalog, row.ID) {
			continue
		}
		if err := add(row.Catalog, row.ID); err != nil {
			return nil, err
		}
	}
	spells, err := starterScrollSpells(p)
	if err != nil {
		return nil, err
	}
	for _, d := range spells.ordered {
		if err := add(starterScrollCatalogID, d.ID); err != nil {
			return nil, err
		}
	}
	return out, nil
}

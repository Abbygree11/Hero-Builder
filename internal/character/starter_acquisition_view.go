package character

import (
	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// SheetAcquisition lists only the canonical items accepted by the current
// starter acquisition transition. Price remains an explicit table input.
type SheetAcquisition struct {
	CatalogID      string `json:"catalogId"`
	CatalogVersion string `json:"catalogVersion"`
	ID             string `json:"id"`
	Name           string `json:"name"`
	Kind           string `json:"kind"`
	Stackable      bool   `json:"stackable"`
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
		out = append(out, SheetAcquisition{
			CatalogID: catalog, CatalogVersion: t.Ref.Version, ID: t.Ref.ID,
			Name: t.Details.Name, Kind: string(t.Details.Kind), Stackable: t.Details.Kind == inventory.Consumable,
		})
		return nil
	}
	for _, w := range catalog.Weapons {
		if err := add(catalog.ID, w.ID); err != nil {
			return nil, err
		}
	}
	for _, id := range []string{"arrow", "bolt", "bullet"} {
		if err := add("srd-ammunition", id); err != nil {
			return nil, err
		}
	}
	for _, id := range []string{"chain-mail", "leather-armor", "studded-leather", "shield"} {
		if err := add("srd-starter-gear", id); err != nil {
			return nil, err
		}
	}
	return out, nil
}

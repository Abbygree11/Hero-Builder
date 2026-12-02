// Package weapon resolves a bounded, versioned D&D equipment catalog.
// Local IDs do not identify a shared weapon across editions.
package weapon

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const (
	StarterCatalogID = "srd-weapons"
	StarterVersion   = "v1"
)

type Category string
type Kind string
type Property string
type Mastery string

const (
	Simple  Category = "simple"
	Martial Category = "martial"
	Melee   Kind     = "melee"
	Ranged  Kind     = "ranged"

	Finesse    Property = "finesse"
	Light      Property = "light"
	Thrown     Property = "thrown"
	TwoHanded  Property = "two-handed"
	Versatile  Property = "versatile"
	Ammunition Property = "ammunition"
	Loading    Property = "loading"
	Heavy      Property = "heavy"
	Reach      Property = "reach"

	Nick   Mastery = "nick"
	Vex    Mastery = "vex"
	Slow   Mastery = "slow"
	Sap    Mastery = "sap"
	Topple Mastery = "topple"
	Graze  Mastery = "graze"
	Push   Mastery = "push"
	Cleave Mastery = "cleave"
)

// Definition contains base mechanical data, not an owned item or an
// entitlement to use a mastery property. Range is in feet for ordinary
// ranged attacks or the thrown mode of a melee weapon.
type Definition struct {
	ID             string
	Name           string
	Category       Category
	Kind           Kind
	Dice           dice.Pool
	DamageType     damage.Type
	VersatileSides int
	NormalRange    int
	LongRange      int
	Mastery        Mastery
	Properties     []Property
}

func (d Definition) Has(p Property) bool {
	return slices.Contains(d.Properties, p)
}

type Catalog struct {
	Profile ruleset.Ref
	ID      string
	Version string
	Weapons []Definition
}

func definition(id, name string, category Category, kind Kind, count, sides int, dtype damage.Type, versatile, normal, long int, mastery Mastery, properties ...Property) Definition {
	return Definition{ID: id, Name: name, Category: category, Kind: kind, Dice: dice.Pool{Count: count, Sides: sides}, DamageType: dtype, VersatileSides: versatile, NormalRange: normal, LongRange: long, Mastery: mastery, Properties: properties}
}

// StarterCatalog produces independent data for each exact registered
// edition. Unsupported catalog versions and missing entries never fall back.
func StarterCatalog(profile ruleset.Ref, id, version string) (Catalog, error) {
	if _, err := ruleset.Resolve(profile); err != nil {
		return Catalog{}, err
	}
	if id != StarterCatalogID || version != StarterVersion {
		return Catalog{}, fmt.Errorf("unknown starter weapon catalog")
	}
	c := Catalog{Profile: profile, ID: id, Version: version}
	switch profile.Edition {
	case ruleset.DnD2014:
		c.Weapons = weapons2014()
	case ruleset.DnD2024:
		c.Weapons = weapons2024()
	default:
		return Catalog{}, ruleset.ErrUnavailable
	}
	return c, nil
}

func Lookup(profile ruleset.Ref, id, version, weaponID string) (Definition, error) {
	c, err := StarterCatalog(profile, id, version)
	if err != nil {
		return Definition{}, err
	}
	for _, w := range c.Weapons {
		if w.ID == weaponID {
			return w, nil
		}
	}
	return Definition{}, fmt.Errorf("unsupported weapon: %q", weaponID)
}

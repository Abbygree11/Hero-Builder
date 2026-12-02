package weapon

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func profile(edition ruleset.EditionID) ruleset.Ref {
	return ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
}

func TestIndependentStarterWeaponCatalogs(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := profile(edition)
		c, err := StarterCatalog(p, StarterCatalogID, StarterVersion)
		if err != nil || c.Profile != p || len(c.Weapons) != map[ruleset.EditionID]int{ruleset.DnD2014: 34, ruleset.DnD2024: 37}[edition] {
			t.Fatal(c, err)
		}
		ids := map[string]bool{}
		for _, w := range c.Weapons {
			if ids[w.ID] || w.ID == "" || w.Name == "" || (w.Mastery != "") != (edition == ruleset.DnD2024) {
				t.Fatal(w)
			}
			ids[w.ID] = true
			if err := (damage.Formula{{Type: w.DamageType, Dice: &w.Dice}}).Validate(); err != nil {
				t.Fatal(w, err)
			}
			if (w.VersatileSides != 0) != w.Has(Versatile) || (w.NormalRange > 0) != (w.Kind == Ranged || w.Has(Thrown)) || w.LongRange < w.NormalRange {
				t.Fatal(w)
			}
		}
		c.Weapons[0].Properties[0] = Heavy
		c.Weapons[0].Dice.Sides = 100
		fresh, err := StarterCatalog(p, StarterCatalogID, StarterVersion)
		if err != nil || fresh.Weapons[0].Has(Heavy) || fresh.Weapons[0].Dice.Sides != 4 {
			t.Fatal("catalog mutation escaped", fresh, err)
		}
		for _, version := range []string{"", "latest", "v2"} {
			if _, err := StarterCatalog(p, StarterCatalogID, version); err == nil {
				t.Fatal("unknown version accepted")
			}
		}
		if d, err := Lookup(p, StarterCatalogID, StarterVersion, "unknown"); err == nil || !reflect.DeepEqual(d, Definition{}) {
			t.Fatal(d, err)
		}
	}
	a, err := Lookup(profile(ruleset.DnD2014), StarterCatalogID, StarterVersion, "trident")
	if err != nil || a.Dice.Sides != 6 || a.VersatileSides != 8 || a.Mastery != "" {
		t.Fatal(a, err)
	}
	b, err := Lookup(profile(ruleset.DnD2024), StarterCatalogID, StarterVersion, "trident")
	if err != nil || b.Dice.Sides != 8 || b.VersatileSides != 10 || b.Mastery != Topple {
		t.Fatal(b, err)
	}
	for _, p := range []ruleset.Ref{{}, ruleset.DevelopmentRef(), {System: "other", Edition: ruleset.DnD2024, Version: ruleset.InitialVersion}} {
		if _, err := StarterCatalog(p, StarterCatalogID, StarterVersion); err == nil {
			t.Fatal("foreign profile accepted", p)
		}
	}
}

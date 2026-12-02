package magic

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestFullSpellCatalog(t *testing.T) {
	for _, tc := range []struct {
		edition ruleset.EditionID
		count   int
	}{
		{ruleset.DnD2014, 319},
		{ruleset.DnD2024, 339},
	} {
		c, err := StarterSpellCatalog(profile(tc.edition), "srd-spells", "v4")
		if err != nil || len(c.Spells) != tc.count {
			t.Fatal(tc, err, len(c.Spells))
		}
		seen := map[string]bool{}
		for _, s := range c.Spells {
			if seen[s.ID] || s.ID == "" || s.Level < 0 || s.Level > 9 || len(s.Classes) == 0 || len(s.Effects) == 0 || s.CastingTime == "" {
				t.Fatal("invalid spell", s)
			}
			seen[s.ID] = true
		}
		heal, err := c.lookup("cure-wounds")
		if err != nil || !slices.Contains(heal.Classes, "paladin") || heal.Effects[0].Kind != Healing {
			t.Fatal(heal, err)
		}
		acid, err := c.lookup("acid-arrow")
		if err != nil || slices.Contains(acid.Classes, "druid") || !slices.Contains(acid.Classes, "wizard") {
			t.Fatal("subclass spell misclassified as base class spell", acid, err)
		}
	}
}

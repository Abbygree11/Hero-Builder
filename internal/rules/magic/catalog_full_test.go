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

func TestExpandedSpellEffects(t *testing.T) {
	for _, tc := range []struct {
		edition                   ruleset.EditionID
		id                        string
		base, sides, perSlot, at5 int
		attack                    bool
		save                      string
	}{
		{ruleset.DnD2014, "chill-touch", 1, 8, 0, 1, true, ""},
		{ruleset.DnD2024, "chill-touch", 1, 10, 0, 1, true, ""},
		{ruleset.DnD2014, "poison-spray", 1, 12, 0, 1, false, "con"},
		{ruleset.DnD2024, "poison-spray", 1, 12, 0, 1, true, ""},
		{ruleset.DnD2014, "vicious-mockery", 1, 4, 0, 1, false, "wis"},
		{ruleset.DnD2024, "vicious-mockery", 1, 6, 0, 1, false, "wis"},
		{ruleset.DnD2014, "inflict-wounds", 3, 10, 1, 0, true, ""},
		{ruleset.DnD2024, "inflict-wounds", 2, 10, 1, 0, false, "con"},
		{ruleset.DnD2024, "fireball", 8, 6, 1, 0, false, "dex"},
	} {
		c, err := StarterSpellCatalog(profile(tc.edition), "srd-spells", "v4")
		if err != nil {
			t.Fatal(err)
		}
		s, err := c.lookup(tc.id)
		if err != nil || len(s.Effects) != 1 {
			t.Fatal(tc, s, err)
		}
		e := s.Effects[0]
		if e.Kind != Damage || e.Sides != tc.sides || e.Dice.Base != tc.base || e.Dice.PerSlot != tc.perSlot || e.Dice.At5 != tc.at5 || s.Attack != tc.attack || string(s.Save) != tc.save {
			t.Fatal(tc, s)
		}
	}
}

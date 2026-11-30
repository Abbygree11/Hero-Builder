package origin

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func fixture(edition ruleset.EditionID) (Catalog, Selection) {
	ref := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
	c := Catalog{
		ID: "example", Version: "v1", Profile: ref, Source: "synthetic test definitions", License: "test",
		Definitions: []Definition{
			{ID: "folk", Name: "Folk", Kind: Species, RequiresVariant: true, Grants: []Grant{
				{ID: "walk", Kind: Movement, Target: "walk", Value: 30},
				{ID: "sense", Kind: Sense, Target: "darkvision", Value: 60},
			}},
			{ID: "forest", Name: "Forest", Kind: Variant, Parent: "folk", Grants: []Grant{
				{ID: "resist", Kind: Resistance, Target: "cold"},
				{ID: "spell", Kind: Spell, Target: "example-spell", MinLevel: 3},
			}},
			{ID: "other", Name: "Other", Kind: Species},
			{ID: "other-variant", Name: "Other Variant", Kind: Variant, Parent: "other"},
			{ID: "scholar", Name: "Scholar", Kind: Background, Grants: []Grant{{ID: "tool", Kind: Tool, Target: "scribe"}},
				Choices: []ChoiceGroup{{ID: "skill", Count: 1, Options: []Grant{
					{ID: "arcana", Kind: Skill, Target: "arcana"},
					{ID: "history", Kind: Skill, Target: "history"},
				}}}},
		},
	}
	s := Selection{CatalogID: c.ID, CatalogVersion: c.Version, Profile: ref, SpeciesID: "folk", VariantID: "forest", BackgroundID: "scholar", Choices: map[string]map[string][]string{"scholar": {"skill": {"arcana"}}}}
	if edition == ruleset.DnD2014 {
		c.Definitions[0].FixedASI = []Increase{{Stat: effect.DEX, Amount: 2}}
		c.Definitions[1].FixedASI = []Increase{{Stat: effect.WIS, Amount: 1}}
	} else {
		c.Definitions[4].AllowedASI = []effect.Stat{effect.INT, effect.WIS, effect.CON}
		s.BackgroundASI = []Increase{{Stat: effect.INT, Amount: 2}, {Stat: effect.WIS, Amount: 1}}
	}
	return c, s
}

func TestOriginResolutionByEdition(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		c, s := fixture(edition)
		r, err := Resolve(c, s, 1)
		if err != nil || len(r.Sources) != 3 || len(r.Entitlements) != 5 {
			t.Fatal(r, err)
		}
		if r.Entitlements[0].SourceID != r.Sources[0].ID || r.Entitlements[2].SourceID != r.Sources[1].ID || r.Entitlements[4].Grant.Target != "arcana" {
			t.Fatal("incorrect provenance", r)
		}
		if edition == ruleset.DnD2014 {
			if len(r.Sources[0].Effects) != 1 || r.Sources[0].Effects[0].Amount != 2 || len(r.Sources[1].Effects) != 1 || len(r.Sources[2].Effects) != 0 {
				t.Fatal(r)
			}
		} else if len(r.Sources[0].Effects) != 0 || len(r.Sources[1].Effects) != 0 || len(r.Sources[2].Effects) != 2 {
			t.Fatal(r)
		}
		later, err := Resolve(c, s, 3)
		if err != nil || len(later.Entitlements) != 6 || !reflect.DeepEqual(later.Sources, r.Sources) {
			t.Fatal(later, err)
		}
		again, err := Resolve(c, s, 1)
		if err != nil || !reflect.DeepEqual(again, r) {
			t.Fatal("not repeatable", err)
		}
	}
	c, s := fixture(ruleset.DnD2024)
	s.BackgroundASI = []Increase{{Stat: effect.INT, Amount: 1}, {Stat: effect.WIS, Amount: 1}, {Stat: effect.CON, Amount: 1}}
	if _, err := Resolve(c, s, 1); err != nil {
		t.Fatal(err)
	}
}

func TestOriginRejectsInvalidSelections(t *testing.T) {
	for _, change := range []func(*Catalog, *Selection){
		func(_ *Catalog, s *Selection) { s.CatalogVersion = "latest" },
		func(_ *Catalog, s *Selection) { s.Profile.Edition = ruleset.DnD2014 },
		func(_ *Catalog, s *Selection) { s.VariantID = "" },
		func(_ *Catalog, s *Selection) { s.VariantID = "other-variant" },
		func(_ *Catalog, s *Selection) { s.BackgroundID = "folk" },
		func(_ *Catalog, s *Selection) { s.BackgroundASI[1].Stat = effect.INT },
		func(_ *Catalog, s *Selection) { s.BackgroundASI[1].Stat = effect.STR },
		func(_ *Catalog, s *Selection) { s.BackgroundASI[1].Amount = 2 },
		func(_ *Catalog, s *Selection) { s.Choices = nil },
		func(_ *Catalog, s *Selection) { s.Choices["scholar"]["skill"] = []string{"unknown"} },
		func(_ *Catalog, s *Selection) { s.Choices["other"] = nil },
		func(c *Catalog, _ *Selection) { c.Definitions[0].FixedASI = []Increase{{Stat: effect.DEX, Amount: 2}} },
		func(c *Catalog, _ *Selection) { c.Definitions[1].Parent = "scholar" },
		func(c *Catalog, _ *Selection) { c.Definitions = append(c.Definitions, c.Definitions[0]) },
		func(c *Catalog, _ *Selection) { c.Definitions[0].Grants[0].Value = -1 },
		func(c *Catalog, _ *Selection) { c.Definitions[4].Choices[0].Options[0].Target = "bad" },
	} {
		c, s := fixture(ruleset.DnD2024)
		change(&c, &s)
		if got, err := Resolve(c, s, 1); err == nil || !reflect.DeepEqual(got, Result{}) {
			t.Fatal("accepted invalid origin", got, err)
		}
	}
	c, s := fixture(ruleset.DnD2014)
	s.BackgroundASI = []Increase{{Stat: effect.INT, Amount: 2}, {Stat: effect.WIS, Amount: 1}}
	if _, err := Resolve(c, s, 1); err == nil {
		t.Fatal("double ASI")
	}
}

func TestOriginIndependentResult(t *testing.T) {
	c, s := fixture(ruleset.DnD2024)
	c.Definitions[0].Bonuses = []effect.NumericEffect{{ID: "example", Target: effect.Target{Kind: effect.ArmorClass}, Fixed: 1, When: &effect.FactCondition{All: []string{"active"}}}}
	r, err := Resolve(c, s, 1)
	if err != nil {
		t.Fatal(err)
	}
	r.Sources[0].Bonuses[0].When.All[0] = "changed"
	r.Sources[2].Effects[0].Amount = 1
	if c.Definitions[0].Bonuses[0].When.All[0] != "active" || s.BackgroundASI[0].Amount != 2 {
		t.Fatal("aliased source")
	}
}

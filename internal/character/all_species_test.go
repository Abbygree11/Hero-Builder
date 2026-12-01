package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Exercise the current playable origin path for every open species and
// lineage, not just isolated data validation. Manual features remain
// explicitly outside the automated transition coverage.
func TestAllOpenSpeciesCreateAndRestore(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		base := completeStarterDocument(t, edition)
		s := base.Draft.Origin.Selection
		c, err := origin.StarterCatalog(s.Profile, s.CatalogID, s.CatalogVersion)
		if err != nil {
			t.Fatal(err)
		}
		var speciesCount, combinations int
		for _, species := range c.Definitions {
			if species.Kind != origin.Species {
				continue
			}
			speciesCount++
			var variants []origin.Definition
			for _, variant := range c.Definitions {
				if variant.Kind == origin.Variant && variant.Parent == species.ID {
					variants = append(variants, variant)
				}
			}
			if !species.RequiresVariant {
				variants = append(variants, origin.Definition{})
			}
			for _, variant := range variants {
				combinations++
				t.Run(string(edition)+"/"+species.ID+"/"+variant.ID, func(t *testing.T) {
					d := completeStarterDocument(t, edition)
					s := &d.Draft.Origin.Selection
					s.SpeciesID, s.VariantID = species.ID, variant.ID
					s.Choices = map[string]map[string][]string{}
					selected := []origin.Definition{species, variant}
					for _, def := range c.Definitions {
						if def.ID == s.BackgroundID {
							selected = append(selected, def)
						}
					}
					known := map[string]bool{}
					key := func(g origin.Grant) string { return string(g.Kind) + ":" + g.Target }
					unique := func(g origin.Grant) bool { return g.Kind == origin.Language || g.Kind == origin.Skill }
					for _, def := range selected {
						for _, g := range def.Grants {
							if unique(g) {
								known[key(g)] = true
							}
						}
					}
					for _, def := range selected {
						for _, group := range def.Choices {
							if s.Choices[def.ID] == nil {
								s.Choices[def.ID] = map[string][]string{}
							}
							for _, g := range group.Options {
								if unique(g) && known[key(g)] {
									continue
								}
								if unique(g) {
									known[key(g)] = true
								}
								s.Choices[def.ID][group.ID] = append(s.Choices[def.ID][group.ID], g.ID)
								if len(s.Choices[def.ID][group.ID]) == group.Count {
									break
								}
							}
						}
					}
					r, err := origin.Resolve(c, *s, 1)
					if err != nil {
						t.Fatal(err)
					}
					if _, err := origin.Resolve(c, *s, 5); err != nil {
						t.Fatal("later level", err)
					}
					options, err := progression.StarterSkillOptions(s.Profile, "fighter")
					if err != nil {
						t.Fatal(err)
					}
					d.Draft.Choices.Skills = nil
					for _, id := range options {
						if !known["skill:"+string(id)] {
							d.Draft.Choices.Skills = append(d.Draft.Choices.Skills, check.Skill(id))
						}
						if len(d.Draft.Choices.Skills) == 2 {
							break
						}
					}
					initialized, err := InitializeStarterDocument(d)
					if err != nil {
						t.Fatal("initialize", err)
					}
					b, err := EncodeDocument(initialized)
					if err != nil {
						t.Fatal(err)
					}
					restored, err := DecodeDocument(b)
					if err != nil || !reflect.DeepEqual(initialized, restored) {
						t.Fatal("round trip", err)
					}
					sheet, err := ProjectStarterSheet(restored, 1)
					if err != nil || sheet.Origin.SpeciesID != species.ID || sheet.Origin.VariantID != variant.ID || sheet.BaseSpeed == nil || len(sheet.Origin.Grants) != len(r.Entitlements) {
						t.Fatal("sheet", err)
					}
					if species.ID == "half-elf" && (int(sheet.Abilities.STR) != d.Draft.Base.STR+1 || int(sheet.Abilities.DEX) != d.Draft.Base.DEX+1 || int(sheet.Abilities.CHA) != d.Draft.Base.CHA+2) {
						t.Fatal("selected half-elf ability increases", sheet.Abilities)
					}
				})
			}
		}
		want := 18
		if edition == ruleset.DnD2024 {
			want = 28
		}
		if speciesCount != 9 || combinations != want {
			t.Fatal("open species coverage", edition, speciesCount, combinations)
		}
	}
}

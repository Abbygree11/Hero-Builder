package origin

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// StarterCatalog returns fresh, version-pinned data from a small verified SRD
// subset. It is not a complete creation catalog; unresolved features and
// equipment are tracked in the catalog documentation.
func StarterCatalog(profile ruleset.Ref, catalogID, version string) (Catalog, error) {
	if _, err := ruleset.Resolve(profile); err != nil {
		return Catalog{}, err
	}
	if catalogID != "srd-origin" || (version != "v1" && !(version == "v2" && profile.Edition == ruleset.DnD2024)) {
		return Catalog{}, fmt.Errorf("unknown starter origin catalog version")
	}
	c := Catalog{
		ID: catalogID, Version: version, Profile: profile, License: "CC-BY-4.0",
	}
	switch profile.Edition {
	case ruleset.DnD2014:
		c.Source = "https://media.dndbeyond.com/compendium-images/srd/5.1/SRD_CC_v5.1.pdf"
		c.Definitions = append(starter2014(), additionalSpecies2014()...)
	case ruleset.DnD2024:
		c.Source = "https://media.dndbeyond.com/compendium-images/srd/5.2/SRD_CC_v5.2.1.pdf"
		c.Definitions = append(starter2024(), additionalSpecies2024()...)
		if version == "v2" {
			// A new, explicitly selected catalog revision enables the starter
			// origin resources. v1 checkpoints never acquire new pools on load.
			c.Definitions[0].Grants = append(c.Definitions[0].Grants, Grant{ID: "common", Kind: Language, Target: "common"})
			for i := range c.Definitions {
				if c.Definitions[i].ID != "human" {
					continue
				}
				for j := range c.Definitions[i].Choices {
					group := &c.Definitions[i].Choices[j]
					if group.ID == "origin-feat" {
						for k, g := range group.Options {
							if g.Target == "manual-magic-initiate" {
								group.Options = append(group.Options[:k], group.Options[k+1:]...)
								break
							}
						}
						for _, list := range []string{"cleric", "druid", "wizard"} {
							id := "human-magic-initiate-" + list
							group.Options = append(group.Options, Grant{ID: id, Kind: Feat, Target: id})
						}
					}
				}
			}
		}
	default:
		return Catalog{}, ruleset.ErrUnavailable
	}
	return c, nil
}

func dwarfHP() effect.NumericEffect {
	return effect.NumericEffect{ID: "dwarven-toughness", Target: effect.Target{Kind: effect.MaximumHP}, PerLevel: 1}
}

func starter2014() []Definition {
	return []Definition{
		{
			ID: "dwarf", Name: "Dwarf", Kind: Species, RequiresVariant: true,
			FixedASI: []Increase{{Stat: effect.CON, Amount: 2}},
			Grants: []Grant{
				{ID: "medium", Kind: Size, Target: "medium"},
				{ID: "walk", Kind: Movement, Target: "walk", Value: 25},
				{ID: "darkvision", Kind: Sense, Target: "darkvision", Value: 60},
				{ID: "poison-resistance", Kind: Resistance, Target: "poison"},
				{ID: "resilience", Kind: Feature, Target: "dwarven-resilience-2014"},
				{ID: "armor-speed", Kind: Feature, Target: "dwarven-armor-speed-2014"},
				{ID: "training", Kind: Feature, Target: "dwarven-combat-training-2014"},
				{ID: "stonecunning", Kind: Feature, Target: "stonecunning-2014"},
				{ID: "common", Kind: Language, Target: "common"},
				{ID: "dwarvish", Kind: Language, Target: "dwarvish"},
			},
			Choices: []ChoiceGroup{{ID: "artisan-tool", Count: 1, Options: []Grant{
				{ID: "smith", Kind: Tool, Target: "smith-tools"},
				{ID: "brewer", Kind: Tool, Target: "brewer-supplies"},
				{ID: "mason", Kind: Tool, Target: "mason-tools"},
			}}},
		},
		{
			ID: "hill-dwarf", Name: "Hill Dwarf", Kind: Variant, Parent: "dwarf",
			FixedASI: []Increase{{Stat: effect.WIS, Amount: 1}},
			Bonuses:  []effect.NumericEffect{dwarfHP()},
		},
		{
			ID: "human", Name: "Human", Kind: Species,
			FixedASI: []Increase{{Stat: effect.STR, Amount: 1}, {Stat: effect.DEX, Amount: 1}, {Stat: effect.CON, Amount: 1}, {Stat: effect.INT, Amount: 1}, {Stat: effect.WIS, Amount: 1}, {Stat: effect.CHA, Amount: 1}},
			Grants: []Grant{
				{ID: "medium", Kind: Size, Target: "medium"},
				{ID: "walk", Kind: Movement, Target: "walk", Value: 30},
				{ID: "common", Kind: Language, Target: "common"},
			},
			Choices: []ChoiceGroup{{ID: "languages", Count: 1, Options: standardLanguages2014()}},
		},
		{
			ID: "halfling", Name: "Halfling", Kind: Species, RequiresVariant: true,
			FixedASI: []Increase{{Stat: effect.DEX, Amount: 2}},
			Grants: append(halflingGrants(25, "2014"),
				Grant{ID: "common", Kind: Language, Target: "common"},
				Grant{ID: "halfling", Kind: Language, Target: "halfling"}),
		},
		{
			ID: "lightfoot-halfling", Name: "Lightfoot Halfling", Kind: Variant, Parent: "halfling",
			FixedASI: []Increase{{Stat: effect.CHA, Amount: 1}},
			Grants:   []Grant{{ID: "stealthy", Kind: Feature, Target: "naturally-stealthy-2014"}},
		},
		{
			ID: "half-orc", Name: "Half-Orc", Kind: Species,
			FixedASI: []Increase{{Stat: effect.STR, Amount: 2}, {Stat: effect.CON, Amount: 1}},
			Grants: []Grant{
				{ID: "medium", Kind: Size, Target: "medium"},
				{ID: "walk", Kind: Movement, Target: "walk", Value: 30},
				{ID: "darkvision", Kind: Sense, Target: "darkvision", Value: 60},
				{ID: "menacing", Kind: Skill, Target: "intimidation"},
				{ID: "endurance", Kind: Feature, Target: "relentless-endurance-2014"},
				{ID: "savage-attacks", Kind: Feature, Target: "savage-attacks-2014"},
				{ID: "common", Kind: Language, Target: "common"},
				{ID: "orc", Kind: Language, Target: "orc"},
			},
		},
		{
			ID: "acolyte", Name: "Acolyte", Kind: Background,
			Grants: []Grant{
				{ID: "insight", Kind: Skill, Target: "insight"},
				{ID: "religion", Kind: Skill, Target: "religion"},
				{ID: "shelter", Kind: Feature, Target: "shelter-of-the-faithful"},
				{ID: "equipment", Kind: Feature, Target: "acolyte-equipment-2014"},
			},
			Choices: []ChoiceGroup{{ID: "languages", Count: 2, Options: standardLanguages2014()}},
		},
	}
}

// Standard languages are separate from fixed grants. Exotic or campaign
// languages need explicit DM permission, not an automatic origin choice.
func standardLanguages2014() []Grant {
	var out []Grant
	for _, id := range []string{"dwarvish", "elvish", "giant", "gnomish", "goblin", "halfling", "orc"} {
		out = append(out, Grant{ID: id, Kind: Language, Target: id})
	}
	return out
}

func halflingGrants(speed int, edition string) []Grant {
	return []Grant{
		{ID: "small", Kind: Size, Target: "small"},
		{ID: "walk", Kind: Movement, Target: "walk", Value: speed},
		{ID: "luck", Kind: Feature, Target: "halfling-luck-" + edition},
		{ID: "brave", Kind: Feature, Target: "halfling-brave-" + edition},
		{ID: "nimbleness", Kind: Feature, Target: "halfling-nimbleness-" + edition},
	}
}

func starter2024() []Definition {
	return []Definition{
		{
			ID: "dwarf", Name: "Dwarf", Kind: Species,
			Bonuses: []effect.NumericEffect{dwarfHP()},
			Grants: []Grant{
				{ID: "medium", Kind: Size, Target: "medium"},
				{ID: "walk", Kind: Movement, Target: "walk", Value: 30},
				{ID: "darkvision", Kind: Sense, Target: "darkvision", Value: 120},
				{ID: "poison-resistance", Kind: Resistance, Target: "poison"},
				{ID: "resilience", Kind: Feature, Target: "dwarven-resilience-2024"},
				{ID: "stonecunning", Kind: Feature, Target: "stonecunning-2024"},
				{ID: "stonecunning-action", Kind: Action, Target: "stonecunning-2024"},
				{ID: "stonecunning-resource", Kind: Resource, Target: "stonecunning-2024"},
			},
		},
		{
			ID: "halfling", Name: "Halfling", Kind: Species,
			Grants: append(halflingGrants(30, "2024"),
				Grant{ID: "stealthy", Kind: Feature, Target: "naturally-stealthy-2024"}),
		},
		{
			ID: "acolyte", Name: "Acolyte", Kind: Background,
			AllowedASI: []effect.Stat{effect.INT, effect.WIS, effect.CHA},
			Grants: []Grant{
				{ID: "insight", Kind: Skill, Target: "insight"},
				{ID: "religion", Kind: Skill, Target: "religion"},
				{ID: "tool", Kind: Tool, Target: "calligrapher-supplies"},
				{ID: "feat", Kind: Feat, Target: "magic-initiate-cleric"},
			},
			Choices: equipmentChoice("acolyte"),
		},
		{
			ID: "sage", Name: "Sage", Kind: Background,
			AllowedASI: []effect.Stat{effect.CON, effect.INT, effect.WIS},
			Grants: []Grant{
				{ID: "arcana", Kind: Skill, Target: "arcana"},
				{ID: "history", Kind: Skill, Target: "history"},
				{ID: "tool", Kind: Tool, Target: "calligrapher-supplies"},
				{ID: "feat", Kind: Feat, Target: "magic-initiate-wizard"},
			},
			Choices: equipmentChoice("sage"),
		},
	}
}

func equipmentChoice(background string) []ChoiceGroup {
	return []ChoiceGroup{{ID: "equipment", Count: 1, Options: []Grant{
		{ID: "package", Kind: Feature, Target: background + "-equipment-2024"},
		{ID: "gold", Kind: Feature, Target: "background-gold-50-2024"},
	}}}
}

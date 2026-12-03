package magic

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type EffectKind string

const (
	Damage       EffectKind = "damage"
	Healing      EffectKind = "healing"
	ArmorClass   EffectKind = "armor_class"
	ManualEffect EffectKind = "manual"
)

// Effect describes one preview component, not an applied game outcome.
// Quantity scales the dice count; Flat is the fixed part of the formula.
type Effect struct {
	Kind       EffectKind
	Type       string
	Sides      int
	Dice       Quantity
	Flat       int
	AddAbility bool
	RuleRef    string
}

type SpellDefinition struct {
	ID            string
	Name          string
	Level         int
	School        string
	Timing        Timing
	Range         string
	Components    string
	Classes       []string
	Attack        bool
	Save          check.Stat
	Effects       []Effect
	CastingTime   string
	Duration      string
	Concentration bool
	Ritual        bool
	Description   string
	HigherLevel   string
}

type SpellCatalog struct {
	ID      string
	Version string
	Profile ruleset.Ref
	Source  string
	License string
	Spells  []SpellDefinition
}

// StarterSpellCatalog returns fresh definitions from a small SRD subset.
// Descriptions, target eligibility and special interactions are not automated.
func StarterSpellCatalog(profile ruleset.Ref, id, version string) (SpellCatalog, error) {
	if _, err := ruleset.Resolve(profile); err != nil {
		return SpellCatalog{}, err
	}
	if id == STDSCatalogID || id == STDSCombinedCatalogID {
		if profile.Edition != ruleset.DnD2014 || id == STDSCatalogID && version != STDSCatalogVersion || id == STDSCombinedCatalogID && version != STDSCombinedCatalogVersion {
			return SpellCatalog{}, fmt.Errorf("unavailable supplemental spell catalog")
		}
		c := SpellCatalog{ID: id, Version: version, Profile: profile, Source: "https://github.com/open5e/open5e-api/tree/1253adb7e58dde6cae556c6bd3515dcb521b723e/data/v2/somanyrobots/spells-that-dont-suck", License: "CC-BY-4.0"}
		if id == STDSCombinedCatalogID {
			base, err := StarterSpellCatalog(profile, "srd-spells", "v4")
			if err != nil {
				return SpellCatalog{}, err
			}
			c.Spells = base.Spells
		}
		supplement := stdsSpellDefinitions()
		for i := range supplement {
			applySTDSEffects(&supplement[i])
		}
		c.Spells = append(c.Spells, supplement...)
		return c, nil
	}
	if id != "srd-spells" || (version != "v1" && version != "v2" && version != "v4" && !(version == "v3" && profile.Edition == ruleset.DnD2024)) {
		return SpellCatalog{}, fmt.Errorf("unknown spell catalog")
	}
	c := SpellCatalog{
		ID:      id,
		Version: version,
		Profile: profile,
		License: "CC-BY-4.0",
	}
	healDice := 1
	healSchool := "evocation"
	switch profile.Edition {
	case ruleset.DnD2014:
		c.Source = "https://media.dndbeyond.com/compendium-images/srd/5.1/SRD_CC_v5.1.pdf"
	case ruleset.DnD2024:
		c.Source = "https://media.dndbeyond.com/compendium-images/srd/5.2/SRD_CC_v5.2.1.pdf"
		healDice = 2
		healSchool = "abjuration"
	default:
		return SpellCatalog{}, ruleset.ErrUnavailable
	}
	c.Spells = []SpellDefinition{
		{
			ID: "fire-bolt", Name: "Fire Bolt", School: "evocation", Timing: Action,
			Range: "120 ft", Components: "VS", Classes: []string{"sorcerer", "wizard"}, Attack: true,
			Effects: []Effect{{Kind: Damage, Type: "fire", Sides: 10, Dice: Quantity{Base: 1, At5: 1, At11: 1, At17: 1}}},
		},
		{
			ID: "burning-hands", Name: "Burning Hands", Level: 1, School: "evocation", Timing: Action,
			Range: "self (15 ft cone)", Components: "VS", Classes: []string{"sorcerer", "wizard"}, Save: check.DEX,
			Effects: []Effect{{Kind: Damage, Type: "fire", Sides: 6, Dice: Quantity{Base: 3, PerSlot: 1}, RuleRef: "half-on-success"}},
		},
		{
			ID: "cure-wounds", Name: "Cure Wounds", Level: 1, School: healSchool, Timing: Action,
			Range: "touch", Components: "VS", Classes: []string{"bard", "cleric", "druid", "paladin", "ranger"},
			Effects: []Effect{{Kind: Healing, Sides: 8, Dice: Quantity{Base: healDice, PerSlot: healDice}, AddAbility: true, RuleRef: "cure-wounds-target-eligibility"}},
		},
		{
			ID: "shield", Name: "Shield", Level: 1, School: "abjuration", Timing: Reaction,
			Range: "self", Components: "VS", Classes: []string{"sorcerer", "wizard"},
			Effects: []Effect{{Kind: ArmorClass, Flat: 5, RuleRef: "shield-trigger-duration-and-immunity"}},
		},
	}
	if version == "v2" || version == "v3" || version == "v4" {
		c.Spells = append(c.Spells, starterSpellV2(profile.Edition)...)
	}
	if version == "v3" || version == "v4" && profile.Edition == ruleset.DnD2024 {
		c.Spells = append(c.Spells, starterSpellV3()...)
	}
	if version == "v4" {
		c.Spells = fullSpellCatalog(profile.Edition, c.Spells)
	}
	return c, nil
}

func (c SpellCatalog) lookup(id string) (SpellDefinition, error) {
	for _, d := range c.Spells {
		if d.ID == id {
			// Return independent slices even when the caller uses a mutable catalog.
			d.Classes = slices.Clone(d.Classes)
			d.Effects = slices.Clone(d.Effects)
			return d, nil
		}
	}
	return SpellDefinition{}, fmt.Errorf("unknown spell: %q", id)
}

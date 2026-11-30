package magic

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// starterSpellV2 extends the frozen v1 definitions with SRD choices sufficient
// for the ordinary wizard book through class level two. Rule references mark
// manual resolution, not automated target, duration or concentration effects.
func starterSpellV2(edition ruleset.EditionID) []SpellDefinition {
	acidSchool := "conjuration"
	acidTargets := "acid-splash-adjacent-targets-2014"
	shockRule := "shocking-grasp-metal-armor-and-reactions-2014"
	detectClasses := []string{"bard", "cleric", "druid", "paladin", "ranger", "sorcerer", "wizard"}
	if edition == ruleset.DnD2024 {
		acidSchool = "evocation"
		acidTargets = "acid-splash-sphere-2024"
		shockRule = "shocking-grasp-opportunity-attacks-2024"
		detectClasses = append(detectClasses, "warlock")
	}
	scale := Quantity{Base: 1, At5: 1, At11: 1, At17: 1}
	return []SpellDefinition{
		{
			ID: "acid-splash", Name: "Acid Splash", School: acidSchool, Timing: Action,
			Range: "60 ft", Components: "VS", Classes: []string{"sorcerer", "wizard"}, Save: check.DEX,
			Effects: []Effect{{Kind: Damage, Type: "acid", Sides: 6, Dice: scale, RuleRef: acidTargets}},
		},
		{
			ID: "ray-of-frost", Name: "Ray of Frost", School: "evocation", Timing: Action,
			Range: "60 ft", Components: "VS", Classes: []string{"sorcerer", "wizard"}, Attack: true,
			Effects: []Effect{{Kind: Damage, Type: "cold", Sides: 8, Dice: scale, RuleRef: "ray-of-frost-speed-reduction"}},
		},
		{
			ID: "shocking-grasp", Name: "Shocking Grasp", School: "evocation", Timing: Action,
			Range: "touch", Components: "VS", Classes: []string{"sorcerer", "wizard"}, Attack: true,
			Effects: []Effect{{Kind: Damage, Type: "lightning", Sides: 8, Dice: scale, RuleRef: shockRule}},
		},
		{
			ID: "mage-hand", Name: "Mage Hand", School: "conjuration", Timing: Action,
			Range: "30 ft", Components: "VS", Classes: []string{"bard", "sorcerer", "warlock", "wizard"},
			Effects: []Effect{{Kind: ManualEffect, RuleRef: "mage-hand-manipulation-and-duration"}},
		},
		{
			ID: "thunderwave", Name: "Thunderwave", Level: 1, School: "evocation", Timing: Action,
			Range: "self (15 ft cube)", Components: "VS", Classes: []string{"bard", "druid", "sorcerer", "wizard"}, Save: check.CON,
			Effects: []Effect{{Kind: Damage, Type: "thunder", Sides: 8, Dice: Quantity{Base: 2, PerSlot: 1}, RuleRef: "thunderwave-half-on-success-and-push"}},
		},
		{
			ID: "magic-missile", Name: "Magic Missile", Level: 1, School: "evocation", Timing: Action,
			Range: "120 ft", Components: "VS", Classes: []string{"sorcerer", "wizard"},
			Effects: []Effect{{Kind: ManualEffect, RuleRef: "magic-missile-darts-targets-and-scaling"}},
		},
		{
			ID: "mage-armor", Name: "Mage Armor", Level: 1, School: "abjuration", Timing: Action,
			Range: "touch", Components: "VSM", Classes: []string{"sorcerer", "wizard"},
			Effects: []Effect{{Kind: ManualEffect, RuleRef: "mage-armor-base-ac-eligibility-and-duration"}},
		},
		{
			ID: "detect-magic", Name: "Detect Magic", Level: 1, School: "divination", Timing: Action,
			Range: "self", Components: "VS", Classes: detectClasses,
			Effects: []Effect{{Kind: ManualEffect, RuleRef: "detect-magic-concentration-senses-and-ritual"}},
		},
		{
			ID: "charm-person", Name: "Charm Person", Level: 1, School: "enchantment", Timing: Action,
			Range: "30 ft", Components: "VS", Classes: []string{"bard", "druid", "sorcerer", "warlock", "wizard"}, Save: check.WIS,
			Effects: []Effect{{Kind: ManualEffect, RuleRef: "charm-person-eligibility-save-and-duration"}},
		},
		{
			ID: "feather-fall", Name: "Feather Fall", Level: 1, School: "transmutation", Timing: Reaction,
			Range: "60 ft", Components: "VM", Classes: []string{"bard", "sorcerer", "wizard"},
			Effects: []Effect{{Kind: ManualEffect, RuleRef: "feather-fall-trigger-targets-and-duration"}},
		},
	}
}

package magic

import "github.com/Abbygree11/Hero-Builder/internal/rules/check"

// v3 extends the 2024 catalog without changing the existing v1/v2 spell
// definitions. Concentration, target selection and manual effects are explicit.
func starterSpellV3() []SpellDefinition {
	return []SpellDefinition{
		{
			ID: "sacred-flame", Name: "Sacred Flame", School: "evocation", Timing: Action,
			Range: "60 ft", Components: "VS", Classes: []string{"cleric"}, Save: check.DEX,
			Effects: []Effect{{Kind: Damage, Type: "radiant", Sides: 8, Dice: Quantity{Base: 1, At5: 1, At11: 1, At17: 1}, RuleRef: "sacred-flame-cover-and-save"}},
		},
		{
			ID: "guidance", Name: "Guidance", School: "divination", Timing: Action,
			Range: "touch", Components: "VS", Classes: []string{"cleric", "druid"},
			Effects: []Effect{{Kind: ManualEffect, RuleRef: "guidance-chosen-skill-concentration-2024"}},
		},
		{
			ID: "thaumaturgy", Name: "Thaumaturgy", School: "transmutation", Timing: Action,
			Range: "30 ft", Components: "V", Classes: []string{"cleric"},
			Effects: []Effect{{Kind: ManualEffect, RuleRef: "thaumaturgy-effects-and-duration-2024"}},
		},
		{
			ID: "bless", Name: "Bless", Level: 1, School: "enchantment", Timing: Action,
			Range: "30 ft", Components: "VSM", Classes: []string{"cleric", "paladin"},
			Effects: []Effect{{Kind: ManualEffect, RuleRef: "bless-d4-targets-concentration-and-scaling"}},
		},
	}
}

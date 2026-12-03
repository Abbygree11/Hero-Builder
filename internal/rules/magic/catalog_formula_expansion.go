package magic

import "github.com/Abbygree11/Hero-Builder/internal/ruleset"

// expandedSpellEffects provides personal-sheet roll previews, not automatic
// target resolution. Sources: SRD 5.1 and SRD 5.2.1 (CC BY 4.0).
func expandedSpellEffects(edition ruleset.EditionID, id string) []Effect {
	modern := edition == ruleset.DnD2024
	cantrip := func(kind string, sides int, note string) []Effect {
		return []Effect{{Kind: Damage, Type: kind, Sides: sides, Dice: Quantity{Base: 1, At5: 1, At11: 1, At17: 1}, RuleRef: note}}
	}
	slot := func(kind string, sides, base int, note string) []Effect {
		return []Effect{{Kind: Damage, Type: kind, Sides: sides, Dice: Quantity{Base: base, PerSlot: 1}, RuleRef: note}}
	}
	switch id {
	case "chill-touch":
		if modern {
			return cantrip("necrotic", 10, "target-healing-restriction-manual")
		}
		return cantrip("necrotic", 8, "target-healing-and-undead-effects-manual")
	case "poison-spray":
		return cantrip("poison", 12, "")
	case "vicious-mockery":
		if modern {
			return cantrip("psychic", 6, "target-attack-disadvantage-manual")
		}
		return cantrip("psychic", 4, "target-attack-disadvantage-manual")
	case "produce-flame":
		if !modern {
			return cantrip("fire", 8, "light-and-flame-manual")
		}
	case "sacred-flame":
		return cantrip("radiant", 8, "cover-rule-manual")
	case "starry-wisp":
		if modern {
			return cantrip("radiant", 8, "target-light-and-invisibility-manual")
		}
	case "guiding-bolt":
		return slot("radiant", 6, 4, "target-attack-advantage-manual")
	case "shatter":
		return slot("thunder", 8, 3, "half-on-success")
	case "fireball":
		return slot("fire", 6, 8, "half-on-success")
	case "lightning-bolt":
		return slot("lightning", 6, 8, "half-on-success")
	case "blight":
		return slot("necrotic", 8, 8, "half-on-success")
	case "cone-of-cold":
		return slot("cold", 8, 8, "half-on-success")
	case "inflict-wounds":
		if modern {
			return slot("necrotic", 10, 2, "half-on-success")
		}
		return slot("necrotic", 10, 3, "")
	case "dissonant-whispers":
		if modern {
			return slot("psychic", 6, 3, "half-on-success")
		}
	}
	return nil
}

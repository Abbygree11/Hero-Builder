package character

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Class alternatives are mutually exclusive base calculations. The order of
// the class history matters in 2014: Unarmored Defense is acquired only once.
func starterCatalogACBases(p progression.Result) []armor.Base {
	var out []armor.Base
	legacy := p.Profile.Edition == ruleset.DnD2014
	defenseAcquired := false
	for _, c := range p.Classes {
		if c.Level < 1 {
			continue
		}
		b := armor.Base{Requirement: armor.NoArmor}
		switch c.ClassID {
		case "barbarian", "monk":
			if legacy && defenseAcquired {
				continue
			}
			defenseAcquired = true
			b.ID = "class:" + c.ClassID + ":unarmored-defense"
			stat := armor.CON
			if c.ClassID == "monk" {
				stat, b.NoShield = armor.WIS, true
			}
			b.Formula = armor.Formula{Base: 10, Terms: []armor.Term{{Stat: armor.DEX}, {Stat: stat}}}
		case "sorcerer":
			b.ID = "subclass:sorcerer:draconic-resilience"
			if legacy && c.SubclassID == "draconic-bloodline" {
				b.Formula = armor.Formula{Base: 13, Terms: []armor.Term{{Stat: armor.DEX}}}
			} else if !legacy && c.Level >= 3 && c.SubclassID == "draconic-sorcery" {
				b.Formula = armor.Formula{Base: 10, Terms: []armor.Term{{Stat: armor.DEX}, {Stat: armor.CHA}}}
			} else {
				continue
			}
		default:
			continue
		}
		out = append(out, b)
	}
	return out
}

// Until the sheet exposes a base-formula selector, use the highest eligible
// base. A shield contributes separately; a monk base forbids the shield even
// when a different class has granted shield training. No bases are stacked.
func starterBestUnarmoredBase(scores ability.Scores, shield bool, bases []armor.Base) (string, error) {
	selected := "equipment:unarmored"
	best, err := armor.Unarmored().Evaluate(scores, ability.Standard)
	if err != nil {
		return "", err
	}
	for _, base := range bases {
		if base.Requirement != armor.NoArmor || shield && base.NoShield {
			continue
		}
		value, err := base.Formula.Evaluate(scores, ability.Standard)
		if err != nil {
			return "", err
		}
		if value > best {
			selected, best = base.ID, value
		}
	}
	return selected, nil
}

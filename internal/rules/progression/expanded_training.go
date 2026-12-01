package progression

import "github.com/Abbygree11/Hero-Builder/internal/ruleset"

// First-class and multiclass entry grants are intentionally different.
// Chosen tools/skills and special class-order training remain manual.
func expandedTraining(p ruleset.Ref, id string, first bool) []TrainingGrant {
	modern := p.Edition == ruleset.DnD2024
	var out []TrainingGrant
	add := func(kind TrainingKind, targets ...string) {
		for _, target := range targets {
			out = append(out, TrainingGrant{ClassID: id, Kind: kind, Target: target})
		}
	}
	switch id {
	case "barbarian":
		add(WeaponGroup, "simple", "martial")
		add(ArmorTraining, "shield")
		if first {
			add(ArmorTraining, "light", "medium")
		}
	case "bard", "rogue":
		add(ArmorTraining, "light")
		if first || id == "rogue" && !modern {
			add(WeaponGroup, "simple")
			if id == "rogue" && modern {
				add(WeaponProperty, "finesse", "light")
			} else if !modern {
				add(SpecificWeapon, "hand-crossbow", "longsword", "rapier", "shortsword")
			}
		}
	case "cleric":
		add(ArmorTraining, "light", "medium", "shield")
		if first {
			add(WeaponGroup, "simple")
		}
	case "druid":
		add(ArmorTraining, "light", "shield")
		if !modern {
			add(ArmorTraining, "medium")
		}
		if first {
			if modern {
				add(WeaponGroup, "simple")
			} else {
				add(SpecificWeapon, "club", "dagger", "dart", "javelin", "mace", "quarterstaff", "scimitar", "sickle", "sling", "spear")
			}
		}
	case "monk":
		if first || !modern {
			add(WeaponGroup, "simple")
			if modern {
				add(WeaponProperty, "light")
			} else {
				add(SpecificWeapon, "shortsword")
			}
		}
	case "paladin", "ranger":
		add(WeaponGroup, "martial")
		if first || !modern {
			add(WeaponGroup, "simple")
		}
		add(ArmorTraining, "light", "medium", "shield")
		if id == "paladin" && first {
			add(ArmorTraining, "heavy")
		}
	case "sorcerer":
		if first {
			if modern {
				add(WeaponGroup, "simple")
			} else {
				add(SpecificWeapon, "dagger", "dart", "sling", "quarterstaff", "light-crossbow")
			}
		}
	case "warlock":
		add(ArmorTraining, "light")
		if first || !modern {
			add(WeaponGroup, "simple")
		}
	}
	return out
}

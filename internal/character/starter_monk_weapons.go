package character

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Resolve weapon eligibility from the pinned catalog and actual equipment.
// Martial Arts does not grant the Finesse weapon property.
func starterMonkWeapon(p ProgressionPreview, w weapon.Definition, armorID, shieldID string) bool {
	if starterClassLevels(p)["monk"] < 1 || armorID != "" || shieldID != "" || w.Kind != weapon.Melee {
		return false
	}
	switch p.Progression.Profile.Edition {
	case ruleset.DnD2014:
		return w.ID == "shortsword" || string(w.Category) == "simple" && !w.Has(weapon.Heavy) && !w.Has(weapon.TwoHanded)
	case ruleset.DnD2024:
		return string(w.Category) == "simple" || string(w.Category) == "martial" && w.Has(weapon.Light)
	default:
		return false
	}
}

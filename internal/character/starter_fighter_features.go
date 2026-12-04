package character

import "github.com/Abbygree11/Hero-Builder/internal/ruleset"

// The same creature, previous miss, and next-turn deadline are external
// facts. The explicit context is accepted only from an acquired feature.
func starterStudiedAttacksAcquired(p ProgressionPreview) bool {
	return p.Progression.Profile.Edition == ruleset.DnD2024 && starterClassLevels(p)["fighter"] >= 13
}

func starterUnarmedCriticalThreshold(p ProgressionPreview, unarmed bool) int {
	if unarmed && p.Progression.Profile.Edition == ruleset.DnD2024 {
		if starterCatalogSubclass(p, "fighter", "champion", 15) {
			return 18
		}
		if starterCatalogSubclass(p, "fighter", "champion", 3) {
			return 19
		}
	}
	return 20
}

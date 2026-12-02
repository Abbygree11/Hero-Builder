package character

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Resolve passives from the acquired class level and current effective scores.
// No persistent duplicate aura or resource is introduced.
func starterPaladinAuraActive(p ProgressionPreview, s *StarterState, level int) bool {
	if starterClassLevels(p)["paladin"] < level {
		return false
	}
	if p.Progression.Profile.Edition == ruleset.DnD2024 {
		return !starterHasCondition(s, "incapacitated")
	}
	return !starterHasCondition(s, "unconscious")
}

func starterCatalogCheck(p ProgressionPreview, s *StarterState, q check.Request, r check.Result) check.Result {
	if q.Kind != check.SavingThrow || !starterPaladinAuraActive(p, s, 6) {
		return r
	}
	mod, err := ability.Modifier(p.Snapshot.Abilities.Scores.CHA)
	if err != nil {
		return r
	}
	bonus := int64(max(1, mod))
	r.Contributions = append(r.Contributions, check.Contribution{ID: "class:paladin:aura-of-protection", Name: "Aura of Protection", Value: bonus})
	r.Total += bonus
	return r
}

func starterCatalogConditionImmune(p ProgressionPreview, s *StarterState, id string) bool {
	return id == "frightened" && starterPaladinAuraActive(p, s, 10)
}

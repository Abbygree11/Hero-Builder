package progression

import (
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// advancementFeat defines choices whose acquisition can be expressed by
// the existing level-up contract. Additional choice-bearing feats need
// explicit selections rather than being silently granted.
type advancementFeat struct {
	ID         string
	Name       string
	MinimumSTR int
	HPPerLevel int
}

func advancementFeats(profile ruleset.Ref) []advancementFeat {
	switch profile.Edition {
	case ruleset.DnD2014:
		return []advancementFeat{{ID: "grappler", Name: "Grappler", MinimumSTR: 13}}
	case ruleset.DnD2024:
		return []advancementFeat{
			{ID: "tough", Name: "Tough", HPPerLevel: 2},
			{ID: "alert", Name: "Alert"},
			{ID: "savage-attacker", Name: "Savage Attacker"},
		}
	default:
		return nil
	}
}

func availableAdvancementFeats(profile ruleset.Ref, scores ability.Scores, acquired []string) []advancementFeat {
	var out []advancementFeat
	for _, feat := range advancementFeats(profile) {
		if scores.STR >= feat.MinimumSTR && !slices.Contains(acquired, feat.ID) {
			out = append(out, feat)
		}
	}
	return out
}

func findAdvancementFeat(profile ruleset.Ref, scores ability.Scores, acquired []string, id string) (advancementFeat, bool) {
	for _, feat := range availableAdvancementFeats(profile, scores, acquired) {
		if feat.ID == id {
			return feat, true
		}
	}
	return advancementFeat{}, false
}

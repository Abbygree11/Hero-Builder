package progression

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// advancementFeat defines choices whose acquisition can be expressed by
// the existing level-up contract. Additional choice-bearing feats need
// explicit selections rather than being silently granted.
type advancementFeat struct {
	ID         string
	Name       string
	MinimumSTR int
	OrDEX      bool
	HPPerLevel int
	Increase   []effect.Stat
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
			{ID: "grappler", Name: "Grappler", MinimumSTR: 13, OrDEX: true, Increase: []effect.Stat{effect.STR, effect.DEX}},
		}
	default:
		return nil
	}
}

func availableAdvancementFeats(profile ruleset.Ref, scores ability.Scores, acquired []string) []advancementFeat {
	var out []advancementFeat
	for _, feat := range advancementFeats(profile) {
		if (scores.STR >= feat.MinimumSTR || feat.OrDEX && scores.DEX >= feat.MinimumSTR) && !slices.Contains(acquired, feat.ID) {
			if len(feat.Increase) != 0 {
				feat.Increase = featIncreaseOptions(scores, feat)
				if len(feat.Increase) == 0 {
					continue
				}
			}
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

func featIncreaseOptions(scores ability.Scores, feat advancementFeat) []effect.Stat {
	var out []effect.Stat
	for _, stat := range feat.Increase {
		v := score(&scores, stat)
		if v != nil && *v < 20 {
			out = append(out, stat)
		}
	}
	return out
}

func featIncreaseSource(feat advancementFeat, increases []Increase, level int) (effect.Source, error) {
	src := effect.Source{ID: "progression:feat:" + feat.ID, Name: feat.Name, Kind: effect.Feat}
	if len(feat.Increase) == 0 && len(increases) == 0 {
		return src, nil
	}
	if len(increases) != 1 || increases[0].Amount != 1 || !slices.Contains(feat.Increase, increases[0].Stat) {
		return effect.Source{}, fmt.Errorf("invalid feat ability increase")
	}
	cap := 20
	src.Effects = []effect.AbilityEffect{{ID: "ability", Stat: increases[0].Stat, Amount: 1, Cap: &cap, Priority: level}}
	return src, nil
}

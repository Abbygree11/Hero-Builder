package progression

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// advancementFeat defines choices whose acquisition can be expressed by
// the existing level-up contract. Additional choice-bearing feats need
// explicit selections rather than being silently granted.
type advancementFeat struct {
	ID           string
	Name         string
	MinimumSTR   int
	OrDEX        bool
	HPPerLevel   int
	Increase     []effect.Stat
	MinLevel     int
	Cap          int
	Spellcasting bool
}

func advancementFeats(profile ruleset.Ref) []advancementFeat {
	switch profile.Edition {
	case ruleset.DnD2014:
		return []advancementFeat{{ID: "grappler", Name: "Grappler", MinimumSTR: 13}}
	case ruleset.DnD2024:
		all := []effect.Stat{effect.STR, effect.DEX, effect.CON, effect.INT, effect.WIS, effect.CHA}
		return []advancementFeat{
			{ID: "tough", Name: "Tough", HPPerLevel: 2},
			{ID: "alert", Name: "Alert"},
			{ID: "savage-attacker", Name: "Savage Attacker"},
			{ID: "skilled", Name: "Skilled"},
			{ID: "magic-initiate-cleric", Name: "Magic Initiate (Cleric)"},
			{ID: "magic-initiate-druid", Name: "Magic Initiate (Druid)"},
			{ID: "magic-initiate-wizard", Name: "Magic Initiate (Wizard)"},
			{ID: "grappler", Name: "Grappler", MinimumSTR: 13, OrDEX: true, Increase: []effect.Stat{effect.STR, effect.DEX}},
			{ID: "boon-of-combat-prowess", Name: "Boon of Combat Prowess", MinLevel: 19, Cap: 30, Increase: all},
			{ID: "boon-of-dimensional-travel", Name: "Boon of Dimensional Travel", MinLevel: 19, Cap: 30, Increase: all},
			{ID: "boon-of-fate", Name: "Boon of Fate", MinLevel: 19, Cap: 30, Increase: all},
			{ID: "boon-of-irresistible-offense", Name: "Boon of Irresistible Offense", MinLevel: 19, Cap: 30, Increase: []effect.Stat{effect.STR, effect.DEX}},
			{ID: "boon-of-the-night-spirit", Name: "Boon of the Night Spirit", MinLevel: 19, Cap: 30, Increase: all},
			{ID: "boon-of-spell-recall", Name: "Boon of Spell Recall", MinLevel: 19, Cap: 30, Increase: []effect.Stat{effect.INT, effect.WIS, effect.CHA}, Spellcasting: true},
			{ID: "boon-of-truesight", Name: "Boon of Truesight", MinLevel: 19, Cap: 30, Increase: all},
		}
	default:
		return nil
	}
}

func availableAdvancementFeats(profile ruleset.Ref, scores ability.Scores, acquired []string, level int, classes []magic.ClassLevel) []advancementFeat {
	var out []advancementFeat
	for _, feat := range advancementFeats(profile) {
		if level < feat.MinLevel || feat.Spellcasting && !featHasSpellcasting(classes) {
			continue
		}
		if (scores.STR >= feat.MinimumSTR || feat.OrDEX && scores.DEX >= feat.MinimumSTR) && (!slices.Contains(acquired, feat.ID) || feat.ID == "skilled") {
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

func findAdvancementFeat(profile ruleset.Ref, scores ability.Scores, acquired []string, level int, classes []magic.ClassLevel, id string) (advancementFeat, bool) {
	for _, feat := range availableAdvancementFeats(profile, scores, acquired, level, classes) {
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
		if v != nil && *v < featScoreCap(feat) {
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
	cap := featScoreCap(feat)
	src.Effects = []effect.AbilityEffect{{ID: "ability", Stat: increases[0].Stat, Amount: 1, Cap: &cap, Priority: level}}
	return src, nil
}

func featScoreCap(feat advancementFeat) int {
	if feat.Cap > 0 {
		return feat.Cap
	}
	return 20
}

func featHasSpellcasting(classes []magic.ClassLevel) bool {
	for _, c := range classes {
		switch c.ClassID {
		case "bard", "cleric", "druid", "paladin", "ranger", "sorcerer", "wizard":
			return true
		}
		if c.SubclassID == "eldritch-knight" || c.SubclassID == "arcane-trickster" {
			return true
		}
	}
	return false
}

func magicInitiateList(id string) string {
	switch id {
	case "magic-initiate-cleric":
		return "cleric"
	case "magic-initiate-druid":
		return "druid"
	case "magic-initiate-wizard":
		return "wizard"
	}
	return ""
}

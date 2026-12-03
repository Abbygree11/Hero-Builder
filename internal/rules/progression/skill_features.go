package progression

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func ExpertiseCount(profile ruleset.Ref, classID string, level int) int {
	switch classID {
	case "rogue":
		if level == 1 || level == 6 {
			return 2
		}
	case "bard":
		if profile.Edition == ruleset.DnD2014 && (level == 3 || level == 10) ||
			profile.Edition == ruleset.DnD2024 && (level == 2 || level == 9) {
			return 2
		}
	case "ranger":
		if profile.Edition == ruleset.DnD2024 {
			if level == 2 {
				return 1
			}
			if level == 9 {
				return 2
			}
		}
	}
	return 0
}

func AdditionalSkillChoices(profile ruleset.Ref, classID, subclassID string, classLevel, characterLevel int) ([]check.Skill, int, error) {
	count := 0
	if classLevel == 1 && characterLevel > 1 {
		switch classID {
		case "bard", "ranger", "rogue":
			count = 1
		}
	}
	if profile.Edition == ruleset.DnD2024 && classID == "barbarian" && classLevel == 3 {
		count = 1
	}
	if classID == "bard" && subclassID == "lore" && classLevel == 3 {
		count = 3
	}
	if count == 0 {
		return nil, 0, nil
	}
	options, err := StarterSkillOptions(profile, classID)
	return options, count, err
}

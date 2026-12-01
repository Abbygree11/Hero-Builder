package progression

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// StarterSkillOptions describes only the initial class's skill choice.
// It does not grant skills again on multiclass entry or resolve replacements.
func StarterSkillOptions(profile ruleset.Ref, firstClass string) ([]check.Skill, error) {
	if _, err := StarterClasses(profile, "srd-progression", "v1"); err != nil {
		return nil, err
	}
	var out []check.Skill
	switch firstClass {
	case "fighter":
		out = []check.Skill{check.Acrobatics, check.AnimalHandling, check.Athletics, check.History, check.Insight, check.Intimidation, check.Perception, check.Survival}
		if profile.Edition == ruleset.DnD2024 {
			out = append(out, check.Persuasion)
		}
	case "wizard":
		out = []check.Skill{check.Arcana, check.History, check.Insight, check.Investigation, check.Medicine, check.Religion}
		if profile.Edition == ruleset.DnD2024 {
			out = append(out, check.Nature)
		}
	default:
		out = expandedSkillOptions(profile, firstClass)
		if out == nil {
			return nil, fmt.Errorf("unsupported initial class")
		}
	}
	return out, nil
}

// ValidateStarterSkills permits an unfinished draft but rejects invalid choices.
// The returned number is the remaining required choices, not profile readiness.
func ValidateStarterSkills(profile ruleset.Ref, firstClass string, chosen []check.Skill) (int, error) {
	options, err := StarterSkillOptions(profile, firstClass)
	if err != nil {
		return 0, err
	}
	count := initialSkillCount(firstClass)
	if len(chosen) > count {
		return 0, fmt.Errorf("too many initial class skills")
	}
	seen := map[check.Skill]bool{}
	for _, skill := range chosen {
		if seen[skill] || !slices.Contains(options, skill) {
			return 0, fmt.Errorf("invalid or duplicate initial class skill: %s", skill)
		}
		seen[skill] = true
	}
	return count - len(chosen), nil
}

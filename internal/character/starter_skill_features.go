package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
)

func starterTrainedSkills(o origin.Result, skills []check.Skill) []check.Skill {
	out := slices.Clone(skills)
	for _, e := range o.Entitlements {
		if e.Grant.Kind == origin.Skill && !slices.Contains(out, check.Skill(e.Grant.Target)) {
			out = append(out, check.Skill(e.Grant.Target))
		}
	}
	slices.Sort(out)
	return out
}

type starterSkillFeatures struct {
	ClassSkills      []check.Skill
	Expertise        []check.Skill
	MissingSkills    int
	MissingExpertise int
}

// Replay choices in acquisition order, without retroactive or duplicate grants.
func resolveStarterSkillFeatures(o origin.Result, s progression.Selection, initial []check.Skill) (starterSkillFeatures, error) {
	out := starterSkillFeatures{ClassSkills: slices.Clone(initial)}
	trained := starterTrainedSkills(o, initial)
	levels := map[string]int{}
	subclasses := map[string]string{}
	for i, step := range s.Steps {
		levels[step.ClassID]++
		level := levels[step.ClassID]
		if step.SubclassID != "" {
			subclasses[step.ClassID] = step.SubclassID
		}
		options, count, err := progression.AdditionalSkillChoices(s.Profile, step.ClassID, subclasses[step.ClassID], level, i+1)
		if err != nil {
			return starterSkillFeatures{}, err
		}
		if len(step.SkillGrants) > count {
			return starterSkillFeatures{}, fmt.Errorf("too many additional skill choices")
		}
		out.MissingSkills += count - len(step.SkillGrants)
		for _, skill := range step.SkillGrants {
			if !slices.Contains(options, skill) || slices.Contains(trained, skill) {
				return starterSkillFeatures{}, fmt.Errorf("invalid or duplicate acquired skill: %s", skill)
			}
			trained = append(trained, skill)
			out.ClassSkills = append(out.ClassSkills, skill)
		}
		count = progression.ExpertiseCount(s.Profile, step.ClassID, level)
		if len(step.Expertise) > count {
			return starterSkillFeatures{}, fmt.Errorf("too many expertise choices")
		}
		out.MissingExpertise += count - len(step.Expertise)
		picks := slices.Clone(step.Expertise)
		if step.Scholar != "" {
			picks = append(picks, step.Scholar)
		}
		for _, skill := range picks {
			if !slices.Contains(trained, skill) || slices.Contains(out.Expertise, skill) {
				return starterSkillFeatures{}, fmt.Errorf("expertise requires acquired, non-expert skill: %s", skill)
			}
			out.Expertise = append(out.Expertise, skill)
		}
	}
	return out, nil
}

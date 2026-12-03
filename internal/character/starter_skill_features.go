package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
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
	FeatTools        []string
	ClassTools       []progression.TrainingGrant
	MissingTools     int
	Expertise        []check.Skill
	ExpertTools      []string
	MissingSkills    int
	MissingExpertise int
}

// Replay choices in acquisition order, without retroactive or duplicate grants.
func resolveStarterSkillFeatures(o origin.Result, s progression.Selection, initial []check.Skill, originTraining ...string) (starterSkillFeatures, error) {
	out := starterSkillFeatures{ClassSkills: slices.Clone(initial)}
	trained := starterTrainedSkills(o, initial)
	tools := starterOriginToolIDs(o)
	applyTraining := func(picks []string) error {
		for _, id := range picks {
			kind, target, ok := strings.Cut(id, ":")
			if !ok {
				return fmt.Errorf("invalid feat proficiency")
			}
			switch kind {
			case "skill":
				skill := check.Skill(target)
				if _, err := check.DefaultStat(skill); err != nil || slices.Contains(trained, skill) {
					return fmt.Errorf("invalid or duplicate feat skill")
				}
				trained = append(trained, skill)
				out.ClassSkills = append(out.ClassSkills, skill)
			case "tool":
				if !starterSkilledTool(target) || slices.Contains(tools, target) {
					return fmt.Errorf("invalid or duplicate feat tool")
				}
				tools = append(tools, target)
				out.FeatTools = append(out.FeatTools, target)
			default:
				return fmt.Errorf("unsupported feat proficiency")
			}
		}
		return nil
	}
	originCount := 0
	if s.Profile.Edition == ruleset.DnD2024 {
		for _, e := range o.Entitlements {
			if e.Grant.Kind == origin.Feat && e.Grant.Target == "skilled" {
				originCount += 3
			}
		}
	}
	if len(originTraining) > originCount {
		return starterSkillFeatures{}, fmt.Errorf("invalid origin feat training")
	}
	addClassTools := func(classID string, first bool) {
		for _, id := range progression.FixedClassTools(s.Profile, classID, first) {
			if !slices.Contains(tools, id) {
				tools = append(tools, id)
			}
		}
	}
	applyClassChoices := func(step progression.Step, first bool, classLevel int) error {
		options, count, err := starterClassToolOptions(s.Profile, step.ClassID, first, classLevel)
		if err != nil {
			return err
		}
		if len(step.ToolGrants) > count {
			return fmt.Errorf("too many class tool choices")
		}
		out.MissingTools += count - len(step.ToolGrants)
		var chosen []string
		for _, id := range step.ToolGrants {
			if !slices.Contains(options, id) || slices.Contains(chosen, id) {
				return fmt.Errorf("invalid or duplicate class tool choice: %s", id)
			}
			chosen = append(chosen, id)
			if !slices.Contains(tools, id) {
				tools = append(tools, id)
			}
			out.ClassTools = append(out.ClassTools, progression.TrainingGrant{ClassID: step.ClassID, Kind: "tool", Target: id})
		}
		return nil
	}
	if len(s.Steps) != 0 {
		addClassTools(s.Steps[0].ClassID, true)
		if err := applyClassChoices(s.Steps[0], true, 1); err != nil {
			return starterSkillFeatures{}, err
		}
	}
	if err := applyTraining(originTraining); err != nil {
		return starterSkillFeatures{}, err
	}
	out.MissingSkills += originCount - len(originTraining)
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
		if level == 1 {
			addClassTools(step.ClassID, i == 0)
		}
		if i > 0 {
			if err := applyClassChoices(step, false, level); err != nil {
				return starterSkillFeatures{}, err
			}
		}
		if step.FeatID == "skilled" {
			if s.Profile.Edition != ruleset.DnD2024 || len(step.FeatTraining) != 3 {
				return starterSkillFeatures{}, fmt.Errorf("Skilled requires three proficiencies")
			}
			if err := applyTraining(step.FeatTraining); err != nil {
				return starterSkillFeatures{}, err
			}
		} else if len(step.FeatTraining) != 0 {
			return starterSkillFeatures{}, fmt.Errorf("unexpected feat training")
		}
		count = progression.ExpertiseCount(s.Profile, step.ClassID, level)
		if len(step.Expertise)+len(step.ToolExpertise) > count {
			return starterSkillFeatures{}, fmt.Errorf("too many expertise choices")
		}
		for _, id := range step.ToolExpertise {
			if s.Profile.Edition != ruleset.DnD2014 || step.ClassID != "rogue" || id != "thieves-tools" || !slices.Contains(tools, id) || slices.Contains(out.ExpertTools, id) {
				return starterSkillFeatures{}, fmt.Errorf("invalid or duplicate tool expertise: %s", id)
			}
			out.ExpertTools = append(out.ExpertTools, id)
		}
		out.MissingExpertise += count - len(step.Expertise) - len(step.ToolExpertise)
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

// Tool proficiencies use the existing edition-specific equipment catalog IDs.
func starterSkilledTool(id string) bool {
	for _, row := range gear2024.rows {
		if row.ID == id && row.Kind == inventory.Tool && !row.Family {
			return true
		}
	}
	return false
}

func starterOriginToolIDs(o origin.Result) []string {
	var out []string
	aliases := map[string]string{
		"smith-tools": "smiths-tools", "brewer-supplies": "brewers-supplies",
		"mason-tools": "masons-tools", "calligrapher-supplies": "calligraphers-supplies",
		"tinker-tools": "tinkers-tools",
	}
	for _, e := range o.Entitlements {
		if e.Grant.Kind == origin.Tool {
			id := e.Grant.Target
			if canonical := aliases[id]; canonical != "" {
				id = canonical
			}
			out = append(out, id)
		}
	}
	return out
}

func starterSkilledOptions(o origin.Result, trained []check.Skill, tools []string) []string {
	var out []string
	if o.Profile.Edition != ruleset.DnD2024 {
		return out
	}
	skills, _ := progression.StarterSkillOptions(o.Profile, "bard")
	for _, id := range skills {
		if !slices.Contains(trained, id) {
			out = append(out, "skill:"+string(id))
		}
	}
	owned := append(starterOriginToolIDs(o), tools...)
	for _, row := range gear2024.rows {
		if row.Kind == inventory.Tool && !row.Family && !slices.Contains(owned, row.ID) {
			out = append(out, "tool:"+row.ID)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

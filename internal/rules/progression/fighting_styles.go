package progression

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// FightingStyleDefinition is local to a profile's starter progression
// catalog. AutomaticAC marks the implemented equipment-dependent projection;
// other effects remain explicit rule references pending attack integration.
type FightingStyleDefinition struct {
	ID          string
	RuleRef     string
	AutomaticAC bool
}

type FightingStyleState struct {
	Primary       string
	Champion      string
	MissingLevels []int
}

func StarterFightingStyles(profile ruleset.Ref) ([]FightingStyleDefinition, error) {
	if _, err := StarterClasses(profile, "srd-progression", "v1"); err != nil {
		return nil, err
	}
	switch profile.Edition {
	case ruleset.DnD2014:
		return []FightingStyleDefinition{
			{ID: "archery", RuleRef: "archery-2014"},
			{ID: "defense", RuleRef: "defense-2014", AutomaticAC: true},
			{ID: "dueling", RuleRef: "dueling-2014"},
			{ID: "great-weapon-fighting", RuleRef: "great-weapon-reroll-once-2014"},
			{ID: "protection", RuleRef: "protection-reaction-2014"},
			{ID: "two-weapon-fighting", RuleRef: "two-weapon-fighting-2014"},
		}, nil
	case ruleset.DnD2024:
		return []FightingStyleDefinition{
			{ID: "archery", RuleRef: "archery-2024"},
			{ID: "defense", RuleRef: "defense-2024", AutomaticAC: true},
			{ID: "great-weapon-fighting", RuleRef: "great-weapon-minimum-three-2024"},
			{ID: "two-weapon-fighting", RuleRef: "light-extra-attack-2024"},
		}, nil
	default:
		return nil, ruleset.ErrUnavailable
	}
}

func (s FightingStyleState) Has(id string) bool {
	return id != "" && (s.Primary == id || s.Champion == id)
}

// applyFightingStyle replays choices at the actual fighter level. The 2024
// replacement belongs to the initial Fighting Style feature; the separate
// Champion grant is not silently rewritten. Missing acquisition remains a
// diagnostic for an unfinished build, never a free choice at a later level.
func applyFightingStyle(out *Result, step Step, subclass string, classLevel int) error {
	if step.ClassID != "fighter" {
		if step.FightingStyle != "" || step.ReplaceFightingStyle != "" {
			return fmt.Errorf("fighting style requires fighter progression")
		}
		return nil
	}
	defs, err := StarterFightingStyles(out.Profile)
	if err != nil {
		return err
	}
	allowed := func(id string) bool {
		return slices.ContainsFunc(defs, func(d FightingStyleDefinition) bool { return d.ID == id })
	}
	s := &out.FightingStyles
	if step.ReplaceFightingStyle != "" {
		id := step.ReplaceFightingStyle
		if out.Profile.Edition != ruleset.DnD2024 || classLevel == 1 || s.Primary == "" || s.Has(id) || !allowed(id) {
			return fmt.Errorf("invalid fighting style replacement")
		}
		s.Primary = id
	}
	additional := 10
	if out.Profile.Edition == ruleset.DnD2024 {
		additional = 7
	}
	acquire := classLevel == 1 || (subclass == "champion" && classLevel == additional)
	if !acquire {
		if step.FightingStyle != "" {
			return fmt.Errorf("fighting style acquisition at wrong level")
		}
		return nil
	}
	if step.FightingStyle == "" {
		s.MissingLevels = append(s.MissingLevels, classLevel)
		return nil
	}
	if !allowed(step.FightingStyle) || s.Has(step.FightingStyle) {
		return fmt.Errorf("unavailable or duplicate fighting style")
	}
	if classLevel == 1 {
		s.Primary = step.FightingStyle
	} else {
		s.Champion = step.FightingStyle
	}
	return nil
}

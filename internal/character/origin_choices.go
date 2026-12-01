package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// StarterLanguageOptions returns local mechanical language IDs, never UI locales.
// The 2014 starter species/background choices remain in OriginDraft.
func StarterLanguageOptions(profile ruleset.Ref) ([]string, error) {
	if _, err := ruleset.Resolve(profile); err != nil {
		return nil, err
	}
	switch profile.Edition {
	case ruleset.DnD2014:
		return nil, nil
	case ruleset.DnD2024:
		return []string{"common-sign-language", "draconic", "dwarvish", "elvish", "giant", "gnomish", "goblin", "halfling", "orc"}, nil
	default:
		return nil, ruleset.ErrUnavailable
	}
}

func resolveStarterLanguages(o origin.Result, chosen []string) ([]string, int, error) {
	options, err := StarterLanguageOptions(o.Profile)
	if err != nil {
		return nil, 0, err
	}
	var out []string
	for _, e := range o.Entitlements {
		if e.Grant.Kind == origin.Language && !slices.Contains(out, e.Grant.Target) {
			out = append(out, e.Grant.Target)
		}
	}
	if o.Profile.Edition == ruleset.DnD2014 {
		if len(chosen) != 0 {
			return nil, 0, fmt.Errorf("2014 languages are selected through origin")
		}
		return out, 0, nil
	}
	if len(chosen) > 2 {
		return nil, 0, fmt.Errorf("too many standard language choices")
	}
	if !slices.Contains(out, "common") {
		out = append(out, "common")
	}
	for _, id := range chosen {
		if !slices.Contains(options, id) || slices.Contains(out, id) {
			return nil, 0, fmt.Errorf("invalid or duplicate standard language: %q", id)
		}
		out = append(out, id)
	}
	return out, 2 - len(chosen), nil
}

// resolveClassSkills keeps the original class selections and the explicit
// 2014 duplicate replacement separate. A 2024 overlap is an unfinished
// choice; the user must choose a different class skill, not gain a free
// arbitrary skill under the previous edition's rule.
func resolveClassSkills(o origin.Result, first string, chosen []check.Skill, replacements map[check.Skill]check.Skill) ([]check.Skill, []check.Skill, int, error) {
	missing, err := progression.ValidateStarterSkills(o.Profile, first, chosen)
	if err != nil {
		return nil, nil, 0, err
	}
	occupied := map[check.Skill]bool{}
	for _, e := range o.Entitlements {
		if e.Grant.Kind == origin.Skill {
			occupied[check.Skill(e.Grant.Target)] = true
		}
	}
	if o.Profile.Edition != ruleset.DnD2014 && len(replacements) != 0 {
		return nil, nil, 0, fmt.Errorf("2014 proficiency replacement unavailable")
	}
	var actual, overlaps []check.Skill
	for _, skill := range chosen {
		if occupied[skill] {
			overlaps = append(overlaps, skill)
			continue
		}
		actual = append(actual, skill)
		occupied[skill] = true
	}
	used := 0
	for _, skill := range overlaps {
		replacement, ok := replacements[skill]
		if !ok {
			missing++
			continue
		}
		if _, err := check.DefaultStat(replacement); err != nil || occupied[replacement] {
			return nil, nil, 0, fmt.Errorf("invalid replacement skill")
		}
		occupied[replacement] = true
		actual = append(actual, replacement)
		used++
	}
	if used != len(replacements) {
		return nil, nil, 0, fmt.Errorf("replacement without overlapping proficiency")
	}
	return actual, overlaps, missing, nil
}

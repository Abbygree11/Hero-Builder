package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func starterBrutalStrikeOptions(profile ruleset.Ref, level int) []string {
	if profile.Edition != ruleset.DnD2024 || level < 9 || level > 20 {
		return nil
	}
	out := []string{"forceful", "hamstring"}
	if level >= 13 {
		out = append(out, "staggering", "sundering")
	}
	return out
}

func starterBrutalStrikeDice(level int) int {
	if level >= 17 {
		return 2
	}
	return 1
}

func validStarterBrutalStrikeChoices(profile ruleset.Ref, level int, ids []string) bool {
	if len(ids) == 0 {
		return level == 0
	}
	if len(ids) > starterBrutalStrikeDice(level) {
		return false
	}
	options := starterBrutalStrikeOptions(profile, level)
	for i, id := range ids {
		if !slices.Contains(options, id) || slices.Contains(ids[:i], id) {
			return false
		}
	}
	return true
}

// The declared attack spends the one use even on a miss. In untracked
// play the player confirms Reckless Attack and own-turn timing per roll.
func starterBrutalStrikeSelection(p ProgressionPreview, s *StarterState, reckless bool, ids []string) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	level := starterClassLevels(p)["barbarian"]
	if !reckless || s.BrutalStrikeUsed || s.Turn.Mode == action.Tracked && !starterOwnTrackedTurn(s) ||
		!validStarterBrutalStrikeChoices(p.Progression.Profile, level, ids) {
		return 0, fmt.Errorf("Brutal Strike unavailable")
	}
	return level, nil
}

func starterBrutalStrikePotential(p ProgressionPreview, s *StarterState) int {
	if s.BrutalStrikeUsed || !starterCanAct(s) ||
		s.Turn.Mode == action.Tracked && !starterOwnTrackedTurn(s) ||
		!s.RecklessAttackActive && !starterRecklessAvailable(p, s) {
		return 0
	}
	level := starterClassLevels(p)["barbarian"]
	if len(starterBrutalStrikeOptions(p.Progression.Profile, level)) == 0 {
		return 0
	}
	return level
}

func applyStarterBrutalStrikeRoll(q *roll.Request, stat check.Stat, level int) error {
	if level == 0 {
		return nil
	}
	if stat != check.STR || !q.Advantage || q.Disadvantage {
		return fmt.Errorf("Brutal Strike requires an advantaged Strength attack without disadvantage")
	}
	q.Advantage = false
	return nil
}

func appendStarterBrutalStrikeDamage(f damage.Formula, level int) damage.Formula {
	if level == 0 || len(f) == 0 {
		return f
	}
	return append(f.Clone(), damage.Component{Type: f[0].Type, Dice: &dice.Pool{Count: starterBrutalStrikeDice(level), Sides: 10}})
}

func validStarterBrutalStrikeEvidence(profile ruleset.Ref, level int, ids []string, q roll.Request, f damage.Formula, frenzy int) bool {
	if !validStarterBrutalStrikeChoices(profile, level, ids) {
		return false
	}
	if level == 0 {
		return true
	}
	if q.Advantage || q.Disadvantage {
		return false
	}
	i := len(f) - 1
	if frenzy > 0 {
		i--
	}
	if i < 1 {
		return false
	}
	c := f[i]
	return c.Type == f[0].Type && c.Dice != nil && c.Dice.Count == starterBrutalStrikeDice(level) &&
		c.Dice.Sides == 10 && c.Flat == 0 && c.Ability == nil
}

package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// The chosen context confirms the trigger at the table: a ranged weapon
// hit in 2014, an eligible attack hit in 2024, or a fall. No target is stored.
func starterMonkDefenseRequest(profile ruleset.Ref, p ProgressionPreview, input StarterDamage) (roll.Request, string, string, error) {
	level := starterClassLevels(p)["monk"]
	q := roll.Request{}
	id, name := "", ""
	switch input.MonkDefense {
	case "deflect":
		if level < 3 || input.Amount <= 0 {
			return q, "", "", fmt.Errorf("deflection not acquired")
		}
		if profile.Edition == ruleset.DnD2024 && level < 13 &&
			input.Type != damage.Bludgeoning && input.Type != damage.Piercing && input.Type != damage.Slashing {
			return q, "", "", fmt.Errorf("Deflect Attacks requires physical attack damage")
		}
		dex, err := ability.Modifier(p.Snapshot.Abilities.Scores.DEX)
		if err != nil {
			return q, "", "", err
		}
		id, name = "monk-deflect", "Deflect Missiles / Attacks"
		q.Terms = []roll.Term{{ID: "feature-reduction", Name: name, Flat: int64(level + dex), Dice: &dice.Pool{Count: 1, Sides: 10}}}
	case "slow-fall":
		if level < 4 || input.Amount <= 0 || input.Critical || input.Type != "" && input.Type != damage.Bludgeoning || input.MonkDefenseFaces != nil {
			return q, "", "", fmt.Errorf("Slow Fall requires falling damage")
		}
		id, name = "monk-slow-fall", "Slow Fall"
		q.Terms = []roll.Term{{ID: "feature-reduction", Name: name, Flat: int64(5 * level)}}
	default:
		return q, "", "", fmt.Errorf("unknown monk defense")
	}
	return q, id, name, q.Validate()
}

func applyStarterMonkDefense(profile ruleset.Ref, s *StarterState, p ProgressionPreview, input StarterDamage, rng roll.RNG) (StarterDamage, error) {
	if input.MonkDefense == "" {
		return input, nil
	}
	if !starterCanAct(s) {
		return StarterDamage{}, action.BlockIneligible
	}
	q, id, name, err := starterMonkDefenseRequest(profile, p, input)
	if err != nil {
		return StarterDamage{}, err
	}
	turn, _, err := action.Apply(s.Turn, nil, action.Use{Cost: action.Reaction, Eligible: true, ReactionConfirmed: true})
	if err != nil {
		return StarterDamage{}, err
	}
	result, err := starterActionRoll(s, name, "defense", "", q, input.MonkDefenseFaces, rng)
	if err != nil {
		return StarterDamage{}, err
	}
	s.RollHistory[len(s.RollHistory)-1].Free.CatalogAbilityID = id
	s.Turn = turn
	input.Amount = max(0, input.Amount-max(0, result.Total))
	return input, nil
}

package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// The player confirms the external trigger and unmitigated damage, rather
// than creating an enemy entity or forcing the DM's saving throw result.
// All personal reductions run before the common resistance pipeline.
func starterClassDamageReduction(profile ruleset.Ref, s *StarterState, p ProgressionPreview, input StarterDamage) (StarterDamage, action.State, error) {
	turn := s.Turn
	if input.Amount < 0 || input.UseUncannyDodge && input.DexSaveHalf != "" || input.MagicMissile && (input.UseUncannyDodge || input.DexSaveHalf != "") {
		return StarterDamage{}, action.State{}, fmt.Errorf("invalid incoming damage context")
	}
	if input.MonkDefense != "" && (input.UseUncannyDodge || input.DexSaveHalf != "" || input.MagicMissile) || input.MonkDefense == "" && input.MonkDefenseFaces != nil {
		return StarterDamage{}, action.State{}, fmt.Errorf("incompatible monk defense context")
	}
	levels := starterClassLevels(p)
	if input.UseUncannyDodge {
		if levels["rogue"] < 5 || !starterCanAct(s) || starterHasCondition(s, "blinded") || input.Amount == 0 {
			return StarterDamage{}, action.State{}, fmt.Errorf("uncanny dodge unavailable")
		}
		var err error
		turn, _, err = action.Apply(turn, nil, action.Use{Cost: action.Reaction, Eligible: true, ReactionConfirmed: true})
		if err != nil {
			return StarterDamage{}, action.State{}, err
		}
		input.Amount /= 2
	}
	if input.DexSaveHalf != "" {
		if input.Critical || input.DexSaveHalf != "success" && input.DexSaveHalf != "failure" {
			return StarterDamage{}, action.State{}, fmt.Errorf("invalid dexterity save damage context")
		}
		evasion := levels["rogue"] >= 7 || levels["monk"] >= 7
		if profile.Edition == ruleset.DnD2024 && starterHasCondition(s, "incapacitated") {
			evasion = false
		}
		if evasion {
			if input.DexSaveHalf == "success" {
				input.Amount = 0
			} else {
				input.Amount /= 2
			}
		} else if input.DexSaveHalf == "success" {
			input.Amount /= 2
		}
	}
	return input, turn, nil
}

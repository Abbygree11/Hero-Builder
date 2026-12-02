package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Target facts are confirmed at the table. The choice carries neither a
// target ID nor permission to change another creature's state.
type StarterMonkReturn struct {
	Trigger       string
	Distance      int
	ProjectileDie int
	Roll          StarterActionRollInput
}

func starterMonkReturnAction(profile ruleset.Ref, p ProgressionPreview, input StarterDamage) (StarterCustomAction, StarterActionRollInput, string, string, error) {
	c := input.MonkReturn
	modern := profile.Edition == ruleset.DnD2024
	level := starterClassLevels(p)["monk"]
	zero := StarterActionRollInput{}
	if input.MonkDefense != "deflect" || level < 3 || input.Amount <= 0 || c.Distance < 0 {
		return StarterCustomAction{}, zero, "", "", fmt.Errorf("return requires an eligible Deflect reaction")
	}
	def := StarterCustomAction{}
	result := c.Roll
	id, pool := "monk-return-missile", "class:monk:ki"
	def.Name = "Return Missile"
	action := StarterActionResolution{Mode: "attack", Ability: damage.DEX, Proficiency: true}
	die := starterMartialArtsDie(modern, level)
	count := 1
	if modern {
		if (c.Trigger != "melee" && c.Trigger != "ranged") || c.Distance > 60 || c.Trigger == "melee" && c.Distance > 5 || c.ProjectileDie != 0 {
			return StarterCustomAction{}, zero, "", "", fmt.Errorf("invalid redirect target")
		}
		def.Name, id, pool = "Redirect Attack", "monk-redirect-attack", "class:monk:focus"
		action.Mode, action.Ability, action.SaveStat = "save", damage.WIS, damage.DEX
		count = 2
	} else {
		if c.Trigger != "missile" || c.Distance > 60 {
			return StarterCustomAction{}, zero, "", "", fmt.Errorf("invalid missile return target")
		}
		if c.ProjectileDie != 0 {
			if !validStarterActionDie(c.ProjectileDie) {
				return StarterCustomAction{}, zero, "", "", fmt.Errorf("invalid projectile damage die")
			}
			die = c.ProjectileDie
		}
		result.Disadvantage = result.Disadvantage || c.Distance > 20
	}
	action.Damage = damage.Formula{{Type: input.Type, Dice: &dice.Pool{Count: count, Sides: die}, Ability: &damage.AbilityTerm{Stat: damage.DEX, Coefficient: 1}}}
	def.Resolution = &action
	if err := validateStarterActionResolution(def.Resolution); err != nil {
		return StarterCustomAction{}, zero, "", "", err
	}
	return def, result, id, pool, nil
}

func applyStarterMonkReturn(d Document, p ProgressionPreview, input StarterDamage, damageAfterDeflect int64, rng roll.RNG) error {
	if input.MonkReturn == nil {
		return nil
	}
	def, result, id, pool, err := starterMonkReturnAction(d.Profile, p, input)
	if err != nil || damageAfterDeflect != 0 {
		return err
	}
	s := d.Starter
	if s.Remaining[pool] < 1 {
		return fmt.Errorf("monk return resource unavailable")
	}
	// The reduction is the last event even if the bounded journal evicted an
	// older entry. Tag all later rolls without using indexes from before append.
	last := s.RollHistory[len(s.RollHistory)-1].Sequence
	if err := resolveStarterCustomAction(d, def, &result, rng); err != nil {
		return err
	}
	for i := len(s.RollHistory) - 1; i >= 0 && s.RollHistory[i].Sequence > last; i-- {
		s.RollHistory[i].Free.CatalogAbilityID = id
	}
	s.Remaining[pool]--
	return nil
}

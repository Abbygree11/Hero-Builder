package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
)

func starterSneakAttackDice(p ProgressionPreview) int {
	return (starterClassLevels(p)["rogue"] + 1) / 2
}

// An external qualifying creature and ally relationship are player-confirmed.
// The weapon, class level, effective roll mode and usage are server-derived.
func addStarterSneakAttack(p ProgressionPreview, turn action.State, preview *WeaponAttackPreview, selected, ally bool) error {
	if !selected {
		if ally {
			return fmt.Errorf("ally confirmation without sneak attack")
		}
		return nil
	}
	count := starterSneakAttackDice(p)
	adv := preview.Roll.Advantage && !preview.Roll.Disadvantage
	dis := preview.Roll.Disadvantage && !preview.Roll.Advantage
	if count == 0 || turn.SneakAttackUsed || dis || !adv && !ally || !preview.Weapon.Has(weapon.Finesse) && preview.Weapon.Kind != weapon.Ranged {
		return fmt.Errorf("sneak attack unavailable")
	}
	preview.Damage = append(preview.Damage, damage.Component{Type: preview.Damage[0].Type, Dice: &dice.Pool{Count: count, Sides: 6}})
	return nil
}

func finishStarterSneakAttack(turn action.State, selected bool, outcome WeaponOutcome) (action.State, error) {
	if !selected || outcome.Kind != inventory.AttackHit && outcome.Kind != inventory.AttackCritical {
		return turn, nil
	}
	return action.MarkSneakAttack(turn)
}

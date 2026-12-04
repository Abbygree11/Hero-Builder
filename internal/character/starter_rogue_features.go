package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func starterSteadyAimReady(s *StarterState) bool {
	return s.Movement != nil && s.Movement.SteadyAimReady
}

func consumeStarterSteadyAim(s *StarterState) {
	if s.Movement != nil {
		s.Movement.SteadyAimReady = false
	}
}

// Tracked Steady Aim locks the actual speed until the end of the own turn.
// In untracked play the existing manual advantage input remains available.
func starterRogueActionBlocked(s *StarterState, id string) bool {
	switch id {
	case "rogue-steady-aim":
		return !starterOwnTrackedTurn(s) || s.Movement == nil || s.Movement.Spent != 0 || s.Movement.SteadyAimLocked
	case "rogue-steady-aim-external":
		return !starterOwnTrackedTurn(s) || !starterSteadyAimReady(s)
	default:
		return false
	}
}

// Only actual charged magic item activations call this helper; ordinary
// custom gear with a finite use counter is not automatically magical.
func starterThiefPreserveCharge(d Document, item inventory.Instance, face *int, rng roll.RNG) (bool, error) {
	if d.Profile.Edition != ruleset.DnD2024 || item.Origin == nil {
		if face != nil {
			return false, fmt.Errorf("unexpected Use Magic Device die")
		}
		return false, nil
	}
	v, err := ProjectStarterDocument(d)
	if err != nil {
		return false, err
	}
	if !starterCatalogSubclass(v.Build.Preview.Starter.Preview, "rogue", "thief", 13) {
		if face != nil {
			return false, fmt.Errorf("unexpected Use Magic Device die")
		}
		return false, nil
	}
	n, err := starterItemDie(d.Starter, item, "thief-magic-device", 6, 0, face, rng)
	return n == 6, err
}

func starterSupremeSneakLimit(d Document, v StarterDocumentView) (int, bool) {
	p := v.Build.Preview.Starter.Preview
	if d.Profile.Edition != ruleset.DnD2014 || !starterCatalogSubclass(p, "rogue", "thief", 9) {
		return 0, false
	}
	s := d.Starter
	if s.Turn.Mode == action.Untracked {
		return 0, true // player confirms movement outside the ledger
	}
	if !starterOwnTrackedTurn(s) || s.Movement == nil {
		return 0, false
	}
	speed := starterExhaustedSpeed(d, max(0, s.Movement.Base+starterMovementBonus(d)))
	if starterSpeedBlocked(s) {
		speed = 0
	}
	limit := speed / 2
	if s.Movement.SupremeSneakLimit != nil {
		limit = min(limit, *s.Movement.SupremeSneakLimit)
	}
	return limit, s.Movement.Spent <= limit
}

func starterFastHandsMagicCost(d Document, item inventory.Instance, cost action.Cost, selected bool) (action.Cost, error) {
	if !selected {
		return cost, nil
	}
	if d.Profile.Edition != ruleset.DnD2024 || item.Origin == nil || cost != action.Main {
		return "", fmt.Errorf("Fast Hands magic item unavailable")
	}
	v, err := ProjectStarterDocument(d)
	if err != nil {
		return "", err
	}
	if !starterCatalogSubclass(v.Build.Preview.Starter.Preview, "rogue", "thief", 3) {
		return "", fmt.Errorf("Fast Hands not acquired")
	}
	return action.Bonus, nil
}

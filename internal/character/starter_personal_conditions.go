package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
)

func validStarterPersonalCondition(id string) bool {
	switch id {
	case "grappled", "poisoned", "restrained":
		return true
	default:
		return false
	}
}

func validateStarterPersonalConditions(ids []string) error {
	for i, id := range ids {
		if !validStarterPersonalCondition(id) || i > 0 && ids[i-1] >= id {
			return fmt.Errorf("invalid personal conditions")
		}
	}
	return nil
}

type StarterPersonalConditionChange struct {
	ID      string
	Enabled bool
}

func SetStarterPersonalCondition(d Document, c StarterPersonalConditionChange) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	i, found := slices.BinarySearch(s.PersonalConditions, c.ID)
	if !validStarterPersonalCondition(c.ID) || c.Enabled == found || s.Conditions.Status == health.TerminalLife {
		return Document{}, fmt.Errorf("invalid personal condition change")
	}
	if c.Enabled {
		s.PersonalConditions = slices.Insert(s.PersonalConditions, i, c.ID)
	} else {
		s.PersonalConditions = slices.Delete(s.PersonalConditions, i, i+1)
		if starterHasLifecycleTrigger(s, lifecycle.ConditionEnded, c.ID) {
			if err := advanceStarterEffect(s, lifecycle.ConditionEnded, c.ID, 0); err != nil {
				return Document{}, err
			}
		}
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

func starterConditionCheckDisadvantage(s *StarterState, q check.Request) bool {
	if q.Kind == check.SavingThrow {
		return q.Stat == check.DEX && slices.Contains(s.PersonalConditions, "restrained")
	}
	return slices.Contains(s.PersonalConditions, "poisoned")
}

func starterConditionAttackDisadvantage(s *StarterState) bool {
	return slices.Contains(s.PersonalConditions, "poisoned") || slices.Contains(s.PersonalConditions, "restrained")
}

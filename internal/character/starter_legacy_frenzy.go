package character

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
)

func starterLegacyFrenzyAvailable(s *StarterState) bool {
	return s.LegacyFrenzyActive && starterRageActive(s) && starterCanAct(s) &&
		(s.Turn.Mode == action.Untracked || starterOwnTrackedTurn(s) && s.Turn.Sequence > s.LegacyFrenzyStart && s.Turn.BonusAvailable)
}

// Reconcile at the aggregate boundary, after any way of ending Rage.
func reconcileStarterLegacyFrenzy(d Document) error {
	s := d.Starter
	if !s.LegacyFrenzyActive || starterRageActive(s) {
		return nil
	}
	s.LegacyFrenzyActive, s.LegacyFrenzyStart = false, 0
	if s.Conditions.Status == health.TerminalLife {
		return nil
	}
	return changeStarterExhaustion(d, min(6, s.Conditions.Exhaustion+1))
}

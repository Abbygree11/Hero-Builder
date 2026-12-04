package character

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

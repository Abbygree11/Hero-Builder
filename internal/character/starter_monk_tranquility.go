package character

import (
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
)

const starterTranquilityID = "monk:tranquility"

func starterTranquilityActive(s *StarterState) bool {
	return slices.ContainsFunc(s.Lifecycle.Active, func(e lifecycle.Effect) bool {
		return e.ID == starterTranquilityID
	})
}

func startStarterTranquility(s *StarterState) {
	s.Lifecycle.Active = append(s.Lifecycle.Active, lifecycle.Effect{
		ID: starterTranquilityID, SourceID: starterTranquilityID,
		Triggers: []lifecycle.Trigger{{Kind: lifecycle.LongRest}},
	})
}

func validStarterTranquility(e lifecycle.Effect) bool {
	return e.SourceID == starterTranquilityID && len(e.Triggers) == 1 &&
		e.Triggers[0] == (lifecycle.Trigger{Kind: lifecycle.LongRest})
}

func endStarterTranquility(s *StarterState) error {
	if !starterTranquilityActive(s) {
		return nil
	}
	return advanceStarterEffect(s, lifecycle.ManualEnd, starterTranquilityID, 0)
}

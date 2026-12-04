package character

import (
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
)

const starterQuiveringPalmID = "monk:quivering-palm"

func starterQuiveringPalmActive(s *StarterState) bool {
	return slices.ContainsFunc(s.Lifecycle.Active, func(e lifecycle.Effect) bool {
		return e.ID == starterQuiveringPalmID
	})
}

func starterMarkQuiveringPalm(s *StarterState, level int) {
	s.Lifecycle.Active = append(s.Lifecycle.Active, lifecycle.Effect{
		ID: starterQuiveringPalmID, SourceID: starterQuiveringPalmID,
		Triggers: []lifecycle.Trigger{{Kind: lifecycle.GameSeconds, Remaining: int64(level) * 86400}},
	})
}

func validStarterQuiveringPalm(e lifecycle.Effect, level int) bool {
	return e.SourceID == starterQuiveringPalmID && len(e.Triggers) == 1 &&
		e.Triggers[0].Kind == lifecycle.GameSeconds && e.Triggers[0].Key == "" &&
		e.Triggers[0].Remaining > 0 && e.Triggers[0].Remaining <= int64(level)*86400
}

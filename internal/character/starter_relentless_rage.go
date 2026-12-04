package character

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// StarterRelentlessRage explicitly opts into the save before damage is resolved.
type StarterRelentlessRage struct {
	Faces         []int
	Advantage     bool
	Disadvantage  bool
	RerollFeature string
	RerollFaces   []int
}

func starterRelentlessRageDC(s *StarterState) int64 {
	return max(10, s.RelentlessRageDC)
}

func validRelentlessRageDC(dc int64) bool {
	return dc >= 10 && (dc-10)%5 == 0
}

func starterRelentlessRageEligible(level int, s *StarterState, before, after health.LifeState) bool {
	return level >= 11 && starterRageBenefits(s) && before.Status == health.ActiveLife &&
		before.HP.Current > 0 && after.Status == health.UnstableLife && after.HP.Current == 0
}

func starterRelentlessRageHP(profile ruleset.Ref, level int, maximum int64) int64 {
	if profile.Edition == ruleset.DnD2024 {
		return min(maximum, int64(2*level))
	}
	return 1
}

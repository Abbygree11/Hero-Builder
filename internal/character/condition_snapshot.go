package character

import (
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/exhaustion"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
)

// ConditionSnapshot separates the resolved snapshot from exhaustion-specific
// roll adjustments and movement. MaximumHP is the effective maximum, not
// a rewrite of the level history. Snapshot.Checks retain their passive values.
type ConditionSnapshot struct {
	Snapshot        Snapshot
	Exhaustion      exhaustion.Result
	MaximumHP       int64
	Speed           int64
	CheckRollTotals []int64
}

// CalculateWithExhaustion composes the existing numerical/lifecycle engine
// with an explicitly resolved edition-specific exhaustion policy. This is a
// calculation API for future edition engines, not an available document profile.
func CalculateWithExhaustion(in Input, state lifecycle.State, bindings []EffectBinding, policy exhaustion.Policy, level int, speed int64) (ConditionSnapshot, error) {
	condition, err := exhaustion.Resolve(policy, level)
	if err != nil {
		return ConditionSnapshot{}, err
	}
	adjustedSpeed, err := condition.SpeedAfterExhaustion(speed)
	if err != nil {
		return ConditionSnapshot{}, err
	}
	// Recalculate from the original requests: advantage and disadvantage
	// are independent inputs, not flags inferred from already canceled rolls.
	next := in
	next.Checks = slices.Clone(in.Checks)
	for i := range next.Checks {
		q := &next.Checks[i]
		switch q.Kind {
		case check.AbilityCheck, check.SkillCheck:
			q.Disadvantage = q.Disadvantage || condition.Impact.CheckDisadvantage
		case check.SavingThrow:
			q.Disadvantage = q.Disadvantage || condition.Impact.SaveDisadvantage
		}
	}
	snapshot, err := CalculateWithLifecycle(next, state, bindings)
	if err != nil {
		return ConditionSnapshot{}, err
	}
	out := ConditionSnapshot{Snapshot: snapshot, Exhaustion: condition, MaximumHP: snapshot.HP.Maximum, Speed: adjustedSpeed, CheckRollTotals: make([]int64, len(snapshot.Checks))}
	if condition.Impact.HalveMaximumHP {
		out.MaximumHP /= 2
	}
	for i, r := range snapshot.Checks {
		out.CheckRollTotals[i] = r.Total + condition.Impact.D20Penalty
	}
	return out, nil
}

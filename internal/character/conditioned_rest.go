package character

import (
	"fmt"
	"reflect"

	"github.com/Abbygree11/Hero-Builder/internal/rules/exhaustion"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
)

// ConditionedRestResult is a pure transition for a confirmed completed rest.
// It is not a stored document or an enabled edition engine.
type ConditionedRestResult struct {
	Conditions ConditionSnapshot
	Lifecycle  lifecycle.Result
	Session    rest.State
	Life       health.LifeState
}

// CompleteConditionedRest evaluates the compatible subset of exhaustion,
// life-state, rest and expiration rules under one edition. It rejects cases
// where the ordering of expiration/recovery or HP resizing matters.
func CompleteConditionedRest(in Input, state lifecycle.State, bindings []EffectBinding, session rest.State, life health.LifeState, policy exhaustion.Policy, level int, speed int64, completed CompletedRest, ate, drank bool) (ConditionedRestResult, error) {
	if err := life.Validate(); err != nil {
		return ConditionedRestResult{}, err
	}
	if life.HP != session.HP || life.Status == health.TerminalLife {
		return ConditionedRestResult{}, fmt.Errorf("inconsistent or terminal life state")
	}
	initial, err := CalculateWithExhaustion(in, state, bindings, policy, level, speed)
	if err != nil {
		return ConditionedRestResult{}, err
	}
	if initial.Exhaustion.Impact.Terminal || initial.MaximumHP < 1 {
		return ConditionedRestResult{}, fmt.Errorf("terminal condition requires separate resolution")
	}
	target := initial.Snapshot
	target.HP.Maximum = initial.MaximumHP
	check, err := previewReconcileSnapshot(session, target, ResizePolicies{})
	if err != nil {
		return ConditionedRestResult{}, err
	}
	if !reflect.DeepEqual(check.View.After, session) {
		return ConditionedRestResult{}, fmt.Errorf("session differs from initial conditioned snapshot")
	}
	var kind lifecycle.Kind
	switch completed.Event {
	case resource.ShortRest:
		kind = lifecycle.ShortRest
	case resource.LongRest:
		kind = lifecycle.LongRest
	default:
		return ConditionedRestResult{}, fmt.Errorf("not a completed rest")
	}
	next, err := lifecycle.Advance(state, lifecycle.Event{Sequence: completed.Sequence, Kind: kind})
	if err != nil {
		return ConditionedRestResult{}, err
	}
	afterExpiry, err := CalculateWithExhaustion(in, next.State, bindings, policy, level, speed)
	if err != nil {
		return ConditionedRestResult{}, err
	}
	// Reject both individual ambiguous expiration changes and ambiguous
	// exhaustion maximum changes, even when their net difference is zero.
	if afterExpiry.Snapshot.HP.Maximum != initial.Snapshot.HP.Maximum ||
		afterExpiry.MaximumHP != initial.MaximumHP ||
		afterExpiry.Snapshot.Abilities.Scores.CON != initial.Snapshot.Abilities.Scores.CON ||
		!reflect.DeepEqual(afterExpiry.Snapshot.Capacities, initial.Snapshot.Capacities) {
		return ConditionedRestResult{}, fmt.Errorf("rest expiration requires explicit ordering rule")
	}
	nextLevel := level
	if completed.Event == resource.LongRest {
		recovery, err := exhaustion.AfterLongRest(policy, level, ate, drank)
		if err != nil {
			return ConditionedRestResult{}, err
		}
		nextLevel = recovery.Level
	}
	final, err := CalculateWithExhaustion(in, next.State, bindings, policy, nextLevel, speed)
	if err != nil {
		return ConditionedRestResult{}, err
	}
	if final.MaximumHP != session.HP.Maximum {
		return ConditionedRestResult{}, fmt.Errorf("exhaustion recovery changes maximum HP; ordering rule required")
	}
	restPolicy, err := rest.PolicyForProfile(policy.Profile())
	if err != nil {
		return ConditionedRestResult{}, err
	}
	plan, err := rest.PreviewWithPolicy(session, restPolicy, completed.Event, completed.Rolls, completed.Inputs, completed.Allocation)
	if err != nil {
		return ConditionedRestResult{}, err
	}
	recovered, err := plan.ConfirmWithPolicy(session, restPolicy)
	if err != nil {
		return ConditionedRestResult{}, err
	}
	life.HP = recovered.HP
	if life.HP.Current > 0 {
		life.Status = health.ActiveLife
		life.Successes, life.Failures = 0, 0
	}
	if err := life.Validate(); err != nil {
		return ConditionedRestResult{}, err
	}
	return ConditionedRestResult{Conditions: final, Lifecycle: next, Session: recovered, Life: life}, nil
}

package character

import (
	"fmt"
	"reflect"

	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
)

// LifecycleTransition is an independent, in-memory result. It is not a
// persistence transaction or an authorization to apply the event.
type LifecycleTransition struct {
	Calculation LifecycleCalculation
	Session     ResizeView
}

// AdvanceAndReconcile requires the current session to match the initial
// calculated snapshot, advances the lifecycle, and reconciles the resulting
// maxima using explicit policies. It performs no healing, rest recovery or
// resource expenditure beyond the selected resize operations.
func AdvanceAndReconcile(in Input, state lifecycle.State, bindings []EffectBinding, current rest.State, event lifecycle.Event, policies ResizePolicies) (LifecycleTransition, error) {
	initial, err := CalculateWithLifecycle(in, state, bindings)
	if err != nil {
		return LifecycleTransition{}, err
	}
	check, err := previewReconcileSnapshot(current, initial, ResizePolicies{})
	if err != nil {
		return LifecycleTransition{}, err
	}
	if !reflect.DeepEqual(check.View.After, current) {
		return LifecycleTransition{}, fmt.Errorf("current session does not match initial snapshot")
	}
	calculation, err := AdvanceAndCalculate(in, state, bindings, event)
	if err != nil {
		return LifecycleTransition{}, err
	}
	plan, err := previewReconcileSnapshot(current, calculation.Snapshot, policies)
	if err != nil {
		return LifecycleTransition{}, err
	}
	return LifecycleTransition{Calculation: calculation, Session: plan.View}, nil
}

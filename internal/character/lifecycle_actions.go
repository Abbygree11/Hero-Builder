package character

import (
	"fmt"
	"math"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
)

// Activation is a trusted definition of a new temporary application.
// Source contains only the newly granted contributions, not the entire source.
type Activation struct {
	Sequence int64
	Instance lifecycle.Effect
	Source   effect.Source
}

// ActivateEffect adds fresh contribution IDs to an existing or new source.
// Existing definitions and retired bindings are never overwritten. The caller
// resolves grant eligibility, stacking semantics and resize rules beforehand.
func ActivateEffect(d Document, a Activation, policies ResizePolicies) (Document, error) {
	if err := d.Validate(); err != nil {
		return Document{}, err
	}
	if d.Lifecycle.State.Sequence == math.MaxInt64 || a.Sequence != d.Lifecycle.State.Sequence+1 {
		return Document{}, fmt.Errorf("invalid activation sequence")
	}
	if a.Instance.SourceID != a.Source.ID || len(a.Instance.Triggers) == 0 || len(a.Source.Effects)+len(a.Source.Bonuses) == 0 {
		return Document{}, fmt.Errorf("activation requires a temporary instance and contributions")
	}
	for _, b := range d.Lifecycle.Bindings {
		if b.InstanceID == a.Instance.ID {
			return Document{}, fmt.Errorf("instance ID already used")
		}
	}
	next := d
	next.Config.Sources = slices.Clone(d.Config.Sources)
	found := false
	for i, s := range next.Config.Sources {
		if s.ID != a.Source.ID {
			continue
		}
		if s.Name != a.Source.Name || s.Kind != a.Source.Kind {
			return Document{}, fmt.Errorf("source identity differs")
		}
		s.Effects = append(slices.Clone(s.Effects), a.Source.Effects...)
		s.Bonuses = append(slices.Clone(s.Bonuses), a.Source.Bonuses...)
		next.Config.Sources[i] = s
		found = true
		break
	}
	if !found {
		next.Config.Sources = append(next.Config.Sources, a.Source)
	}
	next.Lifecycle.State.Sequence = a.Sequence
	next.Lifecycle.State.Active = append(slices.Clone(d.Lifecycle.State.Active), a.Instance)
	next.Lifecycle.Bindings = slices.Clone(d.Lifecycle.Bindings)
	add := func(id string) {
		next.Lifecycle.Bindings = append(next.Lifecycle.Bindings, EffectBinding{InstanceID: a.Instance.ID, SourceID: a.Source.ID, EffectID: id})
	}
	for _, e := range a.Source.Effects {
		add(e.ID)
	}
	for _, e := range a.Source.Bonuses {
		add(e.ID)
	}
	target, err := CalculateWithLifecycle(next.Config, next.Lifecycle.State, next.Lifecycle.Bindings)
	if err != nil {
		return Document{}, err
	}
	plan, err := previewReconcileSnapshot(d.Session, target, policies)
	if err != nil {
		return Document{}, err
	}
	next.Session = plan.View.After
	return independentDocument(next)
}

func independentDocument(d Document) (Document, error) {
	b, err := EncodeDocument(d)
	if err != nil {
		return Document{}, err
	}
	return DecodeDocument(b)
}

// CompletedRest is a confirmed completed rest, not a timeline simulation.
// Recovery inputs contain explicit die faces/choices, never implicit randomness.
type CompletedRest struct {
	Sequence   int64
	Event      resource.Event
	Rolls      []rest.HitDieRoll
	Inputs     map[string]resource.RecoveryInput
	Allocation map[string]int64
}

// CompleteRestWithLifecycle atomically evaluates recovery and expiration for
// the subset where expiration changes neither maxima, capacities nor CON.
// If order could change the result, reject rather than guess a mechanic.
func CompleteRestWithLifecycle(d Document, r CompletedRest) (Document, error) {
	if err := d.Validate(); err != nil {
		return Document{}, err
	}
	if d.Conditions.Status == health.TerminalLife {
		return Document{}, fmt.Errorf("rest unavailable in terminal state")
	}
	var kind lifecycle.Kind
	switch r.Event {
	case resource.ShortRest:
		kind = lifecycle.ShortRest
	case resource.LongRest:
		kind = lifecycle.LongRest
	default:
		return Document{}, fmt.Errorf("not a completed rest")
	}
	transition, err := AdvanceAndReconcile(d.Config, d.Lifecycle.State, d.Lifecycle.Bindings, d.Session, lifecycle.Event{Sequence: r.Sequence, Kind: kind}, ResizePolicies{})
	if err != nil {
		return Document{}, err
	}
	if transition.Session.After.ConstitutionModifier != d.Session.ConstitutionModifier {
		return Document{}, fmt.Errorf("rest expiration changes Constitution; ordering rule required")
	}
	policy, err := rest.PolicyForProfile(d.Profile)
	if err != nil {
		return Document{}, err
	}
	plan, err := rest.PreviewWithPolicy(d.Session, policy, r.Event, r.Rolls, r.Inputs, r.Allocation)
	if err != nil {
		return Document{}, err
	}
	recovered, err := plan.ConfirmWithPolicy(d.Session, policy)
	if err != nil {
		return Document{}, err
	}
	next := d
	next.Session = recovered
	next.Lifecycle.State = transition.Calculation.Lifecycle.State
	return independentDocument(next)
}

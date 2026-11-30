package character

import (
	"fmt"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
)

// EffectBinding assigns one existing contribution to a lifecycle instance.
// Bindings remain present after expiration; unbound contributions are not
// controlled by the lifecycle. A contribution cannot belong to two instances.
type EffectBinding struct {
	InstanceID string `json:"instanceId"`
	SourceID   string `json:"sourceId"`
	EffectID   string `json:"effectId"`
}

type contributionKey struct {
	source string
	effect string
}

func lifecycleID(id string) bool {
	return id != "" && len(id) <= 256 && strings.TrimSpace(id) == id
}

// projectLifecycle validates the full definitions before filtering. An expired
// contribution must not conceal a malformed definition or unknown fact.
func projectLifecycle(in Input, state lifecycle.State, bindings []EffectBinding) (Input, error) {
	if err := state.Validate(); err != nil {
		return Input{}, err
	}
	if _, err := effect.ResolveFacts(in.External, in.Derived, in.Sources); err != nil {
		return Input{}, err
	}
	if len(bindings) > 10000 {
		return Input{}, fmt.Errorf("too many lifecycle bindings")
	}
	definitions := make(map[contributionKey]bool)
	for _, s := range in.Sources {
		for _, e := range s.Effects {
			definitions[contributionKey{s.ID, e.ID}] = true
		}
		for _, e := range s.Bonuses {
			definitions[contributionKey{s.ID, e.ID}] = true
		}
	}
	active := make(map[string]string, len(state.Active))
	for _, e := range state.Active {
		active[e.ID] = e.SourceID
	}
	byContribution := make(map[contributionKey]string, len(bindings))
	byInstance := make(map[string]string)
	for _, b := range bindings {
		k := contributionKey{b.SourceID, b.EffectID}
		if !lifecycleID(b.InstanceID) || !definitions[k] {
			return Input{}, fmt.Errorf("invalid lifecycle binding")
		}
		if _, ok := byContribution[k]; ok {
			return Input{}, fmt.Errorf("duplicate contribution binding")
		}
		if source, ok := byInstance[b.InstanceID]; ok && source != b.SourceID {
			return Input{}, fmt.Errorf("instance binds multiple sources")
		}
		if source, ok := active[b.InstanceID]; ok && source != b.SourceID {
			return Input{}, fmt.Errorf("active instance source mismatch")
		}
		byContribution[k] = b.InstanceID
		byInstance[b.InstanceID] = b.SourceID
	}
	for id := range active {
		if _, ok := byInstance[id]; !ok {
			return Input{}, fmt.Errorf("unbound active instance: %q", id)
		}
	}
	enabled := func(source, id string) bool {
		instance, bound := byContribution[contributionKey{source, id}]
		if !bound {
			return true
		}
		_, ok := active[instance]
		return ok
	}
	out := in
	out.Sources = make([]effect.Source, 0, len(in.Sources))
	for _, s := range in.Sources {
		next := s
		next.Effects = nil
		next.Bonuses = nil
		for _, e := range s.Effects {
			if enabled(s.ID, e.ID) {
				next.Effects = append(next.Effects, e)
			}
		}
		for _, e := range s.Bonuses {
			if enabled(s.ID, e.ID) {
				next.Bonuses = append(next.Bonuses, e)
			}
		}
		out.Sources = append(out.Sources, next)
	}
	return out, nil
}

// CalculateWithLifecycle uses the existing strict calculation pipeline after
// selecting active contributions. It never writes derived values into Input.
func CalculateWithLifecycle(in Input, state lifecycle.State, bindings []EffectBinding) (Snapshot, error) {
	projected, err := projectLifecycle(in, state, bindings)
	if err != nil {
		return Snapshot{}, err
	}
	return Calculate(projected)
}

type LifecycleCalculation struct {
	Lifecycle lifecycle.Result
	Snapshot  Snapshot
}

// AdvanceAndCalculate computes the next lifecycle and snapshot together. It
// rejects invalid starting links even if the event would remove the instance.
// No persistent change occurs; callers must atomically save the result.
func AdvanceAndCalculate(in Input, state lifecycle.State, bindings []EffectBinding, event lifecycle.Event) (LifecycleCalculation, error) {
	if _, err := projectLifecycle(in, state, bindings); err != nil {
		return LifecycleCalculation{}, err
	}
	next, err := lifecycle.Advance(state, event)
	if err != nil {
		return LifecycleCalculation{}, err
	}
	snapshot, err := CalculateWithLifecycle(in, next.State, bindings)
	if err != nil {
		return LifecycleCalculation{}, err
	}
	return LifecycleCalculation{Lifecycle: next, Snapshot: snapshot}, nil
}

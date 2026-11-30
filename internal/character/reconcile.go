package character

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
)

// ResizePolicies requires one explicit policy per changed maximum, and none for unchanged values.
type ResizePolicies struct {
	HP        *health.ResizeMode
	Resources map[string]resource.ResizeMode
}
type ResizeView struct {
	Before rest.State
	After  rest.State
}

// ResizePlan is an in-memory preview, not a durable transaction token.
type ResizePlan struct {
	View     ResizeView
	original rest.State
	expected ResizeView
	policies ResizePolicies
	valid    bool
}

func copySession(s rest.State) rest.State {
	s.HitDice = slices.Clone(s.HitDice)
	s.Resources = slices.Clone(s.Resources)
	for i := range s.Resources {
		s.Resources[i].Rules = slices.Clone(s.Resources[i].Rules)
	}
	return s
}
func copyPolicies(p ResizePolicies) ResizePolicies {
	if p.HP != nil {
		v := *p.HP
		p.HP = &v
	}
	p.Resources = maps.Clone(p.Resources)
	return p
}

// PreviewReconcile calculates a fresh target from configuration and applies only
// the chosen resize policies. It never performs recovery or mutates the inputs.
func PreviewReconcile(current rest.State, in Input, policies ResizePolicies) (ResizePlan, error) {
	target, err := Calculate(in)
	if err != nil {
		return ResizePlan{}, err
	}
	return previewReconcileSnapshot(current, target, policies)
}

// Only internally calculated snapshots may reach this helper.
func previewReconcileSnapshot(current rest.State, target Snapshot, policies ResizePolicies) (ResizePlan, error) {
	if err := current.HP.Validate(); err != nil {
		return ResizePlan{}, err
	}
	if current.ConstitutionModifier < -1000000 || current.ConstitutionModifier > 1000000 {
		return ResizePlan{}, fmt.Errorf("invalid current Constitution modifier")
	}
	con, err := ability.Modifier(target.Abilities.Scores.CON)
	if err != nil {
		return ResizePlan{}, err
	}
	next := copySession(current)
	next.ConstitutionModifier = int64(con)
	if target.HP.Maximum != current.HP.Maximum {
		if policies.HP == nil {
			return ResizePlan{}, fmt.Errorf("missing HP resize policy")
		}
		next.HP, err = current.HP.Resize(target.HP.Maximum, *policies.HP)
		if err != nil {
			return ResizePlan{}, err
		}
	} else if policies.HP != nil {
		return ResizePlan{}, fmt.Errorf("unexpected HP resize policy")
	}
	seen := map[string]bool{}
	used := map[string]bool{}
	resize := func(p *resource.Pool) error {
		if err := p.Validate(); err != nil {
			return err
		}
		id := p.Definition.ID
		if seen[id] {
			return fmt.Errorf("duplicate pool: %q", id)
		}
		seen[id] = true
		capacity, ok := target.Capacities[id]
		if !ok {
			return fmt.Errorf("missing target pool: %q", id)
		}
		mode, provided := policies.Resources[id]
		if capacity == p.State.Capacity {
			if provided {
				return fmt.Errorf("unexpected resize policy: %q", id)
			}
			return nil
		}
		if !provided {
			return fmt.Errorf("missing resize policy: %q", id)
		}
		used[id] = true
		s, err := p.State.Resize(capacity, mode)
		if err != nil {
			return fmt.Errorf("pool %s: %w", id, err)
		}
		p.State = s
		return nil
	}
	for i := range next.HitDice {
		p := &next.HitDice[i]
		if p.Pool.Definition.Kind != resource.HitDie {
			return ResizePlan{}, fmt.Errorf("expected hit die pool")
		}
		if _, err := (dice.Pool{Count: 1, Sides: p.Sides}).Bounds(); err != nil {
			return ResizePlan{}, err
		}
		if err := resize(&p.Pool); err != nil {
			return ResizePlan{}, err
		}
	}
	for i := range next.Resources {
		p := &next.Resources[i]
		if p.Pool.Definition.Kind == resource.HitDie {
			return ResizePlan{}, fmt.Errorf("hit dice must be stored separately")
		}
		events := map[resource.Event]bool{}
		for _, r := range p.Rules {
			if err := r.Validate(); err != nil {
				return ResizePlan{}, err
			}
			if events[r.Event] {
				return ResizePlan{}, fmt.Errorf("duplicate recovery event")
			}
			events[r.Event] = true
		}
		if err := resize(&p.Pool); err != nil {
			return ResizePlan{}, err
		}
	}
	if len(seen) != len(target.Capacities) {
		return ResizePlan{}, fmt.Errorf("target pool set differs from current state")
	}
	if len(used) != len(policies.Resources) {
		return ResizePlan{}, fmt.Errorf("unexpected resource resize policy")
	}
	v := ResizeView{Before: copySession(current), After: copySession(next)}
	return ResizePlan{View: v, original: copySession(current), expected: ResizeView{Before: copySession(current), After: copySession(next)}, policies: copyPolicies(policies), valid: true}, nil
}

// Confirm checks the original session and recalculates against fresh configuration.
// Only session-relevant changes are compared; persistence must check revisions.
func (p ResizePlan) Confirm(current rest.State, in Input) (rest.State, error) {
	if !p.valid || !reflect.DeepEqual(current, p.original) {
		return rest.State{}, fmt.Errorf("invalid or stale resize preview")
	}
	if !reflect.DeepEqual(p.View, p.expected) {
		return rest.State{}, fmt.Errorf("modified resize preview")
	}
	fresh, err := PreviewReconcile(current, in, p.policies)
	if err != nil {
		return rest.State{}, err
	}
	if !reflect.DeepEqual(fresh.View, p.expected) {
		return rest.State{}, fmt.Errorf("stale resize target")
	}
	return copySession(fresh.View.After), nil
}

// Package rest combines completed rests, health, hit dice and resource recovery.
package rest

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

// HitDicePool holds the single canonical pool for a class or homebrew source.
// Pool.Definition.SourceID identifies the source; Sides identifies its die.
type HitDicePool struct {
	Pool  resource.Pool `json:"pool"`
	Sides int           `json:"sides"`
}

// State is a snapshot at rest start. The caller supplies the resolved CON
// modifier and confirms that the rest was completed without interruption.
type State struct {
	HP                   health.State           `json:"hp"`
	ConstitutionModifier int64                  `json:"constitutionModifier"`
	HitDice              []HitDicePool          `json:"hitDice"`
	Resources            []resource.Recoverable `json:"resources"`
}

type HitDieRoll struct {
	PoolID string `json:"poolId"`
	Face   int    `json:"face"`
}

type RollResult struct {
	Roll      HitDieRoll `json:"roll"`
	Potential int64      `json:"potential"`
	Healed    int64      `json:"healed"`
}

type HitDiceChange struct {
	ID       string         `json:"id"`
	Before   resource.State `json:"before"`
	After    resource.State `json:"after"`
	Spent    int64          `json:"spent"`
	Restored int64          `json:"restored"`
}

type View struct {
	Policy    Policy                    `json:"policy"`
	Event     resource.Event            `json:"event"`
	BeforeHP  health.State              `json:"beforeHp"`
	AfterHP   health.State              `json:"afterHp"`
	Rolls     []RollResult              `json:"rolls"`
	HitDice   []HitDiceChange           `json:"hitDice"`
	Resources []resource.RecoveryChange `json:"resources"`
}

// Plan is an in-memory preview, not a durable transaction or a token.
type Plan struct {
	View     View `json:"view"`
	original State
	result   State
	expected View
	valid    bool
}

func cloneState(s State) State {
	s.HitDice = slices.Clone(s.HitDice)
	s.Resources = slices.Clone(s.Resources)
	for i := range s.Resources {
		s.Resources[i].Rules = slices.Clone(s.Resources[i].Rules)
	}
	return s
}
func cloneView(v View) View {
	v.Rolls = slices.Clone(v.Rolls)
	v.HitDice = slices.Clone(v.HitDice)
	v.Resources = slices.Clone(v.Resources)
	return v
}

// Preview computes a completed rest without modifying the input. Each supplied
// hit die is an explicit expenditure, even when its healing is capped.
func Preview(s State, event resource.Event, rolls []HitDieRoll, inputs map[string]resource.RecoveryInput) (Plan, error) {
	return PreviewWithPolicy(s, developmentPolicy(), event, rolls, inputs, nil)
}

// PreviewWithPolicy evaluates a completed rest using a trusted resolved policy.
// The caller confirms the creature is alive and eligible and the rest completed;
// this snapshot has no life-state or timeline. allocation contains the number
// of hit dice to restore in each chosen pool.
func PreviewWithPolicy(s State, policy Policy, event resource.Event, rolls []HitDieRoll, inputs map[string]resource.RecoveryInput, allocation map[string]int64) (Plan, error) {
	if err := policy.validate(); err != nil {
		return Plan{}, err
	}
	if event != resource.LongRest && len(allocation) != 0 {
		return Plan{}, fmt.Errorf("hit dice recovery allocation requires a long rest")
	}
	if event != resource.ShortRest && event != resource.LongRest {
		return Plan{}, fmt.Errorf("not a rest event: %q", event)
	}
	if err := s.HP.Validate(); err != nil {
		return Plan{}, err
	}
	if s.HP.Current == 0 && (event == resource.LongRest || policy.ShortRest.RequiresPositiveHP) {
		return Plan{}, fmt.Errorf("rest requires at least one HP at start")
	}
	if s.ConstitutionModifier < -1000000 || s.ConstitutionModifier > 1000000 {
		return Plan{}, fmt.Errorf("CON modifier out of range")
	}
	if event == resource.LongRest && len(rolls) != 0 {
		return Plan{}, fmt.Errorf("hit dice expenditure is only supported for short rests")
	}
	ids := make(map[string]int, len(s.HitDice))
	for i, p := range s.HitDice {
		if err := p.Pool.Validate(); err != nil {
			return Plan{}, err
		}
		if p.Pool.Definition.Kind != resource.HitDie {
			return Plan{}, fmt.Errorf("expected hit die pool")
		}
		if _, err := (dice.Pool{Count: 1, Sides: p.Sides}).Bounds(); err != nil {
			return Plan{}, err
		}
		id := p.Pool.Definition.ID
		if _, ok := ids[id]; ok {
			return Plan{}, fmt.Errorf("duplicate hit die pool: %s", id)
		}
		ids[id] = i
	}
	for _, p := range s.Resources {
		if p.Pool.Definition.Kind == resource.HitDie {
			return Plan{}, fmt.Errorf("hit dice must be stored only in HitDice")
		}
		if _, ok := ids[p.Pool.Definition.ID]; ok {
			return Plan{}, fmt.Errorf("duplicate pool ID: %s", p.Pool.Definition.ID)
		}
	}
	rp, err := resource.PreviewRecovery(s.Resources, event, inputs)
	if err != nil {
		return Plan{}, err
	}
	next := cloneState(s)
	next.Resources, err = rp.Confirm(s.Resources)
	if err != nil {
		return Plan{}, err
	}
	v := View{Policy: policy, Event: event, BeforeHP: s.HP, Rolls: make([]RollResult, 0, len(rolls)), HitDice: make([]HitDiceChange, 0, len(s.HitDice)), Resources: slices.Clone(rp.Changes)}
	if event == resource.LongRest {
		next.HP.Current = next.HP.Maximum
		next.HP.Temporary = 0
		if err := restoreHitDice(next.HitDice, policy.HitDiceRecovery, allocation); err != nil {
			return Plan{}, err
		}
	} else {
		for _, r := range rolls {
			i, ok := ids[r.PoolID]
			if !ok {
				return Plan{}, fmt.Errorf("unknown hit die pool: %s", r.PoolID)
			}
			p := &next.HitDice[i]
			if r.Face < 1 || r.Face > p.Sides {
				return Plan{}, fmt.Errorf("invalid d%d face: %d", p.Sides, r.Face)
			}
			p.Pool.State, err = p.Pool.State.Spend(1)
			if err != nil {
				return Plan{}, fmt.Errorf("%s: %w", r.PoolID, err)
			}
			potential := max(policy.ShortRest.MinimumHealing, int64(r.Face)+s.ConstitutionModifier)
			before := next.HP.Current
			next.HP, err = next.HP.Heal(potential)
			if err != nil {
				return Plan{}, err
			}
			v.Rolls = append(v.Rolls, RollResult{Roll: r, Potential: potential, Healed: next.HP.Current - before})
		}
	}
	v.AfterHP = next.HP
	for i, p := range s.HitDice {
		before, after := p.Pool.State, next.HitDice[i].Pool.State
		v.HitDice = append(v.HitDice, HitDiceChange{ID: p.Pool.Definition.ID, Before: before, After: after, Spent: max(int64(0), before.Remaining-after.Remaining), Restored: max(int64(0), after.Remaining-before.Remaining)})
	}
	return Plan{View: v, original: cloneState(s), result: next, expected: cloneView(v), valid: true}, nil
}

// Confirm returns an independent result only for the exact previewed state.
// The storage layer must check revisions and event IDs atomically.
func (p Plan) Confirm(current State) (State, error) {
	return p.ConfirmWithPolicy(current, developmentPolicy())
}

// ConfirmWithPolicy also rejects a change to the trusted resolved policy.
func (p Plan) ConfirmWithPolicy(current State, policy Policy) (State, error) {
	if policy != p.expected.Policy {
		return State{}, fmt.Errorf("stale rest policy")
	}
	if !p.valid || !reflect.DeepEqual(current, p.original) {
		return State{}, fmt.Errorf("invalid or stale rest preview")
	}
	if !reflect.DeepEqual(p.View, p.expected) {
		return State{}, fmt.Errorf("modified rest preview")
	}
	return cloneState(p.result), nil
}

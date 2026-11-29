package resource

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
)

// Event identifies a completed recovery trigger, not elapsed real time.
type Event string

const (
	ShortRest Event = "short_rest"
	LongRest  Event = "long_rest"
	Dawn      Event = "dawn"
	TurnStart Event = "turn_start"
)

func (e Event) valid() bool {
	switch e {
	case ShortRest, LongRest, Dawn, TurnStart:
		return true
	}
	s, ok := strings.CutPrefix(string(e), "custom:")
	return ok && s != "" && strings.TrimSpace(s) == s && len(s) <= 128
}

type RecoveryMode string

const (
	FullRecovery   RecoveryMode = "full"
	FixedRecovery  RecoveryMode = "fixed"
	RolledRecovery RecoveryMode = "rolled"
	ChoiceRecovery RecoveryMode = "choice"
)

// RecoveryRule uses one mode per event and resource. Amount is the resolved
// fixed amount or the upper bound for Choice; Bonus applies only to Rolled.
type RecoveryRule struct {
	Event  Event        `json:"event"`
	Mode   RecoveryMode `json:"mode"`
	Amount int64        `json:"amount,omitempty"`
	Dice   dice.Pool    `json:"dice"`
	Bonus  int64        `json:"bonus,omitempty"`
}

func (r RecoveryRule) Validate() error {
	if !r.Event.valid() {
		return fmt.Errorf("invalid recovery event: %q", r.Event)
	}
	switch r.Mode {
	case FullRecovery:
		if r.Amount != 0 || r.Dice != (dice.Pool{}) || r.Bonus != 0 {
			return fmt.Errorf("unexpected full recovery parameters")
		}
	case FixedRecovery, ChoiceRecovery:
		if r.Amount < 0 || r.Dice != (dice.Pool{}) || r.Bonus != 0 {
			return fmt.Errorf("invalid fixed or choice recovery parameters")
		}
	case RolledRecovery:
		if r.Amount != 0 || r.Bonus < -1000000 || r.Bonus > 1000000 {
			return fmt.Errorf("invalid rolled recovery parameters")
		}
		if _, err := r.Dice.Bounds(); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown recovery mode: %q", r.Mode)
	}
	return nil
}

type Recoverable struct {
	Pool  Pool           `json:"pool"`
	Rules []RecoveryRule `json:"rules"`
}

// RecoveryInput contains physical or externally generated die faces, or an
// explicit choice. It never implicitly generates randomness.
type RecoveryInput struct {
	Faces  []int  `json:"faces,omitempty"`
	Choice *int64 `json:"choice,omitempty"`
}

type RecoveryChange struct {
	ID        string       `json:"id"`
	Mode      RecoveryMode `json:"mode,omitempty"`
	Before    State        `json:"before"`
	After     State        `json:"after"`
	Requested int64        `json:"requested"`
	Restored  int64        `json:"restored"`
}

// RecoveryPlan is an in-memory preview. Its private snapshot is deliberately
// not a durable transaction token or a serialized authorization.
type RecoveryPlan struct {
	Event    Event            `json:"event"`
	Changes  []RecoveryChange `json:"changes"`
	original []Recoverable
	inputs   map[string]RecoveryInput
	event    Event
}

func clonePools(pools []Recoverable) []Recoverable {
	out := slices.Clone(pools)
	for i := range out {
		out[i].Rules = slices.Clone(out[i].Rules)
	}
	return out
}
func cloneInputs(inputs map[string]RecoveryInput) map[string]RecoveryInput {
	out := make(map[string]RecoveryInput, len(inputs))
	for id, in := range inputs {
		in.Faces = slices.Clone(in.Faces)
		if in.Choice != nil {
			v := *in.Choice
			in.Choice = &v
		}
		out[id] = in
	}
	return out
}

func (r RecoveryRule) requested(s State, in RecoveryInput, provided bool) (int64, error) {
	if s.Remaining == s.Capacity {
		if provided {
			return 0, fmt.Errorf("no input required for full pool")
		}
		return 0, nil
	}
	switch r.Mode {
	case FullRecovery, FixedRecovery:
		if provided {
			return 0, fmt.Errorf("unexpected recovery input")
		}
		if r.Mode == FullRecovery {
			return s.Capacity - s.Remaining, nil
		}
		return r.Amount, nil
	case RolledRecovery:
		if !provided || in.Choice != nil || len(in.Faces) != r.Dice.Count {
			return 0, fmt.Errorf("expected %d die faces", r.Dice.Count)
		}
		total := r.Bonus
		for _, face := range in.Faces {
			if face < 1 || face > r.Dice.Sides {
				return 0, fmt.Errorf("die face out of range: %d", face)
			}
			total += int64(face)
		}
		return max(int64(0), total), nil
	case ChoiceRecovery:
		if !provided || in.Choice == nil || len(in.Faces) != 0 || *in.Choice < 0 || *in.Choice > r.Amount {
			return 0, fmt.Errorf("invalid recovery choice")
		}
		return *in.Choice, nil
	}
	return 0, fmt.Errorf("unknown recovery mode")
}

// PreviewRecovery validates all pools and rules, computes changes without
// mutation, and rejects extra or missing inputs and duplicate IDs/events.
func PreviewRecovery(pools []Recoverable, event Event, inputs map[string]RecoveryInput) (RecoveryPlan, error) {
	if !event.valid() {
		return RecoveryPlan{}, fmt.Errorf("invalid recovery event: %q", event)
	}
	plan := RecoveryPlan{Event: event, Changes: make([]RecoveryChange, 0, len(pools)), original: clonePools(pools), inputs: cloneInputs(inputs), event: event}
	ids := make(map[string]bool, len(pools))
	consumed := make(map[string]bool)
	for _, p := range pools {
		if err := p.Pool.Validate(); err != nil {
			return RecoveryPlan{}, err
		}
		id := p.Pool.Definition.ID
		if ids[id] {
			return RecoveryPlan{}, fmt.Errorf("duplicate resource ID: %s", id)
		}
		ids[id] = true
		events := make(map[Event]bool)
		var rule *RecoveryRule
		for i := range p.Rules {
			r := p.Rules[i]
			if err := r.Validate(); err != nil {
				return RecoveryPlan{}, fmt.Errorf("%s: %w", id, err)
			}
			if events[r.Event] {
				return RecoveryPlan{}, fmt.Errorf("%s: duplicate recovery event", id)
			}
			events[r.Event] = true
			if r.Event == event {
				rule = &p.Rules[i]
			}
		}
		s := p.Pool.State
		c := RecoveryChange{ID: id, Before: s, After: s}
		if rule != nil {
			in, provided := inputs[id]
			requested, err := rule.requested(s, in, provided)
			if err != nil {
				return RecoveryPlan{}, fmt.Errorf("%s: %w", id, err)
			}
			c.Mode = rule.Mode
			c.Requested = requested
			c.After, err = s.Restore(requested)
			if err != nil {
				return RecoveryPlan{}, err
			}
			c.Restored = c.After.Remaining - s.Remaining
			if provided {
				consumed[id] = true
			}
		}
		plan.Changes = append(plan.Changes, c)
	}
	var unexpected []string
	for id := range inputs {
		if !consumed[id] {
			unexpected = append(unexpected, id)
		}
	}
	if len(unexpected) != 0 {
		slices.Sort(unexpected)
		return RecoveryPlan{}, fmt.Errorf("unexpected input for %s", unexpected[0])
	}
	return plan, nil
}

// Confirm recomputes against the original rules and inputs and rejects a
// stale or modified preview. Persist the returned collection atomically in
// a later layer with revision and event-ID checks for durable idempotency.
func (p RecoveryPlan) Confirm(current []Recoverable) ([]Recoverable, error) {
	if p.Event != p.event || !reflect.DeepEqual(current, p.original) {
		return nil, fmt.Errorf("stale recovery preview")
	}
	fresh, err := PreviewRecovery(current, p.event, p.inputs)
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(p.Changes, fresh.Changes) {
		return nil, fmt.Errorf("modified recovery preview")
	}
	out := clonePools(current)
	for i, c := range fresh.Changes {
		out[i].Pool.State = c.After
	}
	return out, nil
}

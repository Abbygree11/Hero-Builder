// Package lifecycle tracks effect expiration using explicit game events.
// It does not interpret spells, calculate bonuses, or read a wall clock.
package lifecycle

import (
	"fmt"
	"math"
	"strings"
)

type Kind string

const (
	GameSeconds       Kind = "game_seconds"
	Rounds            Kind = "rounds"
	TurnStart         Kind = "turn_start"
	TurnEnd           Kind = "turn_end"
	ShortRest         Kind = "short_rest"
	LongRest          Kind = "long_rest"
	ConcentrationLost Kind = "concentration_lost"
	ConditionEnded    Kind = "condition_ended"
	ManualEnd         Kind = "manual_end"
)

// Trigger describes one way an effect can end. Multiple triggers are ORed.
// Remaining is positive for counters and zero for one-shot events.
type Trigger struct {
	Kind      Kind   `json:"kind"`
	Key       string `json:"key"`
	Remaining int64  `json:"remaining"`
}

// Effect identifies a single active instance and its source. An empty trigger
// list means no automatic expiration. ManualEnd can end any instance.
type Effect struct {
	ID       string    `json:"id"`
	SourceID string    `json:"sourceId"`
	Triggers []Trigger `json:"triggers"`
}

type State struct {
	Sequence int64    `json:"sequence"`
	Active   []Effect `json:"active"`
}

// Event belongs to one character's ordered game-event stream. Turn events
// identify the relevant actor; other keyed events identify a specific group,
// condition, or effect. Seconds and rounds are explicitly advanced by callers.
type Event struct {
	Sequence int64  `json:"sequence"`
	Kind     Kind   `json:"kind"`
	Key      string `json:"key"`
	Amount   int64  `json:"amount"`
}

type Ended struct {
	ID       string `json:"id"`
	SourceID string `json:"sourceId"`
	Reason   Kind   `json:"reason"`
	Key      string `json:"key"`
}

type Result struct {
	State State   `json:"state"`
	Ended []Ended `json:"ended"`
}

func validID(s string) bool {
	return s != "" && len(s) <= 256 && strings.TrimSpace(s) == s
}

func validateTrigger(t Trigger) error {
	switch t.Kind {
	case GameSeconds, Rounds:
		if t.Key == "" && t.Remaining > 0 {
			return nil
		}
	case TurnStart, TurnEnd:
		if validID(t.Key) && t.Remaining > 0 {
			return nil
		}
	case ShortRest, LongRest:
		if t.Key == "" && t.Remaining == 0 {
			return nil
		}
	case ConcentrationLost, ConditionEnded:
		if validID(t.Key) && t.Remaining == 0 {
			return nil
		}
	}
	return fmt.Errorf("invalid expiration trigger: %q", t.Kind)
}

func (s State) Validate() error {
	if s.Sequence < 0 || len(s.Active) > 1000 {
		return fmt.Errorf("invalid lifecycle state")
	}
	ids := make(map[string]bool, len(s.Active))
	for _, e := range s.Active {
		if !validID(e.ID) || !validID(e.SourceID) || ids[e.ID] || len(e.Triggers) > 16 {
			return fmt.Errorf("invalid or duplicate effect instance")
		}
		ids[e.ID] = true
		type key struct {
			kind Kind
			id   string
		}
		seen := make(map[key]bool, len(e.Triggers))
		for _, t := range e.Triggers {
			k := key{t.Kind, t.Key}
			if err := validateTrigger(t); err != nil {
				return err
			}
			if seen[k] {
				return fmt.Errorf("duplicate expiration trigger")
			}
			seen[k] = true
		}
	}
	return nil
}

func (e Event) validate() error {
	switch e.Kind {
	case GameSeconds, Rounds:
		if e.Key == "" && e.Amount > 0 {
			return nil
		}
	case TurnStart, TurnEnd:
		if validID(e.Key) && e.Amount == 1 {
			return nil
		}
	case ShortRest, LongRest:
		if e.Key == "" && e.Amount == 0 {
			return nil
		}
	case ConcentrationLost, ConditionEnded, ManualEnd:
		if validID(e.Key) && e.Amount == 0 {
			return nil
		}
	}
	return fmt.Errorf("invalid lifecycle event: %q", e.Kind)
}

// Advance applies exactly the next event without mutating its input. Even a
// no-op event advances the sequence. Atomic persistence and durable event
// receipts remain the responsibility of the application layer.
func Advance(s State, event Event) (Result, error) {
	if err := s.Validate(); err != nil {
		return Result{}, err
	}
	if err := event.validate(); err != nil {
		return Result{}, err
	}
	if s.Sequence == math.MaxInt64 || event.Sequence != s.Sequence+1 {
		return Result{}, fmt.Errorf("stale or out-of-order lifecycle event")
	}
	if event.Kind == ManualEnd {
		found := false
		for _, e := range s.Active {
			found = found || e.ID == event.Key
		}
		if !found {
			return Result{}, fmt.Errorf("unknown active effect instance")
		}
	}
	out := Result{
		State: State{Sequence: event.Sequence, Active: make([]Effect, 0, len(s.Active))},
		Ended: make([]Ended, 0),
	}
	for _, e := range s.Active {
		ended := event.Kind == ManualEnd && e.ID == event.Key
		next := Effect{ID: e.ID, SourceID: e.SourceID, Triggers: make([]Trigger, 0, len(e.Triggers))}
		for _, t := range e.Triggers {
			if t.Kind == event.Kind && t.Key == event.Key {
				if t.Remaining == 0 || event.Amount >= t.Remaining {
					ended = true
				} else {
					t.Remaining -= event.Amount
				}
			}
			next.Triggers = append(next.Triggers, t)
		}
		if ended {
			out.Ended = append(out.Ended, Ended{ID: e.ID, SourceID: e.SourceID, Reason: event.Kind, Key: event.Key})
		} else {
			out.State.Active = append(out.State.Active, next)
		}
	}
	return out, nil
}

// Package resource implements pure operations on independent finite resource pools.
package resource

import (
	"fmt"
	"strings"
)

type Kind string

const (
	SpellSlot    Kind = "spell_slot"
	PactSlot     Kind = "pact_slot"
	ClassFeature Kind = "class_feature"
	HitDie       Kind = "hit_die"
	ItemCharge   Kind = "item_charge"
	Custom       Kind = "custom"
)

// Definition identifies a resource pool and its source. ID must be unique
// within a character; collection-level uniqueness is checked by the caller.
type Definition struct {
	ID       string `json:"id"`
	SourceID string `json:"sourceId"`
	Name     string `json:"name"`
	Kind     Kind   `json:"kind"`
}

func (d Definition) Validate() error {
	if d.ID == "" || strings.TrimSpace(d.ID) != d.ID || len(d.ID) > 256 || d.SourceID == "" || strings.TrimSpace(d.SourceID) != d.SourceID || len(d.SourceID) > 256 || strings.TrimSpace(d.Name) == "" || len(d.Name) > 512 {
		return fmt.Errorf("invalid resource definition")
	}
	switch d.Kind {
	case SpellSlot, PactSlot, ClassFeature, HitDie, ItemCharge, Custom:
		return nil
	default:
		return fmt.Errorf("unknown resource kind: %q", d.Kind)
	}
}

// State contains resolved capacity and available uses. Zero capacity is valid.
type State struct {
	Capacity  int64 `json:"capacity"`
	Remaining int64 `json:"remaining"`
}

func (s State) Validate() error {
	if s.Capacity < 0 || s.Remaining < 0 || s.Remaining > s.Capacity {
		return fmt.Errorf("invalid resource state: %+v", s)
	}
	return nil
}

// Spend fails rather than silently consuming fewer uses than requested.
func (s State) Spend(amount int64) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	if amount < 0 || amount > s.Remaining {
		return State{}, fmt.Errorf("invalid resource cost: %d", amount)
	}
	s.Remaining -= amount
	return s, nil
}

// Restore caps recovery at capacity and avoids overflow.
func (s State) Restore(amount int64) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	if amount < 0 {
		return State{}, fmt.Errorf("negative recovery: %d", amount)
	}
	s.Remaining += min(amount, s.Capacity-s.Remaining)
	return s, nil
}

// SetRemaining is an explicit manual correction, not a recovery event.
func (s State) SetRemaining(remaining int64) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	if remaining < 0 || remaining > s.Capacity {
		return State{}, fmt.Errorf("remaining uses out of range: %d", remaining)
	}
	s.Remaining = remaining
	return s, nil
}

type ResizeMode uint8

const (
	PreserveRemaining ResizeMode = iota
	PreserveSpent
)

// Resize explicitly chooses what to preserve when capacity changes. It
// does not infer which policy a class feature or other source requires.
func (s State) Resize(capacity int64, mode ResizeMode) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	if capacity < 0 {
		return State{}, fmt.Errorf("negative capacity: %d", capacity)
	}
	switch mode {
	case PreserveRemaining:
		s.Remaining = min(s.Remaining, capacity)
	case PreserveSpent:
		s.Remaining = max(int64(0), capacity-(s.Capacity-s.Remaining))
	default:
		return State{}, fmt.Errorf("unknown resize mode: %d", mode)
	}
	s.Capacity = capacity
	return s, nil
}

// Pool pairs metadata with the mutable-in-play value. Operations on State
// are value-based and leave the original state unchanged.
type Pool struct {
	Definition Definition `json:"definition"`
	State      State      `json:"state"`
}

func (p Pool) Validate() error {
	if err := p.Definition.Validate(); err != nil {
		return err
	}
	return p.State.Validate()
}

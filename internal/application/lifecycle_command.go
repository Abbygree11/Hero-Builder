package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// LifecycleCommand identifies a single event and the expected document revision.
// It is an internal application contract, not an HTTP request DTO.
type LifecycleCommand struct {
	OperationID      string
	ExpectedRevision int64
	Schema           int
	Profile          ruleset.Ref
	Event            lifecycle.Event
}

// ExecuteLifecycle is for trusted application callers only. The caller must
// establish event eligibility and resolve resize policies from applicable rules,
// not forward arbitrary client policies. This does not execute a rest itself.
// The exact event and resolved policies are included in the operation hash.
func (s *Service) ExecuteLifecycle(ctx context.Context, owner, id string, c LifecycleCommand, resolved character.ResizePolicies) (Result, error) {
	return s.executeLifecycle(ctx, owner, id, c, resolved, false)
}

// ExecuteManualLifecycle accepts owner-confirmed time/round advances and
// manual endings of temporary instances. No resize policy is inferred for an
// unknown mechanic: a change in HP maximum or pool capacity fails closed.
func (s *Service) ExecuteManualLifecycle(ctx context.Context, owner, id string, c LifecycleCommand) (Result, error) {
	if err := validateManualLifecycle(c); err != nil {
		return Result{}, err
	}
	return s.executeLifecycle(ctx, owner, id, c, character.ResizePolicies{}, true)
}

func validateManualLifecycle(c LifecycleCommand) error {
	if c.Profile != ruleset.DevelopmentRef() || c.Schema != character.SchemaVersion || !validID(c.OperationID) || c.ExpectedRevision < 1 || c.Event.Sequence < 1 {
		return ErrInvalid
	}
	switch c.Event.Kind {
	case lifecycle.GameSeconds, lifecycle.Rounds:
		if c.Event.Key == "" && c.Event.Amount > 0 {
			return nil
		}
	case lifecycle.ManualEnd:
		if validID(c.Event.Key) && c.Event.Amount == 0 {
			return nil
		}
	}
	return ErrInvalid
}

func (s *Service) executeLifecycle(ctx context.Context, owner, id string, c LifecycleCommand, resolved character.ResizePolicies, manual bool) (Result, error) {
	if !validID(owner) || !validID(id) || !validID(c.OperationID) || c.ExpectedRevision < 1 || c.Schema != character.SchemaVersion || c.Event.Sequence < 1 {
		return Result{}, ErrInvalid
	}
	if _, err := ruleset.RequireEngine(c.Profile); err != nil {
		return Result{}, ErrInvalid
	}
	if c.Event.Key != "" && !validID(c.Event.Key) {
		return Result{}, ErrInvalid
	}
	if len(resolved.Resources) > 10000 {
		return Result{}, ErrInvalid
	}
	for key := range resolved.Resources {
		if !validID(key) {
			return Result{}, ErrInvalid
		}
	}
	// Copy the trusted selection once, so hashing and application use the same
	// values. Normalize empty resource selections.
	policies := resolved
	if policies.HP != nil {
		mode := *policies.HP
		policies.HP = &mode
	}
	policies.Resources = maps.Clone(resolved.Resources)
	if len(policies.Resources) == 0 {
		policies.Resources = nil
	}
	payload, err := json.Marshal(struct {
		Command  LifecycleCommand
		Policies character.ResizePolicies
	}{Command: c, Policies: policies})
	if err != nil {
		return Result{}, err
	}
	domain := "lifecycle:"
	if manual {
		domain = "manual-lifecycle:"
	}
	op := Operation{ID: c.OperationID, ExpectedRevision: c.ExpectedRevision, Hash: sha256.Sum256(append([]byte(domain), payload...))}
	return decode(s.store.Execute(ctx, owner, id, op, func(data []byte) ([]byte, error) {
		d, err := character.DecodeDocument(data)
		if err != nil {
			return nil, err
		}
		if d.ID != id {
			return nil, fmt.Errorf("stored character identity mismatch")
		}
		if d.Profile != c.Profile {
			return nil, ErrInvalid
		}
		if manual && c.Event.Kind == lifecycle.ManualEnd {
			for _, instance := range d.Lifecycle.State.Active {
				if instance.ID == c.Event.Key && len(instance.Triggers) == 0 {
					return nil, ErrInvalid
				}
			}
		}
		next, err := character.AdvanceAndReconcile(d.Config, d.Lifecycle.State, d.Lifecycle.Bindings, d.Session, c.Event, policies)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		d.Lifecycle.State = next.Calculation.Lifecycle.State
		d.Session = next.Session.After
		return character.EncodeDocument(d)
	}))
}

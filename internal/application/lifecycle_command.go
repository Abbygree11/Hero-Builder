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
	op := Operation{ID: c.OperationID, ExpectedRevision: c.ExpectedRevision, Hash: sha256.Sum256(append([]byte("lifecycle:"), payload...))}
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
		next, err := character.AdvanceAndReconcile(d.Config, d.Lifecycle.State, d.Lifecycle.Bindings, d.Session, c.Event, policies)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		d.Lifecycle.State = next.Calculation.Lifecycle.State
		d.Session = next.Session.After
		return character.EncodeDocument(d)
	}))
}

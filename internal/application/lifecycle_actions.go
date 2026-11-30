package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// TransitionMeta identifies an internal trusted operation on an exact revision.
type TransitionMeta struct {
	OperationID      string
	ExpectedRevision int64
	Schema           int
	Profile          ruleset.Ref
}

type ActivationCommand struct {
	Meta       TransitionMeta
	Activation character.Activation
}

type CompletedRestCommand struct {
	Meta TransitionMeta
	Rest character.CompletedRest
}

// ExecuteActivation is for trusted callers, not public input. The caller
// establishes the grant, duration, stacking rules and resize policy.
func (s *Service) ExecuteActivation(ctx context.Context, owner, id string, c ActivationCommand, policies character.ResizePolicies) (Result, error) {
	payload, err := json.Marshal(struct {
		Command  ActivationCommand
		Policies character.ResizePolicies
	}{Command: c, Policies: policies})
	if err != nil {
		return Result{}, err
	}
	return s.executeDocumentTransition(ctx, owner, id, c.Meta, "activation:", payload, func(d character.Document) (character.Document, error) {
		return character.ActivateEffect(d, c.Activation, policies)
	})
}

// ExecuteCompletedRest requires a trusted confirmation of eligibility and
// completion. It does not check the timeline or generate dice results.
func (s *Service) ExecuteCompletedRest(ctx context.Context, owner, id string, c CompletedRestCommand) (Result, error) {
	payload, err := json.Marshal(c)
	if err != nil {
		return Result{}, err
	}
	return s.executeDocumentTransition(ctx, owner, id, c.Meta, "completed-rest:", payload, func(d character.Document) (character.Document, error) {
		return character.CompleteRestWithLifecycle(d, c.Rest)
	})
}

// Callers must not mutate command inputs while the synchronous operation runs.
// The store handles revision checks and replay before invoking the transition.
func (s *Service) executeDocumentTransition(ctx context.Context, owner, id string, meta TransitionMeta, domain string, payload []byte, apply func(character.Document) (character.Document, error)) (Result, error) {
	if !validID(owner) || !validID(id) || !validID(meta.OperationID) || meta.ExpectedRevision < 1 || meta.Schema != character.SchemaVersion {
		return Result{}, ErrInvalid
	}
	if _, err := ruleset.RequireEngine(meta.Profile); err != nil {
		return Result{}, ErrInvalid
	}
	if len(payload) > character.MaxDocumentBytes {
		return Result{}, ErrInvalid
	}
	op := Operation{ID: meta.OperationID, ExpectedRevision: meta.ExpectedRevision, Hash: sha256.Sum256(append([]byte(domain), payload...))}
	return decode(s.store.Execute(ctx, owner, id, op, func(data []byte) ([]byte, error) {
		d, err := character.DecodeDocument(data)
		if err != nil {
			return nil, err
		}
		if d.ID != id {
			return nil, fmt.Errorf("stored character identity mismatch")
		}
		if d.Profile != meta.Profile {
			return nil, ErrInvalid
		}
		next, err := apply(d)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		return character.EncodeDocument(next)
	}))
}

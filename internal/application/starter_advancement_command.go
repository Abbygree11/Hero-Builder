package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterAdvancementCommand struct {
	OperationID      string
	ExpectedRevision int64
	Profile          ruleset.Ref
	Change           character.StarterLevelChange
}

// ExecuteStarterAdvancementForVerification is internal only. The caller
// confirms advancement eligibility and resolves explicit resize policies.
func (s *Service) ExecuteStarterAdvancementForVerification(ctx context.Context, owner, id string, c StarterAdvancementCommand) (Result, error) {
	if !builderID(owner) || !builderID(id) || !builderID(c.OperationID) || c.ExpectedRevision < 1 {
		return Result{}, ErrInvalid
	}
	payload, err := json.Marshal(c)
	if err != nil || len(payload) > 64<<10 || !validAPIJSON(payload) {
		return Result{}, ErrInvalid
	}
	var command StarterAdvancementCommand
	if err := json.Unmarshal(payload, &command); err != nil {
		return Result{}, ErrInvalid
	}
	op := Operation{ID: command.OperationID, ExpectedRevision: command.ExpectedRevision, Hash: sha256.Sum256(append([]byte("starter-advancement:"), payload...))}
	r, err := s.store.Execute(ctx, owner, id, op, func(data []byte) ([]byte, error) {
		d, err := character.DecodeDocument(data)
		if err != nil {
			return nil, err
		}
		if d.Schema != character.BuilderDocumentSchema || d.Starter == nil || d.ID != id || d.Profile != command.Profile {
			return nil, ErrInvalid
		}
		next, err := character.ApplyStarterAdvancement(d, command.Change)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		b, err := character.EncodeDocument(next)
		if err != nil || !validAPIJSON(b) {
			return nil, ErrInvalid
		}
		return b, nil
	})
	return starterVerificationResult(r, err, id)
}

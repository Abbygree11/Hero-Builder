package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// StarterRollCommand is a personal free-form roll, not a rules-authorized
// check or an action/resource expenditure. Faces nil requests digital dice.
type StarterRollCommand struct {
	OperationID      string
	ExpectedRevision int64
	Profile          ruleset.Ref
	Request          roll.Request
	Faces            *roll.Faces
}

func (s *Service) ExecuteStarterRollForVerification(ctx context.Context, owner, id string, c StarterRollCommand) (Result, error) {
	return s.executeStarterRoll(ctx, owner, id, c, roll.RandomFace)
}

func (s *Service) executeStarterRoll(ctx context.Context, owner, id string, c StarterRollCommand, rng roll.RNG) (Result, error) {
	if !builderID(owner) || !builderID(id) || !builderID(c.OperationID) || c.ExpectedRevision < 1 || c.Faces == nil && rng == nil {
		return Result{}, ErrInvalid
	}
	if err := c.Request.Validate(); err != nil {
		return Result{}, ErrInvalid
	}
	payload, err := json.Marshal(c)
	if err != nil || len(payload) > 64<<10 || !validAPIJSON(payload) {
		return Result{}, ErrInvalid
	}
	var command StarterRollCommand
	if err := json.Unmarshal(payload, &command); err != nil {
		return Result{}, ErrInvalid
	}
	op := Operation{ID: command.OperationID, ExpectedRevision: command.ExpectedRevision, Hash: sha256.Sum256(append([]byte("starter-roll:"), payload...))}
	r, err := s.store.Execute(ctx, owner, id, op, func(data []byte) ([]byte, error) {
		d, err := character.DecodeDocument(data)
		if err != nil {
			return nil, err
		}
		if d.Schema != character.BuilderDocumentSchema || d.Starter == nil || d.ID != id || d.Profile != command.Profile {
			return nil, ErrInvalid
		}
		draw := rng
		if command.Faces != nil {
			draw = nil
		}
		next, err := character.ApplyStarterFreeRoll(d, command.Request, command.Faces, draw)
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

package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterInventoryCommand struct {
	OperationID      string
	ExpectedRevision int64
	Profile          ruleset.Ref
	Change           character.StarterInventoryChange
}

// ExecuteStarterInventoryForVerification derives a stable owned-instance
// ID from the operation ID. The trusted caller confirms the transaction
// price or free grant. No public shop endpoint or automatic market exists.
func (s *Service) ExecuteStarterInventoryForVerification(ctx context.Context, owner, id string, c StarterInventoryCommand) (Result, error) {
	if !builderID(owner) || !builderID(id) || !builderID(c.OperationID) || c.ExpectedRevision < 1 {
		return Result{}, ErrInvalid
	}
	payload, err := json.Marshal(c)
	if err != nil || len(payload) > 64<<10 || !validAPIJSON(payload) {
		return Result{}, ErrInvalid
	}
	var command StarterInventoryCommand
	if err := json.Unmarshal(payload, &command); err != nil {
		return Result{}, ErrInvalid
	}
	instanceID := ""
	if command.Change.Acquire != nil || command.Change.Custom != nil && command.Change.Custom.InstanceID == "" {
		digest := sha256.Sum256([]byte("acquired:" + command.OperationID))
		instanceID = "acquired:" + hex.EncodeToString(digest[:])
	}
	op := Operation{ID: command.OperationID, ExpectedRevision: command.ExpectedRevision, Hash: sha256.Sum256(append([]byte("starter-inventory:"), payload...))}
	r, err := s.store.Execute(ctx, owner, id, op, func(data []byte) ([]byte, error) {
		d, err := character.DecodeDocument(data)
		if err != nil {
			return nil, err
		}
		if d.Schema != character.BuilderDocumentSchema || d.Starter == nil || d.ID != id || d.Profile != command.Profile {
			return nil, ErrInvalid
		}
		next, err := character.ApplyStarterInventoryWithRNG(d, command.Change, instanceID, roll.RandomFace)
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

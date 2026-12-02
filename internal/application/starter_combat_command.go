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

type StarterCombatCommand struct {
	OperationID      string
	ExpectedRevision int64
	Profile          ruleset.Ref
	Life             *character.StarterLifeChange
	Weapon           *character.StarterWeaponChange
	ConfirmWeapon    *character.StarterWeaponConfirmation `json:",omitempty"`

	Digital bool `json:"Digital,omitempty"`
}

// ExecuteStarterCombatForVerification uses existing aggregate receipts.
// Neither the caller's target snapshot nor the historical roll authorizes
// mutation of another aggregate. No public gameplay routes are registered.
func (s *Service) ExecuteStarterCombatForVerification(ctx context.Context, owner, id string, c StarterCombatCommand) (Result, error) {
	return s.executeStarterCombat(ctx, owner, id, c, roll.RandomFace)
}

func (s *Service) executeStarterCombat(ctx context.Context, owner, id string, c StarterCombatCommand, rng roll.RNG) (Result, error) {
	count := 0
	for _, present := range []bool{c.Life != nil, c.Weapon != nil, c.ConfirmWeapon != nil} {
		if present {
			count++
		}
	}
	if !builderID(owner) || !builderID(id) || !builderID(c.OperationID) || c.ExpectedRevision < 1 || count != 1 {
		return Result{}, ErrInvalid
	}
	if c.Digital && (rng == nil || c.ConfirmWeapon != nil || c.Life != nil && c.Life.DeathSave == nil) {
		return Result{}, ErrInvalid
	}
	payload, err := json.Marshal(c)
	if err != nil || len(payload) > 64<<10 || !validAPIJSON(payload) {
		return Result{}, ErrInvalid
	}
	var command StarterCombatCommand
	if err := json.Unmarshal(payload, &command); err != nil {
		return Result{}, ErrInvalid
	}
	op := Operation{ID: command.OperationID, ExpectedRevision: command.ExpectedRevision, Hash: sha256.Sum256(append([]byte("starter-combat:"), payload...))}
	r, err := s.store.Execute(ctx, owner, id, op, func(data []byte) ([]byte, error) {
		d, err := character.DecodeDocument(data)
		if err != nil {
			return nil, err
		}
		if d.Schema != character.BuilderDocumentSchema || d.Starter == nil || d.ID != id || d.Profile != command.Profile {
			return nil, ErrInvalid
		}
		var next character.Document
		switch {
		case command.Life != nil && command.Life.Damage != nil:
			next, err = character.ApplyStarterDamage(d, *command.Life, rng)
		case command.Life != nil && command.Digital:
			next, err = character.ApplyStarterDigitalDeathSave(d, *command.Life, rng)
		case command.Life != nil:
			next, err = character.ApplyStarterLife(d, *command.Life)
		case command.ConfirmWeapon != nil:
			next, err = character.ApplyStarterWeaponConfirmation(d, *command.ConfirmWeapon)
		case command.Digital:
			next, err = character.ApplyStarterDigitalWeaponAttack(d, *command.Weapon, rng)
		default:
			next, err = character.ApplyStarterWeaponAttack(d, *command.Weapon)
		}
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

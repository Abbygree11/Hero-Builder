package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Verification commands are trusted internal integration hooks. They are
// deliberately not registered as HTTP routes and do not enable a profile.
// The eventual public gameplay service must check its own readiness gate.
type StarterVerificationKind string

const (
	InitializeStarter StarterVerificationKind = "initialize"
	StarterManualHP   StarterVerificationKind = "manual_hp"
	StarterSecondWind StarterVerificationKind = "second_wind"
)

type StarterVerificationCommand struct {
	OperationID      string
	ExpectedRevision int64
	Profile          ruleset.Ref
	Kind             StarterVerificationKind
	Value            int64
	Face             int
	Eligible         bool

	ShiftDistance int `json:",omitempty"`
}

func (c StarterVerificationCommand) validate() error {
	if !builderID(c.OperationID) || c.ExpectedRevision < 1 || c.ShiftDistance < 0 || c.Kind != StarterSecondWind && c.ShiftDistance != 0 {
		return ErrInvalid
	}
	if _, err := ruleset.Resolve(c.Profile); err != nil || (c.Profile.Edition != ruleset.DnD2014 && c.Profile.Edition != ruleset.DnD2024) {
		return ErrInvalid
	}
	switch c.Kind {
	case InitializeStarter:
		if c.Value != 0 || c.Face != 0 || c.Eligible {
			return ErrInvalid
		}
	case StarterManualHP:
		if c.Value < 0 || c.Face != 0 || c.Eligible {
			return ErrInvalid
		}
	case StarterSecondWind:
		if c.Value != 0 || c.Face < 1 || c.Face > 10 || !c.Eligible {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	return nil
}

func starterVerificationResult(r Record, err error, id string) (Result, error) {
	out, err := decode(r, err)
	if err != nil {
		return Result{}, err
	}
	if out.Document.Schema != character.BuilderDocumentSchema || out.Document.Starter == nil || out.Document.ID != id {
		return Result{}, ErrNotFound
	}
	return out, nil
}

func (s *Service) LoadStarterForVerification(ctx context.Context, owner, id string) (Result, error) {
	if !builderID(owner) || !builderID(id) {
		return Result{}, ErrInvalid
	}
	r, err := s.store.Load(ctx, owner, id)
	return starterVerificationResult(r, err, id)
}

func (s *Service) ExecuteStarterForVerification(ctx context.Context, owner, id string, c StarterVerificationCommand) (Result, error) {
	if !builderID(owner) || !builderID(id) {
		return Result{}, ErrInvalid
	}
	if err := c.validate(); err != nil {
		return Result{}, err
	}
	payload, err := json.Marshal(c)
	if err != nil {
		return Result{}, err
	}
	op := Operation{ID: c.OperationID, ExpectedRevision: c.ExpectedRevision, Hash: sha256.Sum256(append([]byte("starter-verification:"), payload...))}
	r, err := s.store.Execute(ctx, owner, id, op, func(data []byte) ([]byte, error) {
		d, err := character.DecodeDocument(data)
		if err != nil {
			return nil, err
		}
		if d.Schema != character.BuilderDocumentSchema || d.ID != id || d.Profile != c.Profile {
			return nil, ErrInvalid
		}
		var next character.Document
		switch c.Kind {
		case InitializeStarter:
			next, err = character.InitializeStarterDocument(d)
		case StarterManualHP:
			next, err = character.ApplyStarterManualHP(d, c.Value)
		case StarterSecondWind:
			next, err = character.ApplyStarterSecondWindWithShift(d, c.Face, c.Eligible, c.ShiftDistance)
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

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

type starterResourceCorrection struct {
	PoolID    string
	Remaining int64
}

type starterTextChange struct {
	Field string
	Text  string
}

type starterPersonalCommand struct {
	ChampionCriticalMove *character.StarterChampionCriticalMove `json:",omitempty"`

	HeroicInspiration *character.StarterHeroicInspirationUse `json:",omitempty"`

	TacticalMind *character.StarterTacticalMindUse `json:",omitempty"`

	OperationID      string
	ExpectedRevision int64
	Profile          ruleset.Ref
	Check            *character.StarterCheckRoll
	Correction       *starterResourceCorrection
	Text             *starterTextChange           `json:"Text,omitempty"`
	SaveReroll       *character.StarterSaveReroll `json:",omitempty"`
}

func (s *Service) executeStarterPersonal(ctx context.Context, owner, id string, c starterPersonalCommand, rng roll.RNG) (Result, error) {
	count := 0
	for _, present := range []bool{c.Check != nil, c.Correction != nil, c.Text != nil, c.SaveReroll != nil, c.TacticalMind != nil, c.HeroicInspiration != nil, c.ChampionCriticalMove != nil} {
		if present {
			count++
		}
	}
	if !builderID(owner) || !builderID(id) || !builderID(c.OperationID) || c.ExpectedRevision < 1 || count != 1 {
		return Result{}, ErrInvalid
	}
	payload, err := json.Marshal(c)
	if err != nil || len(payload) > 64<<10 || !validAPIJSON(payload) {
		return Result{}, ErrInvalid
	}
	var command starterPersonalCommand
	if err := json.Unmarshal(payload, &command); err != nil {
		return Result{}, ErrInvalid
	}
	op := Operation{ID: command.OperationID, ExpectedRevision: command.ExpectedRevision, Hash: sha256.Sum256(append([]byte("starter-personal:"), payload...))}
	r, err := s.store.Execute(ctx, owner, id, op, func(data []byte) ([]byte, error) {
		d, err := character.DecodeDocument(data)
		if err != nil {
			return nil, err
		}
		if d.Schema != character.BuilderDocumentSchema || d.Starter == nil || d.ID != id || d.Profile != command.Profile {
			return nil, ErrInvalid
		}
		var next character.Document
		if command.Check != nil {
			next, err = character.ApplyStarterCheckRoll(d, *command.Check, rng)
		} else if command.ChampionCriticalMove != nil {
			next, err = character.ApplyStarterChampionCriticalMove(d, *command.ChampionCriticalMove)
		} else if command.HeroicInspiration != nil {
			next, err = character.ApplyStarterHeroicInspiration(d, *command.HeroicInspiration, rng)
		} else if command.TacticalMind != nil {
			next, err = character.ApplyStarterTacticalMind(d, *command.TacticalMind, rng)
		} else if command.SaveReroll != nil {
			next, err = character.ApplyStarterSaveReroll(d, *command.SaveReroll, rng)
		} else if command.Correction != nil {
			next, err = character.ApplyStarterResourceCorrection(d, command.Correction.PoolID, command.Correction.Remaining)
		} else {
			next, err = character.ApplyStarterPersonalDetails(d, command.Text.Field, command.Text.Text)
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

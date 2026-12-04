package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// StarterSessionCommand is a trusted internal verification contract. Exactly
// one payload is accepted. A separate hash domain preserves the existing
// initialization/HP/Second Wind receipt semantics.
type StarterSessionCommand struct {
	WildShape *character.StarterWildShapeUse `json:",omitempty"`

	OperationID      string
	ExpectedRevision int64
	Profile          ruleset.Ref
	Tracking         *action.Mode
	Turn             *StarterTurnCommand
	Time             *StarterTimeCommand
	Rest             *StarterRestCommand
	Stonecunning     *bool
	Cast             *StarterCastCommand

	EndTurn         *bool                                     `json:"EndTurn,omitempty"`
	SelfRestoration string                                    `json:",omitempty"`
	RageActivity    bool                                      `json:",omitempty"`
	ManualSpend     *character.StarterManualSpend             `json:"ManualSpend,omitempty"`
	EndEffect       *string                                   `json:",omitempty"`
	Incapacitated   *bool                                     `json:",omitempty"`
	Condition       *character.StarterPersonalConditionChange `json:",omitempty"`
	Exhaustion      *int                                      `json:",omitempty"`
	EffectSave      *character.StarterEffectSaveUse           `json:",omitempty"`
	PersonalAbility *character.StarterPersonalAbilityChange   `json:",omitempty"`
	CatalogAbility  *character.StarterCatalogAbilityUse       `json:",omitempty"`
}

type StarterTurnCommand struct {
	Sequence int64
	Owner    string // Empty means the current character's own turn.
	Movement int
}

type StarterTimeCommand struct {
	Sequence int64
	Seconds  int64
	Rounds   int64 `json:",omitempty"`
}

type StarterRestCommand struct {
	Completed character.ConfirmedStarterRest
	Sequence  int64
	Seconds   int64
}

type StarterCastCommand struct {
	AccessID string
	PoolID   string
	Gate     action.Gate
	Self     bool                      `json:",omitempty"`
	Effect   character.StarterSpellUse `json:",omitzero"`
}

func (c StarterSessionCommand) validate() error {
	if !builderID(c.OperationID) || c.ExpectedRevision < 1 {
		return ErrInvalid
	}
	if _, err := ruleset.Resolve(c.Profile); err != nil || (c.Profile.Edition != ruleset.DnD2014 && c.Profile.Edition != ruleset.DnD2024) {
		return ErrInvalid
	}
	count := 0
	for _, present := range []bool{c.Tracking != nil, c.Turn != nil, c.Time != nil, c.Rest != nil, c.Stonecunning != nil, c.Cast != nil, c.EndTurn != nil, c.ManualSpend != nil, c.EndEffect != nil, c.Incapacitated != nil, c.Condition != nil, c.Exhaustion != nil, c.EffectSave != nil, c.PersonalAbility != nil, c.CatalogAbility != nil, c.WildShape != nil} {
		if present {
			count++
		}
	}
	if count != 1 || c.EndTurn != nil && !*c.EndTurn || (c.SelfRestoration != "" || c.RageActivity) && c.EndTurn == nil {
		return ErrInvalid
	}
	if c.Turn != nil && (c.Turn.Owner != "" && !builderID(c.Turn.Owner) || c.Turn.Sequence < 1 || c.Turn.Movement < 0) {
		return ErrInvalid
	}
	if c.Cast != nil && (!builderID(c.Cast.AccessID) || c.Cast.PoolID != "" && !builderID(c.Cast.PoolID)) {
		return ErrInvalid
	}
	return nil
}

// ExecuteStarterSessionForVerification persists only validated transitions.
// Not an HTTP handler: the caller confirms encounter/rest/cast eligibility.
func (s *Service) ExecuteStarterSessionForVerification(ctx context.Context, owner, id string, c StarterSessionCommand) (Result, error) {
	if !builderID(owner) || !builderID(id) {
		return Result{}, ErrInvalid
	}
	if err := c.validate(); err != nil {
		return Result{}, err
	}
	payload, err := json.Marshal(c)
	if err != nil || len(payload) > 64<<10 || !validAPIJSON(payload) {
		return Result{}, ErrInvalid
	}
	// The same immutable payload drives the hash and the transition.
	var command StarterSessionCommand
	if err := json.Unmarshal(payload, &command); err != nil {
		return Result{}, ErrInvalid
	}
	op := Operation{ID: command.OperationID, ExpectedRevision: command.ExpectedRevision, Hash: sha256.Sum256(append([]byte("starter-session:"), payload...))}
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
		case command.Tracking != nil:
			next, err = character.ApplyStarterTracking(d, *command.Tracking)
		case command.Turn != nil:
			turnOwner := command.Turn.Owner
			if turnOwner == "" {
				turnOwner = d.ID
			}
			next, err = character.StartStarterTurn(d, command.Turn.Sequence, turnOwner, command.Turn.Movement)
		case command.EndTurn != nil:
			next, err = character.EndStarterOwnTurnWithContext(d, command.SelfRestoration, command.RageActivity)
		case command.ManualSpend != nil:
			next, err = character.ApplyStarterManualSpend(d, *command.ManualSpend)
		case command.Time != nil:
			if command.Time.Rounds != 0 && command.Time.Seconds == 0 {
				next, err = character.AdvanceStarterRounds(d, command.Time.Sequence, command.Time.Rounds)
			} else if command.Time.Rounds == 0 {
				next, err = character.AdvanceStarterTime(d, command.Time.Sequence, command.Time.Seconds)
			} else {
				err = ErrInvalid
			}
		case command.Rest != nil:
			next, err = character.ApplyStarterRest(d, command.Rest.Completed, command.Rest.Sequence, command.Rest.Seconds)
		case command.Stonecunning != nil:
			next, err = character.ApplyStarterStonecunning(d, *command.Stonecunning)
		case command.Cast != nil:
			next, err = character.ApplyStarterSpellCast(d, command.Cast.AccessID, command.Cast.PoolID, command.Cast.Gate, command.Cast.Self, command.Cast.Effect, roll.RandomFace)
		case command.EndEffect != nil:
			next, err = character.EndStarterSpellEffect(d, *command.EndEffect)
		case command.Incapacitated != nil:
			next, err = character.SetStarterIncapacitated(d, *command.Incapacitated)
		case command.Exhaustion != nil:
			next, err = character.SetStarterExhaustion(d, *command.Exhaustion)
		case command.Condition != nil:
			next, err = character.SetStarterPersonalCondition(d, *command.Condition)
		case command.EffectSave != nil:
			next, err = character.ApplyStarterEffectSave(d, *command.EffectSave, roll.RandomFace)
		case command.PersonalAbility != nil:
			next, err = character.ApplyStarterPersonalAbility(d, *command.PersonalAbility, roll.RandomFace)
		case command.WildShape != nil:
			next, err = character.ApplyStarterWildShape(d, *command.WildShape, roll.RandomFace)
		case command.CatalogAbility != nil:
			next, err = character.ApplyStarterCatalogAbility(d, *command.CatalogAbility, roll.RandomFace)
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

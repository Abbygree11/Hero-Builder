package application

import (
	"context"
	"encoding/json"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type LifeEventKind string

const (
	DeathSave     LifeEventKind = "death_save"
	Stabilization LifeEventKind = "stabilize"
)

// LifeCommand records an owner-confirmed game outcome, not a server-generated
// roll. The selected natural face and modified total are separate.
type LifeCommand struct {
	Meta  TransitionMeta
	Kind  LifeEventKind
	Face  int
	Total int64
}

func (c LifeCommand) validate() error {
	if c.Meta.Profile != ruleset.DevelopmentRef() {
		return ErrInvalid
	}
	switch c.Kind {
	case DeathSave:
		if c.Face >= 1 && c.Face <= 20 {
			return nil
		}
	case Stabilization:
		if c.Face == 0 && c.Total == 0 {
			return nil
		}
	}
	return ErrInvalid
}

func (s *Service) ExecuteLifeEvent(ctx context.Context, owner, id string, c LifeCommand) (Result, error) {
	if err := c.validate(); err != nil {
		return Result{}, err
	}
	payload, err := json.Marshal(c)
	if err != nil {
		return Result{}, err
	}
	return s.executeDocumentTransition(ctx, owner, id, c.Meta, "life-event:", payload, func(d character.Document) (character.Document, error) {
		var err error
		switch c.Kind {
		case DeathSave:
			err = d.ConfirmDeathSave(c.Face, c.Total)
		case Stabilization:
			err = d.ConfirmStabilization()
		}
		if err != nil {
			return character.Document{}, err
		}
		return d, nil
	})
}

// Package application coordinates character commands and atomic storage.
package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

var (
	ErrInvalid        = errors.New("invalid request")
	ErrNotFound       = errors.New("character not found")
	ErrExists         = errors.New("character already exists")
	ErrOperationReuse = errors.New("operation ID reused with different content")
	ErrConflict       = errors.New("revision conflict")
)

type Conflict struct {
	Revision int64
}

func (e Conflict) Error() string { return fmt.Sprintf("revision conflict: current %d", e.Revision) }
func (e Conflict) Unwrap() error { return ErrConflict }

// Record is an independent encoded internal document and its revision.
type Record struct {
	Revision int64
	Data     []byte
}

type Operation struct {
	ID               string
	ExpectedRevision int64
	Hash             [32]byte
}

// Store must atomically persist the new record and original operation receipt.
// Owner comes from a trusted caller, never directly from an HTTP payload.
// Apply is synchronous and must not call Store recursively or publish
// external side effects. It may draw random dice for a candidate only after
// receipt and revision checks; the committed evidence is replayed verbatim.
// An aborted transaction publishes neither a result nor a receipt.
type Store interface {
	Create(ctx context.Context, owner, id string, op Operation, data []byte) (Record, error)
	Load(ctx context.Context, owner, id string) (Record, error)
	Execute(ctx context.Context, owner, id string, op Operation, apply func([]byte) ([]byte, error)) (Record, error)
}

type Service struct {
	store Store
}

func New(store Store) *Service { return &Service{store: store} }

type Result struct {
	Revision int64
	Document character.Document
}

func decode(r Record, err error) (Result, error) {
	if err != nil {
		return Result{}, err
	}
	d, err := character.DecodeDocument(r.Data)
	if err != nil {
		return Result{}, err
	}
	return Result{Revision: r.Revision, Document: d}, nil
}

func validID(s string) bool {
	return s != "" && len(s) <= 256 && strings.TrimSpace(s) == s && utf8.ValidString(s)
}

func (s *Service) Create(ctx context.Context, owner, operationID string, d character.Document) (Result, error) {
	if d.Schema != character.SchemaVersion || !validID(owner) || !validID(operationID) || !validID(d.ID) {
		return Result{}, ErrInvalid
	}
	b, err := character.EncodeDocument(d)
	if err != nil {
		return Result{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	op := Operation{ID: operationID, Hash: sha256.Sum256(append([]byte("create:"), b...))}
	return decode(s.store.Create(ctx, owner, d.ID, op, b))
}

func (s *Service) Load(ctx context.Context, owner, id string) (Result, error) {
	if !validID(owner) || !validID(id) {
		return Result{}, ErrInvalid
	}
	r, err := decode(s.store.Load(ctx, owner, id))
	if err != nil {
		return Result{}, err
	}
	if r.Document.Schema != character.SchemaVersion || r.Document.ID != id {
		return Result{}, ErrNotFound
	}
	return r, nil
}

type CommandKind string

const (
	SetCurrentHP   CommandKind = "set_current_hp"
	SetTemporaryHP CommandKind = "set_temporary_hp"
	SetRemaining   CommandKind = "set_remaining"
	SpendResource  CommandKind = "spend_resource"
)

type Command struct {
	OperationID      string
	ExpectedRevision int64
	Schema           int
	Profile          ruleset.Ref
	Kind             CommandKind
	PoolID           string
	Value            int64
}

func (c Command) validate() error {
	if !validID(c.OperationID) || c.ExpectedRevision < 1 || c.Schema != character.SchemaVersion || c.Value < 0 {
		return ErrInvalid
	}
	if _, err := ruleset.RequireEngine(c.Profile); err != nil {
		return ErrInvalid
	}
	switch c.Kind {
	case SetCurrentHP, SetTemporaryHP:
		if c.PoolID != "" {
			return ErrInvalid
		}
	case SetRemaining, SpendResource:
		if !validID(c.PoolID) {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	return nil
}

func (s *Service) Execute(ctx context.Context, owner, id string, c Command) (Result, error) {
	if !validID(owner) || !validID(id) {
		return Result{}, ErrInvalid
	}
	if err := c.validate(); err != nil {
		return Result{}, err
	}
	payload, err := json.Marshal(c)
	if err != nil {
		return Result{}, err
	}
	op := Operation{ID: c.OperationID, ExpectedRevision: c.ExpectedRevision, Hash: sha256.Sum256(append([]byte("command:"), payload...))}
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
		if err := applyCommand(&d, c); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		return character.EncodeDocument(d)
	}))
}

func applyCommand(d *character.Document, c Command) error {
	switch c.Kind {
	case SetCurrentHP:
		return d.SetManualHP(c.Value)
	case SetTemporaryHP:
		d.Session.HP.Temporary = c.Value
		return d.Session.HP.Validate()
	case SetRemaining, SpendResource:
		change := func(p *resource.Pool) error {
			var next resource.State
			var err error
			if c.Kind == SetRemaining {
				next, err = p.State.SetRemaining(c.Value)
			} else {
				next, err = p.State.Spend(c.Value)
			}
			if err == nil {
				p.State = next
			}
			return err
		}
		for i := range d.Session.HitDice {
			p := &d.Session.HitDice[i].Pool
			if p.Definition.ID == c.PoolID {
				return change(p)
			}
		}
		for i := range d.Session.Resources {
			p := &d.Session.Resources[i].Pool
			if p.Definition.ID == c.PoolID {
				return change(p)
			}
		}
	}
	return ErrInvalid
}

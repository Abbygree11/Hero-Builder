package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/character"
)

// Builder drafts use the same Store, character IDs, owner and operation
// receipts as gameplay documents. None of these methods enables gameplay.
func builderID(s string) bool {
	return validID(s) && !strings.ContainsRune(s, 0)
}

func builderResult(r Record, err error, id string) (Result, error) {
	out, err := decode(r, err)
	if err != nil {
		return Result{}, err
	}
	if out.Document.Schema != character.BuilderDocumentSchema || out.Document.Starter != nil || out.Document.ID != id {
		return Result{}, ErrNotFound
	}
	return out, nil
}

func builderBytes(id, name string, draft character.BuilderDraft) ([]byte, error) {
	d, err := character.NewBuilderDocument(id, name, draft)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	b, err := character.EncodeDocument(d)
	if err != nil || !validAPIJSON(b) {
		return nil, ErrInvalid
	}
	return b, nil
}

func (s *Service) CreateBuilderDraft(ctx context.Context, owner, operationID, id, name string, draft character.BuilderDraft) (Result, error) {
	if !builderID(owner) || !builderID(operationID) || !builderID(id) {
		return Result{}, ErrInvalid
	}
	b, err := builderBytes(id, name, draft)
	if err != nil {
		return Result{}, err
	}
	op := Operation{ID: operationID, Hash: sha256.Sum256(append([]byte("builder-create:"), b...))}
	r, err := s.store.Create(ctx, owner, id, op, b)
	return builderResult(r, err, id)
}

func (s *Service) LoadBuilderDraft(ctx context.Context, owner, id string) (Result, error) {
	if !builderID(owner) || !builderID(id) {
		return Result{}, ErrInvalid
	}
	r, err := s.store.Load(ctx, owner, id)
	return builderResult(r, err, id)
}

// ReplaceBuilderDraft replaces only a still-unfinalized draft at its expected
// revision. Profile identity is immutable; the user may edit all choices
// within that profile. Canonical bytes are captured once before the callback.
func (s *Service) ReplaceBuilderDraft(ctx context.Context, owner, operationID, id, name string, revision int64, draft character.BuilderDraft) (Result, error) {
	if !builderID(owner) || !builderID(operationID) || !builderID(id) || revision < 1 {
		return Result{}, ErrInvalid
	}
	b, err := builderBytes(id, name, draft)
	if err != nil {
		return Result{}, err
	}
	profile := draft.Progression.Profile
	payload, err := json.Marshal(struct {
		Revision int64
		Document json.RawMessage
	}{revision, b})
	if err != nil {
		return Result{}, err
	}
	op := Operation{ID: operationID, ExpectedRevision: revision, Hash: sha256.Sum256(append([]byte("builder-replace:"), payload...))}
	r, err := s.store.Execute(ctx, owner, id, op, func(data []byte) ([]byte, error) {
		current, err := character.DecodeDocument(data)
		if err != nil {
			return nil, err
		}
		if current.Schema != character.BuilderDocumentSchema || current.Starter != nil || current.ID != id {
			return nil, ErrNotFound
		}
		if current.Profile != profile {
			return nil, ErrInvalid
		}
		return b, nil
	})
	return builderResult(r, err, id)
}

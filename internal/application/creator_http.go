package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"net/http"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func (h *CharacterHTTP) registerCreatorPreview(mux *http.ServeMux) {
	mux.Handle("GET /api/v5/creator/catalog/{edition}", h.auth.Require(http.HandlerFunc(h.creatorCatalog)))
	mux.Handle("POST /api/v5/creator/preview", h.auth.Require(http.HandlerFunc(h.creatorPreview)))
	mux.Handle("POST /api/v5/creator/confirm", h.auth.Require(http.HandlerFunc(h.creatorConfirm)))
}

func (h *CharacterHTTP) creatorCatalog(w http.ResponseWriter, r *http.Request) {
	edition := ruleset.EditionID(r.PathValue("edition"))
	if r.URL.RawQuery != "" || (edition != ruleset.DnD2014 && edition != ruleset.DnD2024) {
		apiFailure(w, ErrInvalid)
		return
	}
	v, err := character.ProjectCreatorCatalog(ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion})
	if err != nil {
		apiFailure(w, err)
		return
	}
	authJSON(w, v)
}

type creatorRequest struct {
	OperationID string
	ID          string
	Name        string
	Draft       character.BuilderDraft
	Personal    character.PersonalDetails
}

func decodeCreatorRequest(raw []byte, confirm bool) (creatorRequest, error) {
	keys := []string{"version", "id", "name", "draft", "personal"}
	if confirm {
		keys = append(keys, "operationId", "confirmed")
	}
	f, err := apiObject(raw, keys...)
	if err != nil || len(f) != len(keys) || string(f["version"]) != "1" {
		return creatorRequest{}, ErrInvalid
	}
	id, e1 := apiString(f["id"])
	name, e2 := apiString(f["name"])
	draft, e3 := character.DecodeBuilderDraft(f["draft"])
	p, e4 := apiObject(f["personal"], "biography", "appearance", "notes")
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || len(p) != 3 || !apiCharacterID(id) {
		return creatorRequest{}, ErrInvalid
	}
	bio, e1 := apiString(p["biography"])
	appearance, e2 := apiString(p["appearance"])
	notes, e3 := apiString(p["notes"])
	if e1 != nil || e2 != nil || e3 != nil {
		return creatorRequest{}, ErrInvalid
	}
	c := creatorRequest{ID: id, Name: name, Draft: draft, Personal: character.PersonalDetails{Biography: bio, Appearance: appearance, Notes: notes}}
	if confirm {
		c.OperationID, err = apiString(f["operationId"])
		if err != nil || !builderID(c.OperationID) || string(f["confirmed"]) != "true" {
			return creatorRequest{}, ErrInvalid
		}
	}
	return c, nil
}

func (h *CharacterHTTP) creatorPreview(w http.ResponseWriter, r *http.Request) {
	b, ok := readAPIBody(w, r, int64(character.MaxBuilderDraftBytes)+6*int64(character.MaxPersonalTextBytes)+4096)
	if !ok {
		return
	}
	c, err := decodeCreatorRequest(b, false)
	if err != nil {
		apiFailure(w, err)
		return
	}
	v, _, err := character.PrepareCreator(c.ID, c.Name, c.Draft, c.Personal)
	if err != nil {
		apiFailure(w, ErrInvalid)
		return
	}
	authJSON(w, v)
}

// The first durable record is already initialized. Store.Create atomically
// inserts the document and its receipt; no orphan draft or double grant.
func (s *Service) createReadyStarter(ctx context.Context, owner string, c creatorRequest) (Result, error) {
	if !builderID(owner) || !builderID(c.OperationID) || !apiCharacterID(c.ID) {
		return Result{}, ErrInvalid
	}
	v, d, err := character.PrepareCreator(c.ID, c.Name, c.Draft, c.Personal)
	if err != nil || !v.Ready {
		return Result{}, ErrInvalid
	}
	b, err := character.EncodeDocument(d)
	if err != nil || !validAPIJSON(b) {
		return Result{}, ErrInvalid
	}
	// Hash the actual submitted choices, not just the normalized state.
	// An otherwise ignored input change must not reuse a receipt.
	payload, err := json.Marshal(c)
	if err != nil {
		return Result{}, ErrInvalid
	}
	op := Operation{ID: c.OperationID, Hash: sha256.Sum256(append([]byte("creator-confirm:"), payload...))}
	record, err := s.store.Create(ctx, owner, c.ID, op, b)
	return starterVerificationResult(record, err, c.ID)
}

func (h *CharacterHTTP) creatorConfirm(w http.ResponseWriter, r *http.Request) {
	owner, ok := OwnerFromContext(r.Context())
	if !ok {
		authFailure(w, ErrUnauthenticated)
		return
	}
	b, ok := readAPIBody(w, r, int64(character.MaxBuilderDraftBytes)+6*int64(character.MaxPersonalTextBytes)+4096)
	if !ok {
		return
	}
	c, err := decodeCreatorRequest(b, true)
	if err != nil {
		apiFailure(w, err)
		return
	}
	res, err := h.service.createReadyStarter(r.Context(), owner, c)
	if err != nil {
		apiFailure(w, err)
		return
	}
	v, err := character.ProjectStarterSheet(res.Document, res.Revision)
	if err != nil {
		apiError(w, 503, "service_unavailable", "")
		return
	}
	writeStarterPreview(w, v)
}

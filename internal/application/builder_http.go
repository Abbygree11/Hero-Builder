package application

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const builderWireVersion = 5

type builderRequest struct {
	OperationID string
	ID          string
	Name        string
	Revision    int64
	Draft       character.BuilderDraft
}

func decodeBuilderRequest(b []byte, replace bool) (builderRequest, error) {
	keys := []string{"version", "operationId", "name", "draft", "id"}
	if replace {
		keys[4] = "expectedRevision"
	}
	f, err := apiObject(b, keys...)
	if err != nil || len(f) != len(keys) || string(f["version"]) != strconv.Itoa(builderWireVersion) {
		return builderRequest{}, ErrInvalid
	}
	op, e1 := apiString(f["operationId"])
	name, e2 := apiString(f["name"])
	draft, e3 := character.DecodeBuilderDraft(f["draft"])
	if e1 != nil || e2 != nil || e3 != nil || !builderID(op) {
		return builderRequest{}, ErrInvalid
	}
	c := builderRequest{OperationID: op, Name: name, Draft: draft}
	if replace {
		c.Revision, err = apiDecimal(f["expectedRevision"])
		if err != nil || c.Revision < 1 {
			return builderRequest{}, ErrInvalid
		}
	} else {
		c.ID, err = apiString(f["id"])
		if err != nil || !apiCharacterID(c.ID) {
			return builderRequest{}, ErrInvalid
		}
	}
	return c, nil
}

func writeBuilderResult(w http.ResponseWriter, r Result) {
	d := r.Document
	if d.Schema != character.BuilderDocumentSchema || d.Draft == nil || d.Starter != nil {
		apiFailure(w, ErrNotFound)
		return
	}
	b, err := character.EncodeBuilderDraft(*d.Draft)
	if err != nil {
		apiError(w, 503, "service_unavailable", "")
		return
	}
	doc := struct {
		Version int             `json:"version"`
		Status  string          `json:"status"`
		Profile ruleset.Ref     `json:"profile"`
		ID      string          `json:"id"`
		Name    string          `json:"name"`
		Draft   json.RawMessage `json:"draft"`
	}{builderWireVersion, "draft", d.Profile, d.ID, d.Name, b}
	authJSON(w, struct {
		Revision string `json:"revision"`
		Document any    `json:"document"`
	}{strconv.FormatInt(r.Revision, 10), doc})
}

func (h *CharacterHTTP) createBuilder(w http.ResponseWriter, r *http.Request) {
	owner, ok := OwnerFromContext(r.Context())
	if !ok {
		authFailure(w, ErrUnauthenticated)
		return
	}
	b, ok := readAPIBody(w, r, int64(character.MaxBuilderDraftBytes)+4096)
	if !ok {
		return
	}
	c, err := decodeBuilderRequest(b, false)
	if err != nil {
		apiFailure(w, err)
		return
	}
	res, err := h.service.CreateBuilderDraft(r.Context(), owner, c.OperationID, c.ID, c.Name, c.Draft)
	if err != nil {
		apiFailure(w, err)
		return
	}
	writeBuilderResult(w, res)
}

func (h *CharacterHTTP) loadBuilder(w http.ResponseWriter, r *http.Request) {
	owner, ok := OwnerFromContext(r.Context())
	if !ok {
		authFailure(w, ErrUnauthenticated)
		return
	}
	id := r.PathValue("id")
	if !apiCharacterID(id) {
		apiFailure(w, ErrInvalid)
		return
	}
	res, err := h.service.LoadBuilderDraft(r.Context(), owner, id)
	if err != nil {
		apiFailure(w, err)
		return
	}
	writeBuilderResult(w, res)
}

func (h *CharacterHTTP) replaceBuilder(w http.ResponseWriter, r *http.Request) {
	owner, ok := OwnerFromContext(r.Context())
	if !ok {
		authFailure(w, ErrUnauthenticated)
		return
	}
	id := r.PathValue("id")
	if !apiCharacterID(id) {
		apiFailure(w, ErrInvalid)
		return
	}
	b, ok := readAPIBody(w, r, int64(character.MaxBuilderDraftBytes)+4096)
	if !ok {
		return
	}
	c, err := decodeBuilderRequest(b, true)
	if err != nil {
		apiFailure(w, err)
		return
	}
	res, err := h.service.ReplaceBuilderDraft(r.Context(), owner, c.OperationID, id, c.Name, c.Revision, c.Draft)
	if err != nil {
		apiFailure(w, err)
		return
	}
	writeBuilderResult(w, res)
}

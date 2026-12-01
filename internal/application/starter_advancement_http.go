package application

import (
	"net/http"
	"strconv"

	"github.com/Abbygree11/Hero-Builder/internal/character"
)

// Advancement planning and preview are read-only and use the exact base revision.
func (h *CharacterHTTP) previewStarterAdvancement(w http.ResponseWriter, r *http.Request) {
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
	b, ok := readAPIBody(w, r, 64<<10)
	if !ok {
		return
	}
	f, err := apiObject(b, "version", "expectedRevision", "profile", "payload")
	if err != nil || len(f) != 4 || string(f["version"]) != strconv.Itoa(starterPreviewWireVersion) {
		apiFailure(w, ErrInvalid)
		return
	}
	revision, e1 := apiDecimal(f["expectedRevision"])
	profile, e2 := decodePreviewProfile(f["profile"])
	input, e3 := previewAdvancement(f["payload"])
	if e1 != nil || revision < 1 || e2 != nil || e3 != nil {
		apiFailure(w, ErrInvalid)
		return
	}
	current, err := h.service.LoadStarterForVerification(r.Context(), owner, id)
	if err != nil {
		apiFailure(w, err)
		return
	}
	if current.Document.Profile != profile {
		apiFailure(w, ErrInvalid)
		return
	}
	if current.Revision != revision {
		apiFailure(w, Conflict{Revision: current.Revision})
		return
	}
	next, err := character.ApplyStarterAdvancement(current.Document, input)
	if err != nil {
		apiFailure(w, ErrInvalid)
		return
	}
	candidate, err := character.ProjectStarterSheet(next, revision)
	if err != nil {
		apiFailure(w, ErrInvalid)
		return
	}
	authJSON(w, struct {
		Version   int                    `json:"version"`
		Revision  string                 `json:"revision"`
		Candidate character.StarterSheet `json:"candidate"`
	}{Version: 1, Revision: strconv.FormatInt(revision, 10), Candidate: candidate})
}

func (h *CharacterHTTP) planStarterAdvancement(w http.ResponseWriter, r *http.Request) {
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
	b, ok := readAPIBody(w, r, 64<<10)
	if !ok {
		return
	}
	f, err := apiObject(b, "version", "expectedRevision", "profile", "payload")
	if err != nil || len(f) != 4 || string(f["version"]) != strconv.Itoa(starterPreviewWireVersion) {
		apiFailure(w, ErrInvalid)
		return
	}
	revision, e1 := apiDecimal(f["expectedRevision"])
	profile, e2 := decodePreviewProfile(f["profile"])
	input, e3 := previewAdvancement(f["payload"])
	payload := previewPayload(f["payload"], "confirmed", "level")
	if e1 != nil || revision < 1 || e2 != nil || e3 != nil || payload.err != nil {
		apiFailure(w, ErrInvalid)
		return
	}
	current, err := h.service.LoadStarterForVerification(r.Context(), owner, id)
	if err != nil {
		apiFailure(w, err)
		return
	}
	if current.Document.Profile != profile {
		apiFailure(w, ErrInvalid)
		return
	}
	if current.Revision != revision {
		apiFailure(w, Conflict{Revision: current.Revision})
		return
	}
	plan, err := character.ProjectStarterAdvancementPlan(current.Document, input.Level)
	if err != nil {
		apiFailure(w, ErrInvalid)
		return
	}
	authJSON(w, struct {
		Version  int                            `json:"version"`
		Revision string                         `json:"revision"`
		Plan     character.SheetAdvancementPlan `json:"plan"`
	}{Version: 1, Revision: strconv.FormatInt(revision, 10), Plan: plan})
}

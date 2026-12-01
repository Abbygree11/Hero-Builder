package application

import (
	"net/http"
	"strconv"

	"github.com/Abbygree11/Hero-Builder/internal/character"
)

// Return a candidate at the current revision, not a persisted sheet.
// The normal command repeats the same transition inside the receipt guard.
func (h *CharacterHTTP) previewStarterRest(w http.ResponseWriter, r *http.Request) {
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
	input, e3 := previewRest(f["payload"])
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
	next, err := character.ApplyStarterRest(current.Document, input.Completed, input.Sequence, input.Seconds)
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

package application

import (
	"net/http"
	"strconv"

	"github.com/Abbygree11/Hero-Builder/internal/character"
)

// A preview is an owner-scoped read at an exact revision, not a reservation
// or permission token. Execution always recalculates inside Store.Execute.
func (h *CharacterHTTP) previewStarterWeapon(w http.ResponseWriter, r *http.Request) {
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
	input, digital, e3 := previewWeapon(f["payload"])
	if e1 != nil || revision < 1 || e2 != nil || e3 != nil || !digital {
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
	view, err := character.ProjectStarterWeapon(current.Document, revision, input)
	if err != nil {
		apiFailure(w, ErrInvalid)
		return
	}
	authJSON(w, view)
}

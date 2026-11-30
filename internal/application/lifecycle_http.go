package application

import (
	"net/http"
	"strconv"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
)

func decodeLifecycleEvent(b []byte) (LifecycleCommand, error) {
	f, err := apiObject(b, "operationId", "expectedRevision", "version", "profile", "event")
	if err != nil || string(f["version"]) != strconv.Itoa(character.WireVersion) {
		return LifecycleCommand{}, ErrInvalid
	}
	op, e1 := apiString(f["operationId"])
	rev, e2 := apiDecimal(f["expectedRevision"])
	profile, e3 := decodeAPIProfile(f["profile"])
	ev, e4 := apiObject(f["event"], "sequence", "kind", "key", "amount")
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
		return LifecycleCommand{}, ErrInvalid
	}
	seq, e1 := apiDecimal(ev["sequence"])
	kind, e2 := apiString(ev["kind"])
	key, e3 := apiString(ev["key"])
	amount, e4 := apiDecimal(ev["amount"])
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
		return LifecycleCommand{}, ErrInvalid
	}
	c := LifecycleCommand{
		OperationID: op, ExpectedRevision: rev, Schema: character.SchemaVersion, Profile: profile,
		Event: lifecycle.Event{Sequence: seq, Kind: lifecycle.Kind(kind), Key: key, Amount: amount},
	}
	if err := validateManualLifecycle(c); err != nil {
		return LifecycleCommand{}, err
	}
	return c, nil
}

func (h *CharacterHTTP) executeLifecycleEvent(w http.ResponseWriter, r *http.Request) {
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
	b, ok := readAPIBody(w, r, 16384)
	if !ok {
		return
	}
	c, err := decodeLifecycleEvent(b)
	if err != nil {
		apiFailure(w, err)
		return
	}
	res, err := h.service.ExecuteManualLifecycle(r.Context(), owner, id, c)
	if err != nil {
		apiFailure(w, err)
		return
	}
	writeAPIResult(w, res)
}

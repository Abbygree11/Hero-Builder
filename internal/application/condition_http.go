package application

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func decodeTransitionMeta(f map[string]json.RawMessage) (TransitionMeta, error) {
	if string(f["version"]) != strconv.Itoa(character.WireVersion) {
		return TransitionMeta{}, ErrInvalid
	}
	op, e1 := apiString(f["operationId"])
	rev, e2 := apiDecimal(f["expectedRevision"])
	profile, e3 := decodeAPIProfile(f["profile"])
	if e1 != nil || e2 != nil || e3 != nil || !validID(op) || rev < 1 || profile != ruleset.DevelopmentRef() {
		return TransitionMeta{}, ErrInvalid
	}
	return TransitionMeta{OperationID: op, ExpectedRevision: rev, Schema: character.SchemaVersion, Profile: profile}, nil
}

func decodeLifeEvent(b []byte) (LifeCommand, error) {
	f, err := apiObject(b, "operationId", "expectedRevision", "version", "profile", "kind", "face", "total")
	if err != nil {
		return LifeCommand{}, err
	}
	meta, e1 := decodeTransitionMeta(f)
	kind, e2 := apiString(f["kind"])
	if e1 != nil || e2 != nil {
		return LifeCommand{}, ErrInvalid
	}
	c := LifeCommand{Meta: meta, Kind: LifeEventKind(kind)}
	switch c.Kind {
	case DeathSave:
		face, e1 := apiSmallInt(f["face"])
		total, e2 := apiDecimal(f["total"])
		if e1 != nil || e2 != nil {
			return LifeCommand{}, ErrInvalid
		}
		c.Face, c.Total = face, total
	case Stabilization:
		if f["face"] != nil || f["total"] != nil {
			return LifeCommand{}, ErrInvalid
		}
	}
	if err := c.validate(); err != nil {
		return LifeCommand{}, err
	}
	return c, nil
}

func apiSmallInt(raw json.RawMessage) (int, error) {
	n, err := strconv.ParseInt(string(raw), 10, 32)
	if err != nil || strconv.FormatInt(n, 10) != string(raw) {
		return 0, ErrInvalid
	}
	return int(n), nil
}

func apiArray(raw json.RawMessage) ([]json.RawMessage, error) {
	var out []json.RawMessage
	if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &out) != nil || len(out) > 1000 {
		return nil, ErrInvalid
	}
	for _, entry := range out {
		if bytes.Equal(entry, []byte("null")) {
			return nil, ErrInvalid
		}
	}
	return out, nil
}

// decodeCompletedRest accepts a completed-rest report from the owner, with
// explicit roll faces and recovery choices; no client policy or allocation.
func decodeCompletedRest(b []byte) (CompletedRestCommand, error) {
	f, err := apiObject(b, "operationId", "expectedRevision", "version", "profile", "sequence", "kind", "rolls", "inputs")
	if err != nil {
		return CompletedRestCommand{}, err
	}
	meta, e1 := decodeTransitionMeta(f)
	seq, e2 := apiDecimal(f["sequence"])
	kind, e3 := apiString(f["kind"])
	rolls, e4 := apiArray(f["rolls"])
	inputs, e5 := apiArray(f["inputs"])
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || e5 != nil || seq < 1 {
		return CompletedRestCommand{}, ErrInvalid
	}
	r := character.CompletedRest{Sequence: seq, Event: resource.Event(kind)}
	if r.Event != resource.ShortRest && r.Event != resource.LongRest || r.Event == resource.LongRest && len(rolls) != 0 {
		return CompletedRestCommand{}, ErrInvalid
	}
	for _, raw := range rolls {
		row, err := apiObject(raw, "poolId", "face")
		if err != nil {
			return CompletedRestCommand{}, err
		}
		id, e1 := apiString(row["poolId"])
		face, e2 := apiSmallInt(row["face"])
		if e1 != nil || e2 != nil || !validID(id) || face < 1 {
			return CompletedRestCommand{}, ErrInvalid
		}
		r.Rolls = append(r.Rolls, rest.HitDieRoll{PoolID: id, Face: face})
	}
	if len(inputs) > 0 {
		r.Inputs = make(map[string]resource.RecoveryInput, len(inputs))
	}
	for _, raw := range inputs {
		row, err := apiObject(raw, "poolId", "faces", "choice")
		if err != nil {
			return CompletedRestCommand{}, err
		}
		id, err := apiString(row["poolId"])
		if err != nil || !validID(id) || (row["faces"] == nil) == (row["choice"] == nil) {
			return CompletedRestCommand{}, ErrInvalid
		}
		if _, exists := r.Inputs[id]; exists {
			return CompletedRestCommand{}, ErrInvalid
		}
		var in resource.RecoveryInput
		if row["choice"] != nil {
			choice, err := apiDecimal(row["choice"])
			if err != nil || choice < 0 {
				return CompletedRestCommand{}, ErrInvalid
			}
			in.Choice = &choice
		} else {
			faces, err := apiArray(row["faces"])
			if err != nil || len(faces) == 0 {
				return CompletedRestCommand{}, ErrInvalid
			}
			for _, raw := range faces {
				face, err := apiSmallInt(raw)
				if err != nil || face < 1 {
					return CompletedRestCommand{}, ErrInvalid
				}
				in.Faces = append(in.Faces, face)
			}
		}
		r.Inputs[id] = in
	}
	return CompletedRestCommand{Meta: meta, Rest: r}, nil
}

func (h *CharacterHTTP) executeLifeEvent(w http.ResponseWriter, r *http.Request) {
	owner, id, b, ok := readConditionCommand(w, r)
	if !ok {
		return
	}
	c, err := decodeLifeEvent(b)
	if err != nil {
		apiFailure(w, err)
		return
	}
	res, err := h.service.ExecuteLifeEvent(r.Context(), owner, id, c)
	if err != nil {
		apiFailure(w, err)
		return
	}
	writeAPIResult(w, res)
}

func (h *CharacterHTTP) executeRest(w http.ResponseWriter, r *http.Request) {
	owner, id, b, ok := readConditionCommand(w, r)
	if !ok {
		return
	}
	c, err := decodeCompletedRest(b)
	if err != nil {
		apiFailure(w, err)
		return
	}
	// The owner confirms completion for this standalone character; the engine
	// validates recovery inputs but does not enforce a campaign timeline.
	res, err := h.service.ExecuteCompletedRest(r.Context(), owner, id, c)
	if err != nil {
		apiFailure(w, err)
		return
	}
	writeAPIResult(w, res)
}

func readConditionCommand(w http.ResponseWriter, r *http.Request) (string, string, []byte, bool) {
	owner, ok := OwnerFromContext(r.Context())
	if !ok {
		authFailure(w, ErrUnauthenticated)
		return "", "", nil, false
	}
	id := r.PathValue("id")
	if !apiCharacterID(id) {
		apiFailure(w, ErrInvalid)
		return "", "", nil, false
	}
	b, ok := readAPIBody(w, r, 16384)
	return owner, id, b, ok
}

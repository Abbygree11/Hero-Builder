package application

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"unicode/utf8"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// CharacterHTTP only exposes the currently implemented character commands.
// Authentication and CSRF checks are mandatory at registration.
type CharacterHTTP struct {
	service *Service
	auth    *AuthHTTP
}

func NewCharacterHTTP(service *Service, auth *AuthHTTP) (*CharacterHTTP, error) {
	if service == nil || auth == nil {
		return nil, ErrInvalid
	}
	return &CharacterHTTP{service: service, auth: auth}, nil
}

func (h *CharacterHTTP) Register(mux *http.ServeMux) {
	mux.Handle("POST /api/v5/characters", h.auth.Require(http.HandlerFunc(h.createBuilder)))
	mux.Handle("GET /api/v5/characters/{id}", h.auth.Require(http.HandlerFunc(h.loadBuilder)))
	mux.Handle("PUT /api/v5/characters/{id}/draft", h.auth.Require(http.HandlerFunc(h.replaceBuilder)))
	mux.Handle("POST /api/v4/characters", h.auth.Require(http.HandlerFunc(h.create)))
	mux.Handle("GET /api/v4/characters/{id}", h.auth.Require(http.HandlerFunc(h.load)))
	mux.Handle("POST /api/v4/characters/{id}/commands", h.auth.Require(http.HandlerFunc(h.execute)))
	mux.Handle("POST /api/v4/characters/{id}/lifecycle-events", h.auth.Require(http.HandlerFunc(h.executeLifecycleEvent)))
	mux.Handle("POST /api/v4/characters/{id}/life-events", h.auth.Require(http.HandlerFunc(h.executeLifeEvent)))
	mux.Handle("POST /api/v4/characters/{id}/rests", h.auth.Require(http.HandlerFunc(h.executeRest)))
}

func apiError(w http.ResponseWriter, status int, code, revision string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	authJSON(w, map[string]string{"code": code, "currentRevision": revision})
}

func apiFailure(w http.ResponseWriter, err error) {
	var conflict Conflict
	switch {
	case errors.As(err, &conflict):
		apiError(w, 409, "revision_conflict", strconv.FormatInt(conflict.Revision, 10))
	case errors.Is(err, ErrOperationReuse):
		apiError(w, 409, "operation_reuse", "")
	case errors.Is(err, ErrExists):
		apiError(w, 409, "character_exists", "")
	case errors.Is(err, ErrNotFound):
		apiError(w, 404, "not_found", "")
	case errors.Is(err, ErrInvalid):
		apiError(w, 400, "invalid_request", "")
	default:
		apiError(w, 503, "service_unavailable", "")
	}
}

// A URL-safe character ID avoids ambiguous routing and path normalization.
// Existing domain validation is still applied by Service.
func apiCharacterID(id string) bool {
	if len(id) == 0 || len(id) > 256 {
		return false
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// encoding/json replaces malformed escaped UTF-16 with U+FFFD. Reject it
// before decoding; reject NUL too because PostgreSQL JSONB cannot store it.
// json.Valid guarantees the escape syntax and bounds used below.
func validAPIJSON(b []byte) bool {
	if !utf8.Valid(b) || !json.Valid(b) {
		return false
	}
	for i := 0; i < len(b); i++ {
		if b[i] != '\\' {
			continue
		}
		i++
		if b[i] != 'u' {
			continue
		}
		n, _ := strconv.ParseUint(string(b[i+1:i+5]), 16, 16)
		i += 4
		switch {
		case n == 0 || n >= 0xdc00 && n <= 0xdfff:
			return false
		case n >= 0xd800 && n <= 0xdbff:
			if i+6 >= len(b) || b[i+1] != '\\' || b[i+2] != 'u' {
				return false
			}
			low, err := strconv.ParseUint(string(b[i+3:i+7]), 16, 16)
			if err != nil || low < 0xdc00 || low > 0xdfff {
				return false
			}
			i += 6
		}
	}
	return true
}

// Exact, case-sensitive top-level fields, no duplicates, no null coercion.
func apiObject(b []byte, keys ...string) (map[string]json.RawMessage, error) {
	if !validAPIJSON(b) {
		return nil, ErrInvalid
	}
	allowed := make(map[string]bool, len(keys))
	for _, k := range keys {
		allowed[k] = true
	}
	d := json.NewDecoder(bytes.NewReader(b))
	tok, err := d.Token()
	if err != nil || tok != json.Delim('{') {
		return nil, ErrInvalid
	}
	fields := make(map[string]json.RawMessage)
	for d.More() {
		tok, err := d.Token()
		k, ok := tok.(string)
		if err != nil || !ok || !allowed[k] || fields[k] != nil {
			return nil, ErrInvalid
		}
		var raw json.RawMessage
		if err := d.Decode(&raw); err != nil || bytes.Equal(raw, []byte("null")) {
			return nil, ErrInvalid
		}
		fields[k] = raw
	}
	if _, err := d.Token(); err != nil {
		return nil, ErrInvalid
	}
	return fields, nil
}

func apiString(raw json.RawMessage) (string, error) {
	var s string
	if len(raw) == 0 || raw[0] != '"' || json.Unmarshal(raw, &s) != nil {
		return "", ErrInvalid
	}
	return s, nil
}

func apiDecimal(raw json.RawMessage) (int64, error) {
	s, err := apiString(raw)
	if err != nil {
		return 0, err
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || strconv.FormatInt(n, 10) != s {
		return 0, ErrInvalid
	}
	return n, nil
}

func decodeCreate(b []byte) (string, character.Document, error) {
	fields, err := apiObject(b, "operationId", "document")
	if err != nil {
		return "", character.Document{}, err
	}
	op, err := apiString(fields["operationId"])
	if err != nil || !validID(op) {
		return "", character.Document{}, ErrInvalid
	}
	d, err := character.DecodeWireV4(fields["document"])
	if err != nil || !apiCharacterID(d.ID) {
		return "", character.Document{}, ErrInvalid
	}
	return op, d, nil
}

func decodeAPIProfile(raw json.RawMessage) (ruleset.Ref, error) {
	f, err := apiObject(raw, "systemId", "editionId", "rulesetVersion")
	if err != nil {
		return ruleset.Ref{}, ErrInvalid
	}
	system, e1 := apiString(f["systemId"])
	edition, e2 := apiString(f["editionId"])
	version, e3 := apiString(f["rulesetVersion"])
	if e1 != nil || e2 != nil || e3 != nil {
		return ruleset.Ref{}, ErrInvalid
	}
	ref := ruleset.Ref{System: ruleset.SystemID(system), Edition: ruleset.EditionID(edition), Version: ruleset.Version(version)}
	if _, err := ruleset.RequireEngine(ref); err != nil {
		return ruleset.Ref{}, ErrInvalid
	}
	return ref, nil
}

func decodeAPICommand(b []byte) (Command, error) {
	f, err := apiObject(b, "operationId", "expectedRevision", "version", "profile", "kind", "poolId", "value")
	if err != nil || string(f["version"]) != strconv.Itoa(character.WireVersion) {
		return Command{}, ErrInvalid
	}
	op, e1 := apiString(f["operationId"])
	rev, e2 := apiDecimal(f["expectedRevision"])
	profile, e3 := decodeAPIProfile(f["profile"])
	kind, e4 := apiString(f["kind"])
	value, e5 := apiDecimal(f["value"])
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || e5 != nil {
		return Command{}, ErrInvalid
	}
	c := Command{OperationID: op, ExpectedRevision: rev, Schema: character.SchemaVersion, Profile: profile, Kind: CommandKind(kind), Value: value}
	if f["poolId"] != nil {
		pool, err := apiString(f["poolId"])
		if err != nil || pool == "" {
			return Command{}, ErrInvalid
		}
		c.PoolID = pool
	}
	if err := c.validate(); err != nil {
		return Command{}, err
	}
	return c, nil
}

func readAPIBody(w http.ResponseWriter, r *http.Request, max int64) ([]byte, bool) {
	typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || typ != "application/json" {
		apiError(w, 415, "unsupported_media_type", "")
		return nil, false
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, max))
	if err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			apiError(w, 413, "body_too_large", "")
		} else {
			apiError(w, 400, "invalid_request", "")
		}
		return nil, false
	}
	return b, true
}

func writeAPIResult(w http.ResponseWriter, result Result) {
	doc, err := character.EncodeWireV4(result.Document)
	if err != nil {
		apiError(w, 503, "service_unavailable", "")
		return
	}
	authJSON(w, struct {
		Revision string          `json:"revision"`
		Document json.RawMessage `json:"document"`
	}{strconv.FormatInt(result.Revision, 10), doc})
}

func (h *CharacterHTTP) create(w http.ResponseWriter, r *http.Request) {
	owner, ok := OwnerFromContext(r.Context())
	if !ok {
		authFailure(w, ErrUnauthenticated)
		return
	}
	b, ok := readAPIBody(w, r, int64(character.MaxDocumentBytes)+4096)
	if !ok {
		return
	}
	op, d, err := decodeCreate(b)
	if err != nil {
		apiFailure(w, err)
		return
	}
	res, err := h.service.Create(r.Context(), owner, op, d)
	if err != nil {
		apiFailure(w, err)
		return
	}
	writeAPIResult(w, res)
}

func (h *CharacterHTTP) load(w http.ResponseWriter, r *http.Request) {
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
	res, err := h.service.Load(r.Context(), owner, id)
	if err != nil {
		apiFailure(w, err)
		return
	}
	writeAPIResult(w, res)
}

func (h *CharacterHTTP) execute(w http.ResponseWriter, r *http.Request) {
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
	c, err := decodeAPICommand(b)
	if err != nil {
		apiFailure(w, err)
		return
	}
	res, err := h.service.Execute(r.Context(), owner, id, c)
	if err != nil {
		apiFailure(w, err)
		return
	}
	writeAPIResult(w, res)
}

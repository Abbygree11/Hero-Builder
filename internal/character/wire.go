package character

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"unicode/utf8"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const WireVersion = 4
const wireStorageSchema = 4

// Wire integers are portable to both native Go and 32-bit Go WASM.
type wireInt int

func (n wireInt) MarshalJSON() ([]byte, error) {
	if int64(n) < -2147483648 || int64(n) > 2147483647 {
		return nil, fmt.Errorf("wire integer outside int32 range")
	}
	return []byte(strconv.FormatInt(int64(n), 10)), nil
}

func (n *wireInt) UnmarshalJSON(b []byte) error {
	v, err := strconv.ParseInt(string(b), 10, 32)
	if err != nil {
		return err
	}
	*n = wireInt(v)
	return nil
}

// Decimal strings represent all int64 fields, including map values and zero.
type wireDecimal int64

func (n wireDecimal) MarshalJSON() ([]byte, error) {
	return json.Marshal(strconv.FormatInt(int64(n), 10))
}

func (n *wireDecimal) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil || strconv.FormatInt(v, 10) != s {
		return fmt.Errorf("invalid decimal int64")
	}
	*n = wireDecimal(v)
	return nil
}

func wirePointer[A, B any](v *A, f func(A) B) *B {
	if v == nil {
		return nil
	}
	out := f(*v)
	return &out
}

func wireSlice[A, B any](v []A, f func(A) B) []B {
	if v == nil {
		return nil
	}
	out := make([]B, len(v))
	for i, x := range v {
		out[i] = f(x)
	}
	return out
}

func wireMap[A, B any](v map[string]A, f func(A) B) map[string]B {
	if v == nil {
		return nil
	}
	out := make(map[string]B, len(v))
	for k, x := range v {
		out[k] = f(x)
	}
	return out
}

func encodePolicy(v ability.ScorePolicy) string {
	switch v {
	case ability.Standard:
		return "standard"
	case ability.Homebrew:
		return "homebrew"
	default:
		return ""
	}
}

func decodePolicy(v string) ability.ScorePolicy {
	switch v {
	case "standard":
		return ability.Standard
	case "homebrew":
		return ability.Homebrew
	default:
		return ability.ScorePolicy(255)
	}
}

type wireDocument struct {
	Version    wireInt           `json:"version"`
	Profile    ruleset.Ref       `json:"profile"`
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Config     wireConfig        `json:"config"`
	Session    wireSession       `json:"session"`
	Lifecycle  wireLifecycleData `json:"lifecycle"`
	Conditions wireConditions    `json:"conditions"`
}

// EncodeWireV4 is the versioned exchange codec, not the storage codec.
func EncodeWireV4(d Document) ([]byte, error) {
	if d.Schema != wireStorageSchema {
		return nil, fmt.Errorf("unsupported storage schema for wire v4")
	}
	internal, err := EncodeDocument(d)
	if err != nil {
		return nil, err
	}
	w := wireDocument{Version: WireVersion, Profile: d.Profile, ID: d.ID, Name: d.Name, Config: toWireConfig(d.Config), Session: toWireSession(d.Session), Lifecycle: toWireLifecycle(d.Lifecycle), Conditions: toWireConditions(d.Conditions)}
	// Reject data that an older wire schema cannot represent instead of silently dropping it.
	roundTrip, err := EncodeDocument(fromWireDocument(w))
	if err != nil || !bytes.Equal(internal, roundTrip) {
		return nil, fmt.Errorf("document cannot be represented by wire v4")
	}
	b, err := json.Marshal(w)
	if err != nil {
		return nil, err
	}
	if len(b) > MaxDocumentBytes {
		return nil, fmt.Errorf("wire document too large")
	}
	return b, nil
}

func fromWireDocument(w wireDocument) Document {
	return Document{Schema: wireStorageSchema, Profile: w.Profile, ID: w.ID, Name: w.Name, Config: fromWireConfig(w.Config), Session: fromWireSession(w.Session), Lifecycle: fromWireLifecycle(w.Lifecycle), Conditions: fromWireConditions(w.Conditions)}
}

func DecodeWireV4(b []byte) (Document, error) {
	if len(b) == 0 || len(b) > MaxDocumentBytes || !utf8.Valid(b) {
		return Document{}, fmt.Errorf("invalid wire document bytes")
	}
	scan := json.NewDecoder(bytes.NewReader(b))
	scan.UseNumber()
	if err := inspectJSON(scan, 0); err != nil {
		return Document{}, err
	}
	if _, err := scan.Token(); err != io.EOF {
		return Document{}, fmt.Errorf("trailing wire document content")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var w wireDocument
	if err := dec.Decode(&w); err != nil {
		return Document{}, err
	}
	if w.Version != WireVersion {
		return Document{}, fmt.Errorf("unsupported wire version")
	}
	canonical, err := json.Marshal(w)
	if err != nil || !sameShape(b, canonical) {
		return Document{}, fmt.Errorf("noncanonical wire fields")
	}
	d := fromWireDocument(w)
	if _, err := EncodeDocument(d); err != nil {
		return Document{}, err
	}
	return d, nil
}

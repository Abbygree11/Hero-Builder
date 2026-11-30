package character

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"unicode/utf8"

	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const SchemaVersionV2 = 2

// DocumentV2 is the proposed next storage format. Its ruleset identity is
// independent of its schema. Only the legacy engine is executable today.
type DocumentV2 struct {
	Schema  int         `json:"schema"`
	Profile ruleset.Ref `json:"profile"`
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Config  Input       `json:"config"`
	Session rest.State  `json:"session"`
}

func (d DocumentV2) legacyProjection() (Document, error) {
	if d.Schema != SchemaVersionV2 {
		return Document{}, fmt.Errorf("unsupported document v2 schema")
	}
	if _, err := ruleset.RequireEngine(d.Profile); err != nil {
		return Document{}, err
	}
	// Explicit dispatch: never reuse legacy validation for a future engine.
	ref, err := ruleset.FromLegacyRules(RulesVersion)
	if err != nil || d.Profile != ref {
		return Document{}, ruleset.ErrUnavailable
	}
	return Document{Schema: SchemaVersion, Rules: RulesVersion, ID: d.ID, Name: d.Name, Config: d.Config, Session: d.Session}, nil
}

func (d DocumentV2) Validate() error {
	legacy, err := d.legacyProjection()
	if err != nil {
		return err
	}
	return legacy.Validate()
}

// MigrateDocumentV1 copies a valid legacy document without changing game data.
// The source must retain its exact legacy identity; no edition is inferred.
func MigrateDocumentV1(d Document) (DocumentV2, error) {
	ref, err := d.LegacyRuleset()
	if err != nil {
		return DocumentV2{}, err
	}
	b, err := EncodeDocument(d)
	if err != nil {
		return DocumentV2{}, err
	}
	c, err := DecodeDocument(b)
	if err != nil {
		return DocumentV2{}, err
	}
	out := DocumentV2{Schema: SchemaVersionV2, Profile: ref, ID: c.ID, Name: c.Name, Config: c.Config, Session: c.Session}
	if _, err := EncodeDocumentV2(out); err != nil {
		return DocumentV2{}, err
	}
	return out, nil
}

// ExportLegacyDocument returns an independent copy only for a representable
// legacy profile. It is not a general edition conversion.
func ExportLegacyDocument(d DocumentV2) (Document, error) {
	legacy, err := d.legacyProjection()
	if err != nil {
		return Document{}, err
	}
	b, err := EncodeDocument(legacy)
	if err != nil {
		return Document{}, err
	}
	return DecodeDocument(b)
}

func EncodeDocumentV2(d DocumentV2) ([]byte, error) {
	if !checkText(reflect.ValueOf(d)) {
		return nil, fmt.Errorf("invalid document text")
	}
	if err := d.Validate(); err != nil {
		return nil, err
	}
	b, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	if len(b) > MaxDocumentBytes {
		return nil, fmt.Errorf("document too large")
	}
	if _, err := DecodeDocumentV2(b); err != nil {
		return nil, err
	}
	return b, nil
}

func DecodeDocumentV2(b []byte) (DocumentV2, error) {
	if len(b) == 0 || len(b) > MaxDocumentBytes || !utf8.Valid(b) {
		return DocumentV2{}, fmt.Errorf("invalid document bytes")
	}
	scan := json.NewDecoder(bytes.NewReader(b))
	scan.UseNumber()
	if err := inspectJSON(scan, 0); err != nil {
		return DocumentV2{}, err
	}
	if _, err := scan.Token(); err != io.EOF {
		return DocumentV2{}, fmt.Errorf("trailing document content")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var d DocumentV2
	if err := dec.Decode(&d); err != nil {
		return DocumentV2{}, err
	}
	if err := d.Validate(); err != nil {
		return DocumentV2{}, err
	}
	canonical, err := json.Marshal(d)
	if err != nil || !sameShape(b, canonical) {
		return DocumentV2{}, fmt.Errorf("noncanonical document fields")
	}
	return d, nil
}

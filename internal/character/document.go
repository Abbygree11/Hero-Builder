package character

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const (
	SchemaVersion    = 4
	MaxDocumentBytes = 4 << 20
)

// Document is the versioned internal storage representation, not an HTTP DTO.
type Document struct {
	Schema     int           `json:"schema"`
	Profile    ruleset.Ref   `json:"profile"`
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	Config     Input         `json:"config"`
	Session    rest.State    `json:"session"`
	Lifecycle  LifecycleData `json:"lifecycle"`
	Conditions Conditions    `json:"conditions"`
	Draft      *BuilderDraft `json:"draft,omitempty"`
	Starter    *StarterState `json:"starter,omitempty"`
}

// LifecycleData stores the active instances and all contribution bindings.
type LifecycleData struct {
	State    lifecycle.State `json:"state"`
	Bindings []EffectBinding `json:"bindings"`
}

func (d Document) Validate() error {
	if d.Schema == BuilderDocumentSchema {
		return d.validateBuilderDocument()
	}
	if d.Schema != SchemaVersion || d.Draft != nil || d.Starter != nil {
		return fmt.Errorf("unsupported document version")
	}
	if _, err := ruleset.RequireEngine(d.Profile); err != nil {
		return err
	}
	// The current validator implements only the alpha development engine.
	if d.Profile != ruleset.DevelopmentRef() {
		return ruleset.ErrUnavailable
	}
	if d.ID == "" || strings.TrimSpace(d.ID) != d.ID || len(d.ID) > 256 || !utf8.ValidString(d.ID) || strings.TrimSpace(d.Name) == "" || len(d.Name) > 512 || !utf8.ValidString(d.Name) {
		return fmt.Errorf("invalid character identity")
	}
	if err := d.Conditions.Validate(d.Session.HP); err != nil {
		return err
	}
	// The development profile has no exhaustion rule. Do not silently ignore it.
	if d.Conditions.Exhaustion != 0 {
		return fmt.Errorf("exhaustion unavailable in development profile")
	}
	// Reuse strict validation and require no change to maxima or pool capacities.
	target, err := CalculateWithLifecycle(d.Config, d.Lifecycle.State, d.Lifecycle.Bindings)
	if err != nil {
		return err
	}
	p, err := previewReconcileSnapshot(d.Session, target, ResizePolicies{})
	if err != nil {
		return err
	}
	if p.View.After.ConstitutionModifier != d.Session.ConstitutionModifier {
		return fmt.Errorf("session Constitution modifier differs from configuration")
	}
	return nil
}

// inspectJSON rejects duplicate keys, excessive nesting and trailing values.
// Exact spelling of struct fields is enforced by canonical shape validation.
func inspectJSON(dec *json.Decoder, depth int) error {
	if depth > 64 {
		return fmt.Errorf("document nesting limit")
	}
	t, err := dec.Token()
	if err != nil {
		return err
	}
	switch t {
	case json.Delim('{'):
		seen := map[string]bool{}
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return err
			}
			k, ok := key.(string)
			if !ok {
				return fmt.Errorf("invalid object key")
			}
			if seen[k] {
				return fmt.Errorf("duplicate object key: %s", k)
			}
			seen[k] = true
			if err := inspectJSON(dec, depth+1); err != nil {
				return err
			}
		}
		_, err = dec.Token()
		return err
	case json.Delim('['):
		for dec.More() {
			if err := inspectJSON(dec, depth+1); err != nil {
				return err
			}
		}
		_, err = dec.Token()
		return err
	}
	return nil
}

// checkText rejects invalid UTF-8 before encoding/json can replace it.
func checkText(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		return v.IsNil() || checkText(v.Elem())
	case reflect.String:
		return utf8.ValidString(v.String())
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if !checkText(v.Field(i)) {
				return false
			}
		}
	case reflect.Map:
		it := v.MapRange()
		for it.Next() {
			if !checkText(it.Key()) || !checkText(it.Value()) {
				return false
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if !checkText(v.Index(i)) {
				return false
			}
		}
	}
	return true
}

// sameShape compares JSON values without float conversion, allowing whitespace
// and object key ordering but rejecting missing required fields or aliases.
func sameShape(a, b []byte) bool {
	parse := func(data []byte) (any, error) {
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.UseNumber()
		var value any
		err := dec.Decode(&value)
		return value, err
	}
	x, err := parse(a)
	if err != nil {
		return false
	}
	y, err := parse(b)
	return err == nil && reflect.DeepEqual(x, y)
}

func EncodeDocument(d Document) ([]byte, error) {
	if !checkText(reflect.ValueOf(d)) {
		return nil, fmt.Errorf("invalid document text")
	}
	if err := d.Validate(); err != nil {
		return nil, err
	}
	b, err := marshalDocument(d)
	if err != nil {
		return nil, err
	}
	if len(b) > MaxDocumentBytes {
		return nil, fmt.Errorf("document too large")
	}
	// Verify that the canonical representation is accepted by the decoder.
	if _, err := DecodeDocument(b); err != nil {
		return nil, err
	}
	return b, nil
}

func DecodeDocument(b []byte) (Document, error) {
	if len(b) == 0 || len(b) > MaxDocumentBytes || !utf8.Valid(b) {
		return Document{}, fmt.Errorf("invalid document bytes")
	}
	scan := json.NewDecoder(bytes.NewReader(b))
	scan.UseNumber()
	if err := inspectJSON(scan, 0); err != nil {
		return Document{}, err
	}
	if _, err := scan.Token(); err != io.EOF {
		return Document{}, fmt.Errorf("trailing document content")
	}
	var header struct {
		Schema int `json:"schema"`
	}
	if err := json.Unmarshal(b, &header); err != nil {
		return Document{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var d Document
	if header.Schema == BuilderDocumentSchema {
		var stored builderDocumentStorage
		if err := dec.Decode(&stored); err != nil {
			return Document{}, err
		}
		d = Document{Schema: stored.Schema, Profile: stored.Profile, ID: stored.ID, Name: stored.Name, Draft: stored.Draft, Starter: stored.Starter}
	} else if err := dec.Decode(&d); err != nil {
		return Document{}, err
	}
	if err := d.Validate(); err != nil {
		return Document{}, err
	}
	canonical, err := marshalDocument(d)
	if err != nil || !sameShape(b, canonical) {
		return Document{}, fmt.Errorf("noncanonical document fields")
	}
	return d, nil
}

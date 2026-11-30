package character

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"unicode/utf8"

	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
)

const (
	OriginDraftVersion  = 1
	MaxOriginDraftBytes = 32 << 10
)

// OriginDraft stores only choices, not derived bonuses or catalog definitions.
// It is a constructor subdocument, never an enabled gameplay Document.
type OriginDraft struct {
	Version   int              `json:"version"`
	Selection origin.Selection `json:"selection"`
}

func (d OriginDraft) catalog() (origin.Catalog, error) {
	if d.Version != OriginDraftVersion {
		return origin.Catalog{}, fmt.Errorf("unsupported origin draft version")
	}
	s := d.Selection
	c, err := origin.StarterCatalog(s.Profile, s.CatalogID, s.CatalogVersion)
	if err != nil {
		return origin.Catalog{}, err
	}
	if _, err := origin.Resolve(c, s, 1); err != nil {
		return origin.Catalog{}, err
	}
	return c, nil
}

func EncodeOriginDraft(d OriginDraft) ([]byte, error) {
	if !checkText(reflect.ValueOf(d)) {
		return nil, fmt.Errorf("invalid origin draft text")
	}
	if _, err := d.catalog(); err != nil {
		return nil, err
	}
	b, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	if len(b) > MaxOriginDraftBytes {
		return nil, fmt.Errorf("origin draft too large")
	}
	return b, nil
}

func DecodeOriginDraft(b []byte) (OriginDraft, error) {
	if len(b) == 0 || len(b) > MaxOriginDraftBytes || !utf8.Valid(b) {
		return OriginDraft{}, fmt.Errorf("invalid origin draft bytes")
	}
	scan := json.NewDecoder(bytes.NewReader(b))
	scan.UseNumber()
	if err := inspectJSON(scan, 0); err != nil {
		return OriginDraft{}, err
	}
	if _, err := scan.Token(); err != io.EOF {
		return OriginDraft{}, fmt.Errorf("trailing origin draft content")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var d OriginDraft
	if err := dec.Decode(&d); err != nil {
		return OriginDraft{}, err
	}
	canonical, err := EncodeOriginDraft(d)
	if err != nil || !sameShape(b, canonical) {
		return OriginDraft{}, fmt.Errorf("invalid or noncanonical origin draft")
	}
	return d, nil
}

// PreviewOriginDraft uses a trusted starter catalog, then calculates
// a preview without writing to the original input or session. It does not
// authorize an edition for play or create a persisted character.
func PreviewOriginDraft(d OriginDraft, in Input, state lifecycle.State, bindings []EffectBinding) (OriginSnapshot, error) {
	c, err := d.catalog()
	if err != nil {
		return OriginSnapshot{}, err
	}
	return CalculateWithOrigin(in, state, bindings, c, d.Selection)
}

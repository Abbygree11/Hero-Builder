package character

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// BuilderDocumentSchema is a separate document variant in the same character
// aggregate. Schema 4 remains the legacy development engine. Schema 5 stores
// original choices and optionally an internally initialized starter state.
// This does not enable a planned profile.
const BuilderDocumentSchema = 5

type builderDocumentStorage struct {
	Schema  int           `json:"schema"`
	Profile ruleset.Ref   `json:"profile"`
	ID      string        `json:"id"`
	Name    string        `json:"name"`
	Draft   *BuilderDraft `json:"draft"`
	Starter *StarterState `json:"starter,omitempty"`
}

func marshalDocument(d Document) ([]byte, error) {
	if d.Schema == BuilderDocumentSchema {
		return json.Marshal(builderDocumentStorage{Schema: d.Schema, Profile: d.Profile, ID: d.ID, Name: d.Name, Draft: d.Draft, Starter: d.Starter})
	}
	return json.Marshal(d)
}

func (d Document) validateBuilderDocument() error {
	if d.Draft == nil || !reflect.DeepEqual(d.Config, Input{}) || !reflect.DeepEqual(d.Session, rest.State{}) ||
		!reflect.DeepEqual(d.Lifecycle, LifecycleData{}) || d.Conditions != (Conditions{}) {
		return fmt.Errorf("builder document cannot contain gameplay state")
	}
	if d.ID == "" || strings.TrimSpace(d.ID) != d.ID || len(d.ID) > 256 || !utf8.ValidString(d.ID) || strings.ContainsRune(d.ID, 0) ||
		strings.TrimSpace(d.Name) == "" || len(d.Name) > 512 || !utf8.ValidString(d.Name) || strings.ContainsRune(d.Name, 0) {
		return fmt.Errorf("invalid builder identity")
	}
	if _, err := ruleset.Resolve(d.Profile); err != nil {
		return err
	}
	if d.Profile.Edition != ruleset.DnD2014 && d.Profile.Edition != ruleset.DnD2024 {
		return ruleset.ErrUnavailable
	}
	if d.Draft.Progression.Profile != d.Profile || d.Draft.Origin.Selection.Profile != d.Profile {
		return fmt.Errorf("builder profile mismatch")
	}
	if _, err := EncodeBuilderDraft(*d.Draft); err != nil {
		return err
	}
	if d.Starter != nil {
		_, err := projectStarterDocument(d)
		return err
	}
	return nil
}

// NewBuilderDocument validates and owns a canonical copy of the draft.
// No gear, HP or resource grant is materialized by storing a draft.
func NewBuilderDocument(id, name string, draft BuilderDraft) (Document, error) {
	b, err := EncodeBuilderDraft(draft)
	if err != nil {
		return Document{}, err
	}
	copy, err := DecodeBuilderDraft(b)
	if err != nil {
		return Document{}, err
	}
	d := Document{Schema: BuilderDocumentSchema, Profile: copy.Progression.Profile, ID: id, Name: name, Draft: &copy}
	if err := d.Validate(); err != nil {
		return Document{}, err
	}
	return d, nil
}

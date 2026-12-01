package character

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestBuilderDocumentVariant(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		draft := builderDraftFixture(t, edition)
		d, err := NewBuilderDocument("hero", "Hero", draft)
		if err != nil {
			t.Fatal(err)
		}
		draft.Progression.Steps[0].ClassID = "unknown"
		b, err := EncodeDocument(d)
		if err != nil {
			t.Fatal(err)
		}
		for _, field := range []string{"config", "session", "lifecycle", "conditions"} {
			if bytes.Contains(b, []byte(`"`+field+`":`)) {
				t.Fatal("gameplay state serialized", field)
			}
		}
		out, err := DecodeDocument(b)
		if err != nil || !reflect.DeepEqual(d, out) {
			t.Fatal(out, err)
		}
		if _, err := EncodeWireV4(out); err == nil {
			t.Fatal("draft exported as legacy gameplay")
		}
		for _, bad := range [][]byte{
			bytes.Replace(b, []byte(`"schema":5`), []byte(`"schema":4`), 1),
			bytes.Replace(b, []byte(`"schema":5`), []byte(`"schema":5,"session":{}`), 1),
			bytes.Replace(b, []byte(`"schema":5`), []byte(`"schema":5,"Schema":5`), 1),
			bytes.Replace(b, []byte(`"editionId":"`+string(edition)+`"`), []byte(`"editionId":"legacy"`), 1),
		} {
			if _, err := DecodeDocument(bad); err == nil {
				t.Fatal("invalid draft document accepted")
			}
		}
		out.Session.HP.Current = 1
		if _, err := EncodeDocument(out); err == nil {
			t.Fatal("mixed gameplay state accepted")
		}
		if _, err := ruleset.RequireEngine(d.Profile); err == nil {
			t.Fatal("planned profile activated")
		}
	}
	legacy := documentFixture(t)
	draft := builderDraftFixture(t, ruleset.DnD2014)
	legacy.Draft = &draft
	if _, err := EncodeDocument(legacy); err == nil {
		t.Fatal("legacy document accepted a draft")
	}
}

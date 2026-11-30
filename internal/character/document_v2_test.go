package character

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestDocumentV2Migration(t *testing.T) {
	old := documentFixture(t)
	before, err := EncodeDocument(old)
	if err != nil {
		t.Fatal(err)
	}
	d, err := MigrateDocumentV1(old)
	if err != nil {
		t.Fatal(err)
	}
	want := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.Legacy, Version: ruleset.LegacyVersion}
	if d.Schema != SchemaVersionV2 || d.Profile != want || d.Session.HP.Temporary != 9007199254740993 {
		t.Fatal("migration changed profile or game data")
	}
	b, err := EncodeDocumentV2(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeDocumentV2(b)
	if err != nil || !reflect.DeepEqual(d, got) {
		t.Fatal("v2 round trip", err)
	}
	back, err := ExportLegacyDocument(got)
	if err != nil {
		t.Fatal(err)
	}
	after, err := EncodeDocument(back)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("legacy representation changed", err)
	}
	d.Config.Items[0].Details.Name = "changed"
	d.Session.Resources[0].Pool.State.Remaining = 0
	back.Config.Items[0].Details.Name = "export changed"
	if old.Config.Items[0].Details.Name == "changed" || old.Session.Resources[0].Pool.State.Remaining != 1 || got.Config.Items[0].Details.Name == "export changed" {
		t.Fatal("migration or export aliases its input")
	}
	if _, err := DecodeDocument(b); err == nil {
		t.Fatal("v1 decoder accepted v2")
	}
	if _, err := DecodeDocumentV2(before); err == nil {
		t.Fatal("v2 decoder accepted v1")
	}
}

func TestDocumentV2UnavailableProfiles(t *testing.T) {
	d, err := MigrateDocumentV1(documentFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		c := d
		c.Profile.Edition = edition
		c.Profile.Version = ruleset.InitialVersion
		if b, err := EncodeDocumentV2(c); !errors.Is(err, ruleset.ErrUnavailable) || b != nil {
			t.Fatal("planned profile encoded", err)
		}
		if out, err := ExportLegacyDocument(c); !errors.Is(err, ruleset.ErrUnavailable) || !reflect.DeepEqual(out, Document{}) {
			t.Fatal("planned profile exported", err)
		}
	}
	d.Profile.Version = "unknown"
	if err := d.Validate(); !errors.Is(err, ruleset.ErrUnknownProfile) {
		t.Fatal("unknown profile accepted", err)
	}
}

func TestDocumentV2InvalidData(t *testing.T) {
	d, err := MigrateDocumentV1(documentFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	b, err := EncodeDocumentV2(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{
		nil, []byte("null"), []byte{255},
		make([]byte, MaxDocumentBytes+1),
		append(bytes.Clone(b), []byte(" {}")...),
		bytes.Replace(b, []byte(`"schema":2`), []byte(`"schema":1`), 1),
		bytes.Replace(b, []byte(`"schema":2`), []byte(`"schema":2,"rules":"hb-010d"`), 1),
		bytes.Replace(b, []byte(`"systemId":"dnd5e"`), []byte(`"systemId":"dnd5e","systemId":"dnd5e"`), 1),
		bytes.Replace(b, []byte(`"editionId":"legacy"`), []byte(`"editionId":null`), 1),
		bytes.Replace(b, []byte(`"editionId":"legacy",`), nil, 1),
		bytes.Replace(b, []byte(`"editionId":"legacy","rulesetVersion":"hb-010d"`), []byte(`"editionId":"2024","rulesetVersion":"v1"`), 1),
		bytes.Replace(b, []byte(`"current":10`), []byte(`"current":null`), 1),
		bytes.Replace(b, []byte("9007199254740993"), []byte("9223372036854775808"), 1),
		bytes.Repeat([]byte("["), 66),
	} {
		if got, err := DecodeDocumentV2(bad); err == nil || !reflect.DeepEqual(got, DocumentV2{}) {
			t.Fatal("invalid v2 accepted", err)
		}
	}
	d.Session.HP.Maximum++
	if b, err := EncodeDocumentV2(d); err == nil || b != nil {
		t.Fatal("inconsistent game state accepted", err)
	}
	old := documentFixture(t)
	old.Rules = "2024"
	if got, err := MigrateDocumentV1(old); err == nil || !reflect.DeepEqual(got, DocumentV2{}) {
		t.Fatal("invalid legacy migration", err)
	}
	old = documentFixture(t)
	old.Session.HP.Maximum++
	if got, err := MigrateDocumentV1(old); err == nil || !reflect.DeepEqual(got, DocumentV2{}) {
		t.Fatal("invalid legacy state migrated", err)
	}
}

package character

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func documentFixture(t *testing.T) Document {
	t.Helper()
	in := fixture(t)
	s := session()
	s.HP = health.State{Maximum: 24, Current: 10, Temporary: 9007199254740993}
	s.ConstitutionModifier = 3
	s.Resources[0].Pool.State.Capacity = 3
	return Document{Schema: SchemaVersion, Profile: ruleset.DevelopmentRef(), ID: "character-1", Name: "Example", Config: in, Session: s, Conditions: Conditions{Status: health.ActiveLife}}
}

func TestDocumentRoundTrip(t *testing.T) {
	d := documentFixture(t)
	b, err := EncodeDocument(d)
	if err != nil {
		t.Fatal(err)
	}
	out, err := DecodeDocument(b)
	if err != nil || !reflect.DeepEqual(d, out) {
		t.Fatal(out, err)
	}
	out.Config.Items[0].Details.Name = "changed"
	out.Session.Resources[0].Pool.State.Remaining = 0
	if d.Config.Items[0].Details.Name == "changed" || d.Session.Resources[0].Pool.State.Remaining != 1 {
		t.Fatal("alias")
	}
	again, err := EncodeDocument(d)
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("noncanonical encoding", err)
	}
}

func TestDocumentValidation(t *testing.T) {
	for _, change := range []func(*Document){
		func(d *Document) { d.Schema++ },
		func(d *Document) { d.Profile.Version = "future" },
		func(d *Document) { d.Profile = ruleset.Ref{} },
		func(d *Document) { d.Profile.Edition = ruleset.DnD2014; d.Profile.Version = ruleset.InitialVersion },
		func(d *Document) { d.Profile.Edition = ruleset.DnD2024; d.Profile.Version = ruleset.InitialVersion },
		func(d *Document) { d.ID = "" },
		func(d *Document) { d.Name = " " },
		func(d *Document) { d.Config.Items[0].Details.Description = string([]byte{255}) },
		func(d *Document) { d.Session.HP.Maximum++ },
		func(d *Document) { d.Session.HP.Current = 25 },
		func(d *Document) { d.Session.ConstitutionModifier-- },
		func(d *Document) { d.Session.Resources[0].Pool.State.Capacity-- },
		func(d *Document) { d.Session.Resources = nil },
		func(d *Document) { d.Config.External = nil },
	} {
		d := documentFixture(t)
		change(&d)
		if b, err := EncodeDocument(d); err == nil || b != nil {
			t.Fatal("accepted invalid document")
		}
	}
}

func TestDocumentDecoder(t *testing.T) {
	b, err := EncodeDocument(documentFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{
		nil, []byte("null"), []byte("{"), []byte{255},
		make([]byte, MaxDocumentBytes+1),
		append(bytes.Clone(b), []byte(" {}")...),
		bytes.Replace(b, []byte("\"schema\":4"), []byte("\"schema\":4,\"Schema\":4"), 1),
		bytes.Replace(b, []byte("\"schema\":4"), []byte("\"schema\":4,\"unknown\":true"), 1),
		bytes.Replace(b, []byte(`"schema":4`), []byte(`"schema":3`), 1),
		bytes.Replace(b, []byte(`"editionId":"legacy"`), []byte(`"editionId":"legacy","editionId":"legacy"`), 1),
		bytes.Replace(b, []byte(`"editionId":"legacy",`), nil, 1),
		bytes.Replace(b, []byte(`"editionId":"legacy"`), []byte(`"editionId":null`), 1),
		bytes.Replace(b, []byte("\"current\":10,"), nil, 1),
		bytes.Replace(b, []byte("\"current\":10"), []byte("\"current\":null"), 1),
		bytes.Replace(b, []byte("9007199254740993"), []byte("9223372036854775808"), 1),
		bytes.Repeat([]byte("["), 66),
	} {
		if d, err := DecodeDocument(bad); err == nil || !reflect.DeepEqual(d, Document{}) {
			t.Fatal("accepted invalid bytes", err)
		}
	}
}

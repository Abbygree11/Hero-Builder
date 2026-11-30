package character

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
)

func lifecycleDocument(t *testing.T) Document {
	t.Helper()
	d := documentFixture(t)
	s, b := lifecycleFixture()
	s.Sequence = 9007199254740993
	s.Active[0].Triggers[0].Remaining = 9007199254740995
	// The HP contribution has expired; the DEX contribution stays active.
	s.Active = s.Active[:1]
	d.Lifecycle = LifecycleData{State: s, Bindings: b}
	d.Session.HP.Maximum = 20
	return d
}

func TestLifecycleDocumentRoundTrip(t *testing.T) {
	d := lifecycleDocument(t)
	b, err := EncodeDocument(d)
	if err != nil {
		t.Fatal(err)
	}
	out, err := DecodeDocument(b)
	if err != nil || !reflect.DeepEqual(d, out) {
		t.Fatal(out, err)
	}
	w, err := EncodeWireV3(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{`"sequence":"9007199254740993"`, `"remaining":"9007199254740995"`, `"instanceId":"hp-effect"`} {
		if !bytes.Contains(w, []byte(expected)) {
			t.Fatal("missing", expected)
		}
	}
	out, err = DecodeWireV3(w)
	if err != nil || !reflect.DeepEqual(d, out) {
		t.Fatal(out, err)
	}
	snapshot, err := CalculateWithLifecycle(out.Config, out.Lifecycle.State, out.Lifecycle.Bindings)
	if err != nil || snapshot.HP.Maximum != 20 || snapshot.Abilities.Scores.DEX != 18 {
		t.Fatal("expired contribution reactivated", snapshot, err)
	}
	out.Lifecycle.State.Active[0].Triggers[0].Remaining = 1
	out.Lifecycle.Bindings[0].EffectID = "changed"
	if d.Lifecycle.State.Active[0].Triggers[0].Remaining != 9007199254740995 || d.Lifecycle.Bindings[0].EffectID != "dex" {
		t.Fatal("aliased document")
	}
}

func TestLifecycleDocumentRejects(t *testing.T) {
	for _, change := range []func(*Document){
		func(d *Document) { d.Session.HP.Maximum = 24 },
		func(d *Document) { d.Lifecycle.State.Sequence = -1 },
		func(d *Document) { d.Lifecycle.Bindings[0].EffectID = "missing" },
		func(d *Document) { d.Lifecycle.Bindings = nil },
		func(d *Document) { d.Lifecycle.State.Active[0].SourceID = "ring" },
		func(d *Document) { d.Lifecycle.State.Active[0].Triggers[0].Remaining = 0 },
	} {
		d := lifecycleDocument(t)
		change(&d)
		if b, err := EncodeDocument(d); err == nil || b != nil {
			t.Fatal("accepted inconsistent lifecycle")
		}
	}
	w, err := EncodeWireV3(lifecycleDocument(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{`"sequence":"9007199254740993"`, `"sequence":9007199254740993`},
		{`"sequence":"9007199254740993"`, `"sequence":"09007199254740993"`},
		{`"remaining":"9007199254740995"`, `"remaining":null`},
		{`"kind":"game_seconds"`, `"kind":"unknown"`},
		{`"instanceId":"hp-effect"`, `"instanceId":"hp-effect","instanceId":"hp-effect"`},
		{`"sequence":"9007199254740993",`, ""},
	} {
		if !bytes.Contains(w, []byte(pair[0])) {
			t.Fatal("missing fixture field", pair[0])
		}
		if d, err := DecodeWireV3(bytes.Replace(w, []byte(pair[0]), []byte(pair[1]), 1)); err == nil || !reflect.DeepEqual(d, Document{}) {
			t.Fatal("accepted", pair)
		}
	}
	// The zero lifecycle is valid for characters without active effects.
	d := documentFixture(t)
	d.Lifecycle = LifecycleData{State: lifecycle.State{Active: []lifecycle.Effect{}}, Bindings: []EffectBinding{}}
	w, err = EncodeWireV3(d)
	if err != nil {
		t.Fatal(err)
	}
	out, err := DecodeWireV3(w)
	if err != nil || !reflect.DeepEqual(d, out) {
		t.Fatal("empty list shape", out, err)
	}
}

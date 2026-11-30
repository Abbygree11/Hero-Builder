package character

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
)

func TestConditionPersistenceAndManualHP(t *testing.T) {
	d := documentFixture(t)
	if err := d.SetManualHP(0); err != nil {
		t.Fatal(err)
	}
	if err := d.ConfirmDeathSave(10, 10); err != nil {
		t.Fatal(err)
	}
	if err := d.ConfirmDeathSave(2, 2); err != nil {
		t.Fatal(err)
	}
	w, err := EncodeWireV4(d)
	if err != nil {
		t.Fatal(err)
	}
	out, err := DecodeWireV4(w)
	if err != nil || !reflect.DeepEqual(out, d) || out.Conditions != (Conditions{Status: health.UnstableLife, Successes: 1, Failures: 1}) {
		t.Fatal(out, err)
	}
	if err := out.SetManualHP(0); err != nil || out.Conditions != d.Conditions {
		t.Fatal("zero edit resets counters", err)
	}
	if err := out.ConfirmStabilization(); err != nil || out.Conditions != (Conditions{Status: health.StableLife}) {
		t.Fatal(out.Conditions, err)
	}
	if err := out.SetManualHP(1); err != nil || out.Conditions.Status != health.ActiveLife || out.Session.HP.Temporary != d.Session.HP.Temporary {
		t.Fatal(out, err)
	}
}

func TestConditionDocumentRejects(t *testing.T) {
	for _, change := range []func(*Document){
		func(d *Document) { d.Conditions = Conditions{} },
		func(d *Document) { d.Conditions.Successes = 1 },
		func(d *Document) { d.Conditions.Status = health.StableLife },
		func(d *Document) { d.Conditions.Exhaustion = 1 },
		func(d *Document) { d.Session.HP.Current = 0 },
	} {
		d := documentFixture(t)
		change(&d)
		if _, err := EncodeDocument(d); err == nil {
			t.Fatal("accepted inconsistent conditions")
		}
	}
	w, err := EncodeWireV4(documentFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{`"status":"active"`, `"status":"unknown"`},
		{`"successes":0`, `"successes":null`},
		{`"failures":0`, `"failures":0,"failures":0`},
		{`,"exhaustion":0`, ""},
	} {
		if _, err := DecodeWireV4(bytes.Replace(w, []byte(pair[0]), []byte(pair[1]), 1)); err == nil {
			t.Fatal("accepted invalid wire conditions", pair)
		}
	}
	d := documentFixture(t)
	if err := d.SetManualHP(0); err != nil {
		t.Fatal(err)
	}
	for _, face := range []int{1, 2} {
		if err := d.ConfirmDeathSave(face, int64(face)); err != nil {
			t.Fatal(err)
		}
	}
	if d.Conditions.Status != health.TerminalLife || d.SetManualHP(1) == nil || d.ConfirmStabilization() == nil {
		t.Fatal("invalid terminal transition")
	}
}

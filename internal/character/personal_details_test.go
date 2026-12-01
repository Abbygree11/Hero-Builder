package character

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestPersonalDetailsRoundTrip(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		old, err := EncodeDocument(d)
		if err != nil || bytes.Contains(old, []byte(`"personal":`)) {
			t.Fatal("old document shape changed", err)
		}
		text := "История героя\n<literal>\t🎲"
		next, err := ApplyStarterPersonalDetails(d, "biography", text)
		if err != nil {
			t.Fatal(err)
		}
		next, err = ApplyStarterPersonalDetails(next, "notes", "Quest")
		if err != nil {
			t.Fatal(err)
		}
		v, err := ProjectStarterSheet(next, 3)
		if err != nil || v.Personal.Biography != text || v.Personal.Notes != "Quest" {
			t.Fatal("personal projection", err)
		}
		if d.Starter.Personal != nil {
			t.Fatal("mutated source")
		}
		copy := *next.Starter
		copy.Personal = nil
		if !reflect.DeepEqual(d.Starter, &copy) || !reflect.DeepEqual(d.Draft, next.Draft) {
			t.Fatal("personal edit changed rules or balances")
		}
		for _, invalid := range []struct{ field, text string }{
			{"bad", "x"}, {"appearance", "bad\x00"}, {"notes", string([]byte{0xff})},
			{"appearance", strings.Repeat("x", MaxPersonalTextBytes)},
		} {
			if _, err := ApplyStarterPersonalDetails(next, invalid.field, invalid.text); err == nil {
				t.Fatal("invalid personal change accepted", invalid.field)
			}
		}
		next, err = ApplyStarterPersonalDetails(next, "biography", "")
		if err != nil {
			t.Fatal(err)
		}
		next, err = ApplyStarterPersonalDetails(next, "notes", "")
		if err != nil {
			t.Fatal(err)
		}
		after, err := EncodeDocument(next)
		if err != nil || !bytes.Equal(old, after) {
			t.Fatal("clearing text did not restore canonical old document", err)
		}
	}
}

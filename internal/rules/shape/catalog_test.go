package shape

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestEditionForms(t *testing.T) {
	old := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2014, Version: ruleset.InitialVersion}
	modern := old
	modern.Edition = ruleset.DnD2024
	a, err := Lookup(old, "wolf")
	if err != nil || a.AC != 13 || a.Scores[0] != 12 {
		t.Fatalf("2014 wolf: %+v %v", a, err)
	}
	b, err := Lookup(modern, "wolf")
	if err != nil || b.AC != 12 || b.Scores[0] != 14 {
		t.Fatalf("2024 wolf: %+v %v", b, err)
	}
	o, err := Lookup(modern, "octopus")
	if err != nil || o.Scores[2] != 11 || o.Scores[5] != 4 || !Eligible(modern, 2, o) || Eligible(old, 2, o) {
		t.Fatalf("octopus: %+v %v", o, err)
	}
	e, err := Lookup(modern, "eagle")
	if err != nil || Eligible(modern, 7, e) || !Eligible(modern, 8, e) {
		t.Fatalf("eagle: %+v %v", e, err)
	}
	if KnownLimit(modern, 2) != 4 || KnownLimit(modern, 4) != 6 || KnownLimit(modern, 8) != 8 {
		t.Fatal("known form limit")
	}
}

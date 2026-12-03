package progression

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestMetamagicAcquisitionChronology(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		r := Result{Profile: ruleset.Ref{Edition: edition}}
		at := 3
		if edition == ruleset.DnD2024 {
			at = 2
		}
		if err := applyMetamagic(&r, Step{ClassID: "sorcerer", Metamagic: []string{"quickened"}}, at-1); err == nil {
			t.Fatal("metamagic acquired too early")
		}
		r.Metamagic = MetamagicState{}
		if err := applyMetamagic(&r, Step{ClassID: "sorcerer", Metamagic: []string{"quickened", "extended"}}, at); err != nil || len(r.Metamagic.Known) != 2 || r.Metamagic.Missing != 0 {
			t.Fatal("initial choices", edition, r.Metamagic, err)
		}
		if err := applyMetamagic(&r, Step{ClassID: "fighter", Metamagic: []string{"subtle"}}, 10); err == nil {
			t.Fatal("acquired from wrong class")
		}
		step := Step{ClassID: "sorcerer", ReplaceMetamagic: "extended", NewMetamagic: "subtle"}
		err := applyMetamagic(&r, step, at+1)
		if (err == nil) != (edition == ruleset.DnD2024) {
			t.Fatal("edition replacement", edition, err)
		}
		if edition == ruleset.DnD2024 && (!slices.Contains(r.Metamagic.Known, "subtle") || slices.Contains(r.Metamagic.Known, "extended")) {
			t.Fatal("replacement not applied")
		}
		if err := applyMetamagic(&r, Step{ClassID: "sorcerer"}, 10); err != nil || r.Metamagic.Missing != MetamagicAdditions(r.Profile, 10) {
			t.Fatal("missing quota", r.Metamagic, err)
		}
	}
}

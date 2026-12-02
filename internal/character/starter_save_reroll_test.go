package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestSaveRerollEditionBonus(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ruleset.Ref{Edition: edition}
		e := StarterSaveRerollEvidence{Feature: "fighter-indomitable", Level: 9, Request: roll.Request{D20: true, Disadvantage: true, Terms: []roll.Term{{ID: "ability", Name: "Ability", Flat: 2}}}}
		q, err := starterSaveRerollRequest(p, e)
		if err != nil {
			t.Fatal(err)
		}
		r, err := roll.Manual(q, roll.Faces{D20: []int{15, 3}})
		want := int64(5)
		if edition == ruleset.DnD2024 {
			want += 9
		}
		if err != nil || r.Natural != 3 || r.Total != want {
			t.Fatal("new result and edition bonus", r, err)
		}
		e.Feature, e.Level = "monk-save-reroll", 14
		q, err = starterSaveRerollRequest(p, e)
		if err != nil || len(q.Terms) != 1 {
			t.Fatal("monk reroll does not add fighter bonus", q, err)
		}
		e.Level = 13
		if _, err := starterSaveRerollRequest(p, e); err == nil {
			t.Fatal("premature reroll")
		}
	}
}

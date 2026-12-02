package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestClassDamageReduction(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		p := ProgressionPreview{Progression: progression.Result{Profile: d.Profile, Classes: []magic.ClassLevel{{ClassID: "rogue", Level: 7}}}}
		s := d.Starter
		s.Turn, err = action.NewState(d.Profile, action.Tracked, d.ID)
		if err != nil {
			t.Fatal(err)
		}
		s.Turn, err = action.StartTurn(s.Turn, 1, d.ID, action.Allowance{AttacksPerAction: 1})
		if err != nil {
			t.Fatal(err)
		}
		in, turn, err := starterClassDamageReduction(d.Profile, s, p, StarterDamage{Amount: 21, UseUncannyDodge: true})
		if err != nil || in.Amount != 10 || turn.ReactionAvailable || !s.Turn.ReactionAvailable {
			t.Fatal("uncanny dodge", in, err)
		}
		s.Turn = turn
		if _, _, err := starterClassDamageReduction(d.Profile, s, p, StarterDamage{Amount: 21, UseUncannyDodge: true}); err == nil {
			t.Fatal("reaction reused")
		}
		for _, success := range []bool{true, false} {
			outcome, want := "failure", int64(10)
			if success {
				outcome, want = "success", 0
			}
			in, _, err = starterClassDamageReduction(d.Profile, s, p, StarterDamage{Amount: 21, DexSaveHalf: outcome})
			if err != nil || in.Amount != want {
				t.Fatal("evasion", edition, outcome, in, err)
			}
		}
		s.Conditions.Status = health.UnstableLife
		s.Incapacitated = true
		want := int64(10)
		if edition == ruleset.DnD2014 {
			want = 0
		}
		in, _, err = starterClassDamageReduction(d.Profile, s, p, StarterDamage{Amount: 21, DexSaveHalf: "success"})
		if err != nil || in.Amount != want {
			t.Fatal("edition-specific incapacitation", in, err)
		}
		p.Progression.Classes[0] = magic.ClassLevel{ClassID: "monk", Level: 7}
		s.Incapacitated = false
		s.Conditions.Status = health.ActiveLife
		in, _, err = starterClassDamageReduction(d.Profile, s, p, StarterDamage{Amount: 21, DexSaveHalf: "failure"})
		if err != nil || in.Amount != 10 {
			t.Fatal("monk evasion", in, err)
		}
	}
}

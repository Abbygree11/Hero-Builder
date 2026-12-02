package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestMonkDefensiveReactions(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		p := ProgressionPreview{Progression: progression.Result{Profile: d.Profile, Classes: []magic.ClassLevel{{ClassID: "monk", Level: 4}}}}
		p.Snapshot.Abilities.Scores.DEX = 16
		s := d.Starter
		s.Turn, err = action.NewState(d.Profile, action.Tracked, d.ID)
		if err != nil {
			t.Fatal(err)
		}
		s.Turn, err = action.StartTurn(s.Turn, 1, d.ID, action.Allowance{AttacksPerAction: 1})
		if err != nil {
			t.Fatal(err)
		}
		input := StarterDamage{Amount: 19, Type: damage.Piercing, MonkDefense: "deflect", MonkDefenseFaces: []int{8}}
		out, err := applyStarterMonkDefense(d.Profile, s, p, input, nil)
		if err != nil || out.Amount != 4 || s.Turn.ReactionAvailable || len(s.RollHistory) != 1 {
			t.Fatal("deflection", out, err)
		}
		if _, err := applyStarterMonkDefense(d.Profile, s, p, input, nil); err == nil {
			t.Fatal("reaction reused")
		}
		s.Turn, err = action.StartTurn(s.Turn, 2, d.ID, action.Allowance{AttacksPerAction: 1})
		if err != nil {
			t.Fatal(err)
		}
		out, err = applyStarterMonkDefense(d.Profile, s, p, StarterDamage{Amount: 18, Type: damage.Bludgeoning, MonkDefense: "slow-fall"}, nil)
		if err != nil || out.Amount != 0 || s.Turn.ReactionAvailable {
			t.Fatal("slow fall", out, err)
		}
		input.Type = damage.Fire
		_, _, _, err = starterMonkDefenseRequest(d.Profile, p, input)
		if (err != nil) != (edition == ruleset.DnD2024) {
			t.Fatal("modern attack type restriction", err)
		}
		p.Progression.Classes[0].Level = 13
		if _, _, _, err := starterMonkDefenseRequest(d.Profile, p, input); err != nil {
			t.Fatal("Deflect Energy", err)
		}
	}
}

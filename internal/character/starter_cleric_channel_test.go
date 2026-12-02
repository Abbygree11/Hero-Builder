package character

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestClericChannelOptions(t *testing.T) {
	const pool = "class:cleric:channel-divinity"
	for _, tc := range []struct {
		level int
		dice  int
	}{{2, 1}, {6, 1}, {7, 2}, {13, 3}, {18, 4}} {
		p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: ruleset.DnD2024}, Classes: []magic.ClassLevel{{ClassID: "cleric", Level: tc.level}}}}
		p.Snapshot.Abilities.Scores.WIS = 16
		pools := []resource.Recoverable{{Pool: resource.Pool{Definition: resource.Definition{ID: pool}, State: resource.State{Capacity: 2, Remaining: 1}}}}
		s := StarterSheet{CatalogAbilities: starterCatalogAbilities(p, pools)}
		for _, kind := range []damage.Type{damage.Radiant, damage.Necrotic} {
			a := findTestCatalogAbility(t, s, "cleric-divine-spark-"+string(kind))
			res := a.Action.Resolution
			if a.PoolID != pool || a.Action.Charges != 1 || a.Action.Cost != action.Main || res.Damage[0].Type != kind ||
				res.Damage[0].Dice.Count != tc.dice || res.Damage[0].Dice.Sides != 8 || res.Damage[0].Ability.Stat != damage.WIS ||
				res.SaveStat != damage.CON || !res.HalfOnSave || res.Ability != damage.WIS || !res.Proficiency {
				t.Fatal("Divine Spark", tc, a)
			}
		}
		heal := findTestCatalogAbility(t, s, "cleric-divine-spark-heal").Action.Resolution
		if !heal.externalHealing || heal.Healing.Dice.Count != tc.dice || heal.Healing.Ability.Stat != damage.WIS {
			t.Fatal("external healing", heal)
		}
		if tc.level >= 5 {
			a := findTestCatalogAbility(t, s, "cleric-sear-undead")
			if a.PoolID != pool || a.Action.Charges != 1 || a.Action.Resolution.Damage[0].Dice.Count != 3 ||
				a.Action.Resolution.SaveStat != damage.WIS || a.Action.Resolution.HalfOnSave {
				t.Fatal("sear undead", a)
			}
		} else if slices.ContainsFunc(s.CatalogAbilities, func(a SheetCatalogAbility) bool { return a.ID == "cleric-sear-undead" }) {
			t.Fatal("sear undead acquired early")
		}
		p.Snapshot.Abilities.Scores.WIS = 8
		if starterSearUndeadDice(p) != 1 {
			t.Fatal("sear undead minimum")
		}
		p.Progression.Profile.Edition = ruleset.DnD2014
		for _, a := range starterCatalogAbilities(p, pools) {
			switch a.ID {
			case "cleric-divine-spark-heal", "cleric-divine-spark-radiant", "cleric-divine-spark-necrotic", "cleric-sear-undead":
				t.Fatal("modern ability leaked into 2014")
			}
		}
	}
}

func TestClericChannelMagicActionGate(t *testing.T) {
	profile := completeStarterDocument(t, ruleset.DnD2024).Profile
	turn, err := action.NewState(profile, action.Tracked, "cleric")
	if err != nil {
		t.Fatal(err)
	}
	turn, err = action.StartTurn(turn, 1, "cleric", action.Allowance{AttacksPerAction: 1})
	if err != nil || starterClericMagicBlocked(turn, "cleric-divine-spark-heal") {
		t.Fatal("ordinary Magic action", err)
	}
	turn, err = action.GrantActionSurge(turn)
	if err != nil {
		t.Fatal(err)
	}
	turn, _, err = action.Apply(turn, nil, action.Use{Cost: action.Main, Eligible: true})
	if err != nil || !turn.SurgeAvailable || !starterClericMagicBlocked(turn, "cleric-divine-spark-heal") {
		t.Fatal("2024 Magic action cannot use Action Surge", err)
	}
}

package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterCustomEffectExpiration(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
			if err != nil {
				t.Fatal(err)
			}
			must := func(next Document, err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
				d = next
			}
			sheet := func() StarterSheet {
				t.Helper()
				s, err := ProjectStarterSheet(d, 1)
				if err != nil {
					t.Fatal(err)
				}
				return s
			}
			base := sheet()
			id := fmt.Sprintf("acquired:%064x", 1)
			def := func(id string, n int, expiry *StarterEffectExpiration) StarterCustomAction {
				return StarterCustomAction{ID: id, Name: id, Cost: action.Free, Expiration: expiry,
					Modifiers: []StarterItemModifier{{Target: "armor_class", Amount: n}}}
			}
			defs := []StarterCustomAction{
				def("rounds", 2, &StarterEffectExpiration{Rounds: 2}),
				def("start", 3, &StarterEffectExpiration{TurnStarts: 1}),
				def("end", 4, &StarterEffectExpiration{TurnEnds: 1}),
				def("rest", 5, &StarterEffectExpiration{ShortRest: true}),
				def("condition", 6, &StarterEffectExpiration{ConditionEnded: "poisoned"}),
				def("first", 1, &StarterEffectExpiration{Manual: true}),
				def("second", 2, &StarterEffectExpiration{Concentration: true}),
				def("third", 3, &StarterEffectExpiration{Concentration: true}),
			}
			defs[0].DurationSeconds = 600
			defs[5].EffectGroup, defs[6].EffectGroup = "guard", "guard"
			defs[6].Modifiers = []StarterItemModifier{{Target: "maximum_hp", Amount: 4}}
			item := StarterCustomItemChange{Name: "Effect charm", Actions: defs}
			must(ApplyStarterInventory(d, StarterInventoryChange{Custom: &item}, id))
			use := func(name string) {
				t.Helper()
				must(ApplyStarterInventory(d, StarterInventoryChange{UseCustom: &StarterCustomActionUse{InstanceID: id, ActionID: name}}, ""))
			}
			active := func(name string) bool {
				t.Helper()
				for _, e := range sheet().CustomEffects {
					if e.Name == name {
						return true
					}
				}
				return false
			}
			use("rounds")
			if !active("rounds") {
				t.Fatal("round effect missing")
			}
			must(AdvanceStarterRounds(d, d.Starter.Lifecycle.Sequence+1, 1))
			if s := sheet(); s.ArmorClass != base.ArmorClass+2 || s.CustomEffects[0].Seconds != 600 {
				t.Fatal("round advancement incorrectly changed seconds")
			}
			must(AdvanceStarterRounds(d, d.Starter.Lifecycle.Sequence+1, 1))
			if active("rounds") {
				t.Fatal("round expiration failed")
			}
			must(ApplyStarterTracking(d, action.Tracked))
			must(StartStarterTurn(d, 1, d.ID, 30))
			use("start")
			use("end")
			must(EndStarterOwnTurn(d))
			if active("end") || !active("start") {
				t.Fatal("end-of-turn expiration affected wrong effect")
			}
			must(StartStarterTurn(d, 2, d.ID, 30))
			if active("start") {
				t.Fatal("start-of-turn expiration failed")
			}
			must(ApplyStarterTracking(d, action.Untracked))
			if _, err := ApplyStarterInventory(d, StarterInventoryChange{UseCustom: &StarterCustomActionUse{InstanceID: id, ActionID: "condition"}}, ""); err == nil {
				t.Fatal("accepted absent condition")
			}
			must(SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "poisoned", Enabled: true}))
			use("condition")
			must(SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "poisoned", Enabled: false}))
			if active("condition") {
				t.Fatal("condition expiration failed")
			}
			use("rest")
			must(ApplyStarterRest(d, ConfirmedStarterRest{Event: resource.LongRest}, d.Starter.Lifecycle.Sequence+1, 28800))
			if active("rest") {
				t.Fatal("long rest did not end short-rest effect")
			}
			use("first")
			use("second")
			if active("first") || !active("second") || starterConcentration(d.Starter) < 0 {
				t.Fatal("exclusive replacement or concentration failed")
			}
			must(ApplyStarterManualHP(d, int64(base.Session.HP.Maximum)+4))
			use("third")
			if active("second") || !active("third") || sheet().Session.HP.Current != base.Session.HP.Maximum {
				t.Fatal("concentration replacement did not clamp HP")
			}
			must(SetStarterIncapacitated(d, true))
			if active("third") || starterConcentration(d.Starter) >= 0 {
				t.Fatal("incapacitation did not end custom concentration")
			}
		})
	}
}

package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterCustomItemActionsAndTimedEffects(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
			if err != nil {
				t.Fatal(err)
			}
			apply := func(c StarterInventoryChange, id string) {
				t.Helper()
				next, err := ApplyStarterInventory(d, c, id)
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
			charmID, tonicID := fmt.Sprintf("acquired:%064x", 1), fmt.Sprintf("acquired:%064x", 2)
			charm := StarterCustomItemChange{Name: "Timed charm",
				Charges: &StarterCustomChargeRule{Capacity: 3, MaxSpend: 1, Cost: action.Main, RecoveryEvent: "long_rest"},
				Actions: []StarterCustomAction{{ID: "guard", Name: "Guard", Cost: action.Bonus, Charges: 1, DurationSeconds: 60,
					Modifiers: []StarterItemModifier{{Target: "armor_class", Amount: 2}}}},
			}
			tonic := StarterCustomItemChange{Name: "Vigor tonic", Kind: inventory.Consumable, Actions: []StarterCustomAction{{ID: "drink", Name: "Vigor", Cost: action.Main, Consume: true, DurationSeconds: 120,
				Modifiers: []StarterItemModifier{{Target: "maximum_hp", Amount: 4}}}}}
			apply(StarterInventoryChange{Custom: &charm}, charmID)
			apply(StarterInventoryChange{Custom: &tonic}, tonicID)
			use := StarterInventoryChange{UseCustom: &StarterCustomActionUse{InstanceID: charmID, ActionID: "guard"}}
			d, err = ApplyStarterTracking(d, action.Tracked)
			if err != nil {
				t.Fatal(err)
			}
			d, err = StartStarterTurn(d, 1, d.ID, 30)
			if err != nil {
				t.Fatal(err)
			}
			apply(use, "")
			if s := sheet(); s.ArmorClass != base.ArmorClass+2 || d.Starter.ItemCharges[charmID] != 2 || d.Starter.Turn.BonusAvailable || !d.Starter.Turn.MainAvailable || len(s.CustomEffects) != 1 {
				t.Fatal("ability action/charge/effect not applied", s.CustomEffects)
			}
			if _, err := ApplyStarterInventory(d, use, ""); err == nil {
				t.Fatal("same turn bonus reused")
			}
			apply(StarterInventoryChange{UseCustom: &StarterCustomActionUse{InstanceID: tonicID, ActionID: "drink"}}, "")
			if s := sheet(); s.Session.HP.Maximum != base.Session.HP.Maximum+4 || s.Session.HP.Current != base.Session.HP.Current || len(s.CustomEffects) != 2 || d.Starter.Turn.MainAvailable {
				t.Fatal("consumable effect failed", s.CustomEffects)
			}
			if _, ok := d.Starter.CustomItemActions[tonicID]; ok {
				t.Fatal("consumed item action retained")
			}
			d, err = ApplyStarterTracking(d, action.Untracked)
			if err != nil {
				t.Fatal(err)
			}
			apply(use, "")
			if s := sheet(); s.ArmorClass != base.ArmorClass+2 || len(s.CustomEffects) != 2 || d.Starter.ItemCharges[charmID] != 1 {
				t.Fatal("repeated activation stacked or failed to charge")
			}
			charm.InstanceID = charmID
			charm.Actions[0].Modifiers[0].Amount = 5
			apply(StarterInventoryChange{Custom: &charm}, "")
			if s := sheet(); s.ArmorClass != base.ArmorClass+2 {
				t.Fatal("editing definition mutated active effect")
			}
			apply(StarterInventoryChange{Remove: &StarterItemRemoval{InstanceID: charmID, Quantity: 1}}, "")
			if s := sheet(); s.ArmorClass != base.ArmorClass+2 || len(s.CustomEffects) != 2 {
				t.Fatal("removal ended independent effect")
			}
			d, err = ApplyStarterManualHP(d, int64(base.Session.HP.Maximum)+4)
			if err != nil {
				t.Fatal(err)
			}
			d, err = AdvanceStarterTime(d, d.Starter.Lifecycle.Sequence+1, 60)
			if err != nil {
				t.Fatal(err)
			}
			s := sheet()
			if s.ArmorClass != base.ArmorClass || len(s.CustomEffects) != 1 || s.CustomEffects[0].Seconds != 60 {
				t.Fatal("elapsed effect not removed", s.CustomEffects)
			}
			apply(StarterInventoryChange{EndCustomEffect: &s.CustomEffects[0].ID}, "")
			if s := sheet(); s.Session.HP.Maximum != base.Session.HP.Maximum || s.Session.HP.Current != base.Session.HP.Maximum || len(s.CustomEffects) != 0 {
				t.Fatal("maximum HP was not clamped on effect end")
			}
		})
	}
}

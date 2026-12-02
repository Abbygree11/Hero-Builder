package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterCustomActionResolution(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
			if err != nil {
				t.Fatal(err)
			}
			apply := func(c StarterInventoryChange, id string) {
				t.Helper()
				next, err := ApplyStarterInventoryWithRNG(d, c, id, func(sides int) (int, error) { return 2, nil })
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
			id := fmt.Sprintf("acquired:%064x", 1)
			item := StarterCustomItemChange{Name: "Arc wand", Charges: &StarterCustomChargeRule{Capacity: 5, MaxSpend: 1, Cost: action.Main, RecoveryEvent: "none"},
				Actions: []StarterCustomAction{
					{ID: "arc", Name: "Arc", Cost: action.Main, Charges: 1, Resolution: &StarterActionResolution{Mode: "attack", Ability: damage.INT, Proficiency: true, Flat: 2,
						Damage: damage.Formula{{Type: damage.Fire, Dice: &dice.Pool{Count: 1, Sides: 6}, Flat: 1}, {Type: damage.Cold, Flat: 3}}}},
					{ID: "burst", Name: "Burst", Cost: action.Main, Charges: 1, Resolution: &StarterActionResolution{Mode: "save", Ability: damage.INT, Proficiency: true, SaveStat: damage.DEX, HalfOnSave: true,
						Damage: damage.Formula{{Type: damage.Fire, Dice: &dice.Pool{Count: 1, Sides: 8}, Flat: 1}, {Type: damage.Fire, Flat: 2}, {Type: damage.Cold, Flat: 3}}}},
				}}
			apply(StarterInventoryChange{Custom: &item}, id)
			s := sheet()
			ac := 100
			use := func(ability string, input *StarterActionRollInput) StarterInventoryChange {
				return StarterInventoryChange{UseCustom: &StarterCustomActionUse{InstanceID: id, ActionID: ability, Roll: input}}
			}
			apply(use("arc", &StarterActionRollInput{TargetAC: &ac, AttackFaces: []int{1}}), "")
			s = sheet()
			if len(s.RollHistory) != 1 || s.RollHistory[0].ActionOutcome != "miss" || d.Starter.ItemCharges[id] != 4 {
				t.Fatal("miss failed to spend charge or rolled damage")
			}
			invalid := use("arc", &StarterActionRollInput{AttackFaces: []int{20}, DamageFaces: []int{7, 2}})
			if _, err := ApplyStarterInventory(d, invalid, ""); err == nil || d.Starter.ItemCharges[id] != 4 || len(d.Starter.RollHistory) != 1 {
				t.Fatal("invalid dice did not roll back")
			}
			apply(use("arc", &StarterActionRollInput{TargetAC: &ac, AttackFaces: []int{20}, DamageFaces: []int{2, 4}}), "")
			s = sheet()
			if len(s.RollHistory) != 3 || s.RollHistory[1].ActionOutcome != "critical" ||
				s.RollHistory[1].Total != wireDecimal(22+s.Modifiers.INT+int(s.Proficiency)) ||
				s.RollHistory[2].Damage.ByType[damage.Fire] != 7 || s.RollHistory[2].Damage.ByType[damage.Cold] != 3 {
				t.Fatal("critical action evidence failed", s.RollHistory)
			}
			apply(use("burst", &StarterActionRollInput{SaveResult: "success", DamageFaces: []int{4}}), "")
			s = sheet()
			if len(s.RollHistory) != 5 || s.RollHistory[3].Total != wireDecimal(8+s.Modifiers.INT+int(s.Proficiency)) ||
				s.RollHistory[4].Damage.Total != 4 || s.RollHistory[4].Damage.ByType[damage.Fire] != 3 ||
				s.RollHistory[4].Damage.ByType[damage.Cold] != 1 || s.RollHistory[4].ActionOutcome != "half" {
				t.Fatal("save DC and reduced typed damage failed", s.RollHistory)
			}
			potionID := fmt.Sprintf("acquired:%064x", 2)
			potion := StarterCustomItemChange{Name: "Recovery tonic", Kind: inventory.Consumable, Actions: []StarterCustomAction{
				{ID: "drink", Name: "Recover", Cost: action.Bonus, Consume: true, Resolution: &StarterActionResolution{Mode: "automatic",
					Healing: &StarterActionAmount{Dice: &dice.Pool{Count: 1, Sides: 4}, Flat: 2},
					Temporary: &StarterActionAmount{Flat: 5}}},
			}}
			apply(StarterInventoryChange{Custom: &potion}, potionID)
			d, err = ApplyStarterManualHP(d, 1)
			if err != nil {
				t.Fatal(err)
			}
			apply(StarterInventoryChange{UseCustom: &StarterCustomActionUse{InstanceID: potionID, ActionID: "drink", Roll: &StarterActionRollInput{HealingFaces: []int{3}}}}, "")
			s = sheet()
			if s.Session.HP.Current != min(s.Session.HP.Maximum, 6) || s.Session.HP.Temporary != 5 || len(s.RollHistory) != 7 ||
				s.RollHistory[5].ActionPhase != "healing" || s.RollHistory[6].ActionPhase != "temporary" {
				t.Fatal("recovery action failed", s.Session.HP, s.RollHistory)
			}
			if _, ok := d.Starter.CustomItemActions[potionID]; ok {
				t.Fatal("consumed potion action retained")
			}
			// A fixed resolution survives removal of the originating item.
			apply(StarterInventoryChange{Remove: &StarterItemRemoval{InstanceID: id, Quantity: 1}}, "")
			if s := sheet(); s.RollHistory[4].Damage.Total != 4 || s.RollHistory[1].ActionName != "Arc" {
				t.Fatal("roll evidence lost on removal")
			}
		})
	}
}

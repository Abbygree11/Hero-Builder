package character

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterConditionRules(t *testing.T) {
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
			toggle := func(id string, on bool) {
				t.Helper()
				must(SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: id, Enabled: on}))
			}
			base := sheet()
			id := fmt.Sprintf("acquired:%064x", 1)
			item := StarterCustomItemChange{Name: "Protective talisman", Modifiers: []StarterItemModifier{
				{Target: "condition_immunity", TargetID: "charmed"},
				{Target: "condition_save_advantage", TargetID: "frightened"},
			}, Actions: []StarterCustomAction{{ID: "focus", Name: "Focus", Cost: action.Free, Expiration: &StarterEffectExpiration{Concentration: true},
				Modifiers: []StarterItemModifier{{Target: "armor_class", Amount: 2}}}}}
			must(ApplyStarterInventory(d, StarterInventoryChange{Custom: &item}, id))
			must(ApplyStarterInventory(d, StarterInventoryChange{ActivateMagic: &id}, ""))
			if _, err := SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "charmed", Enabled: true}); err == nil {
				t.Fatal("immune condition accepted")
			}
			must(ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SavingThrow, ID: "wis", AgainstCondition: "frightened", Faces: &roll.Faces{D20: []int{2, 15}}}, nil))
			if r := d.Starter.RollHistory[len(d.Starter.RollHistory)-1].Free.Result; !r.Advantage || r.Natural != 15 {
				t.Fatal("condition save protection not applied")
			}
			toggle("invisible", true)
			if edition == ruleset.DnD2024 && !sheet().Initiative.Advantage {
				t.Fatal("2024 invisible initiative advantage missing")
			}
			toggle("invisible", false)
			toggle("blinded", true)
			must(ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SkillCheck, ID: "perception", Sense: "sight"}, nil))
			if r := sheet().RollHistory[len(d.Starter.RollHistory)-1]; r.Outcome != "automatic_failure" || r.ConditionReason != "blinded" || len(r.D20) != 0 {
				t.Fatal("sight failure not recorded independently")
			}
			toggle("blinded", false)
			toggle("deafened", true)
			must(ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SkillCheck, ID: "perception", Sense: "hearing"}, nil))
			toggle("deafened", false)
			must(ApplyStarterInventory(d, StarterInventoryChange{UseCustom: &StarterCustomActionUse{InstanceID: id, ActionID: "focus"}}, ""))
			toggle("paralyzed", true)
			if s := sheet(); !s.CannotAct || *s.EffectiveSpeed != 0 || len(s.CustomEffects) != 0 || s.ArmorClass != base.ArmorClass {
				t.Fatal("paralysis failed to stop concentration or movement")
			}
			if _, err := ApplyStarterInventory(d, StarterInventoryChange{UseCustom: &StarterCustomActionUse{InstanceID: id, ActionID: "focus"}}, ""); err == nil {
				t.Fatal("paralyzed actor used an action")
			}
			must(ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SavingThrow, ID: "str"}, nil))
			if e := d.Starter.RollHistory[len(d.Starter.RollHistory)-1]; e.Forced == nil || e.Free != nil || e.Forced.Reason != "paralyzed" {
				t.Fatal("saving throw failure was not stored")
			}
			if _, err := ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SavingThrow, ID: "dex", Faces: &roll.Faces{D20: []int{20}}}, nil); err == nil {
				t.Fatal("dice accepted for automatic failure")
			}
			toggle("paralyzed", false)
			toggle("stunned", true)
			if s := sheet(); !s.CannotAct || edition == ruleset.DnD2014 && *s.EffectiveSpeed != 0 || edition == ruleset.DnD2024 && *s.EffectiveSpeed != *base.EffectiveSpeed {
				t.Fatal("stunned movement did not follow edition")
			}
			toggle("stunned", false)
			toggle("petrified", true)
			if s := sheet(); len(s.DamageResistances) != 13 || !slices.Contains(s.ConditionImmunities, "poisoned") {
				t.Fatal("petrification defenses missing")
			}
			must(ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Type: damage.Fire, Amount: 4}}))
			if sheet().Session.HP.Current != base.Session.HP.Current-2 {
				t.Fatal("petrified damage not resisted")
			}
			toggle("petrified", false)
			hp := sheet().Session.HP.Current
			toggle("unconscious", true)
			if s := sheet(); !s.CannotAct || s.Session.HP.Current != hp {
				t.Fatal("manual unconsciousness changed HP")
			}
			toggle("unconscious", false)
			if s := sheet(); s.CannotAct || !slices.Contains(s.PersonalConditions, "prone") {
				t.Fatal("waking did not preserve prone")
			}
			toggle("prone", false)
		})
	}
}

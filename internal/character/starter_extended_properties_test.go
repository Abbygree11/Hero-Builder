package character

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterExtendedProperties(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d := scrollWizard(t, edition)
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
			checkRow := func(s StarterSheet, kind check.Kind, id string) SheetCheck {
				t.Helper()
				for _, c := range s.Checks {
					if c.Kind == kind && c.ID == id {
						return c
					}
				}
				t.Fatalf("missing check %s/%s", kind, id)
				return SheetCheck{}
			}
			base := sheet()
			id := fmt.Sprintf("acquired:%064x", 1)
			when := &effect.FactCondition{All: []string{"unarmored", "no_shield"}, Any: []string{"poisoned", "grappled"}, None: []string{"restrained"}}
			charm := StarterCustomItemChange{Name: "Many-faceted charm", Modifiers: []StarterItemModifier{
				{Target: "str", Operation: "minimum", Amount: 19},
				{Target: "str", Operation: "maximum", Amount: 17},
				{Target: "skill_bonus", TargetID: "stealth", Amount: 3},
				{Target: "ability_check_bonus", TargetID: "dex", Amount: 1},
				{Target: "save_bonus", TargetID: "con", Amount: 2},
				{Target: "save_bonus", TargetID: "con", Operation: "advantage"},
				{Target: "save_bonus", TargetID: "con", Operation: "disadvantage", Condition: "poisoned"},
				{Target: "initiative", Amount: 4},
				{Target: "walking_speed", Amount: 10, When: when},
				{Target: "maximum_hp", Amount: 4, When: when},
				{Target: "resistance", TargetID: "fire"},
				{Target: "resistance", TargetID: "fire"},
				{Target: "vulnerability", TargetID: "fire"},
				{Target: "immunity", TargetID: "cold"},
			}}
			must(ApplyStarterInventory(d, StarterInventoryChange{Custom: &charm}, id))
			must(ApplyStarterInventory(d, StarterInventoryChange{ActivateMagic: &id}, ""))
			s := sheet()
			if s.Abilities.STR != 17 || s.Initiative.Total != base.Initiative.Total+5 ||
				checkRow(s, check.SkillCheck, "stealth").Total != checkRow(base, check.SkillCheck, "stealth").Total+4 ||
				checkRow(s, check.SavingThrow, "con").Total != checkRow(base, check.SavingThrow, "con").Total+2 ||
				!checkRow(s, check.SavingThrow, "con").Advantage ||
				*s.EffectiveSpeed != *base.EffectiveSpeed || s.Session.HP.Maximum != base.Session.HP.Maximum {
				t.Fatal("extended property projection differs", s.Initiative, s.Abilities)
			}
			if !slices.Contains(s.DamageResistances, damage.Fire) || !slices.Contains(s.DamageImmunities, damage.Cold) || !slices.Contains(s.DamageVulnerabilities, damage.Fire) {
				t.Fatal("typed defenses not projected")
			}
			v, err := ProjectStarterDocument(d)
			if err != nil {
				t.Fatal(err)
			}
			calc := v.Build.Preview.Starter.Preview
			if got, err := starterDamageAfterDefenses(d.Profile, d.Starter, calc, StarterDamage{Type: damage.Fire, Amount: 9}); err != nil || got != 8 {
				t.Fatal("resistance/vulnerability composition", got, err)
			}
			must(ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Type: damage.Cold, Amount: 100}}))
			if sheet().Session.HP.Current != base.Session.HP.Current {
				t.Fatal("immunity did not prevent damage")
			}
			must(ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SavingThrow, ID: "con", Faces: &roll.Faces{D20: []int{2, 15}}}, nil))
			if last := d.Starter.RollHistory[len(d.Starter.RollHistory)-1].Free.Result; !last.Advantage || last.Natural != 15 {
				t.Fatal("advantage not applied to actual save")
			}
			must(ApplyStarterTracking(d, action.Tracked))
			must(StartStarterTurn(d, 1, d.ID, int(*s.EffectiveSpeed)))
			must(ApplyStarterManualSpend(d, StarterManualSpend{Cost: action.Move, Distance: 5, Confirmed: true}))
			must(SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "poisoned", Enabled: true}))
			s = sheet()
			if *s.EffectiveSpeed != *base.EffectiveSpeed+10 || s.Turn.MovementRemaining != *base.EffectiveSpeed+5 || s.Session.HP.Maximum != base.Session.HP.Maximum+4 {
				t.Fatal("combined condition did not update speed/HP", s.Turn, s.Session.HP)
			}
			if c := checkRow(s, check.SavingThrow, "con"); c.Advantage || c.Disadvantage {
				t.Fatal("opposite modes failed to cancel")
			}
			must(ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SavingThrow, ID: "con", Faces: &roll.Faces{D20: []int{12}}}, nil))
			must(ApplyStarterManualHP(d, int64(s.Session.HP.Maximum)))
			must(SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "poisoned", Enabled: false}))
			s = sheet()
			if s.Session.HP.Current != base.Session.HP.Maximum || s.Session.HP.Maximum != base.Session.HP.Maximum || s.Turn.MovementRemaining != *base.EffectiveSpeed-5 {
				t.Fatal("conditional effect removal failed to clamp HP/movement")
			}
			must(SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "grappled", Enabled: true}))
			if sheet().Session.HP.Maximum != base.Session.HP.Maximum+4 || sheet().Turn.MovementRemaining != 0 {
				t.Fatal("second Any fact or grapple override failed")
			}
			must(SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "restrained", Enabled: true}))
			if sheet().Session.HP.Maximum != base.Session.HP.Maximum {
				t.Fatal("None condition did not deactivate effect")
			}
			must(SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "restrained", Enabled: false}))
			must(SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "grappled", Enabled: false}))
			must(ApplyStarterTracking(d, action.Untracked))
			must(ApplyStarterInventory(d, StarterInventoryChange{DeactivateMagic: &id}, ""))
			s = sheet()
			if s.Abilities != base.Abilities || s.Initiative.Total != base.Initiative.Total || slices.Contains(s.DamageImmunities, damage.Cold) {
				t.Fatal("deactivation left extended properties")
			}
			weaponID, plainID := fmt.Sprintf("acquired:%064x", 2), fmt.Sprintf("acquired:%064x", 3)
			blade := StarterCustomItemChange{Name: "Accurate dagger", Kind: inventory.Weapon, WeaponBase: "dagger",
				Modifiers: []StarterItemModifier{{Target: "weapon_attack", Operation: "advantage"}}}
			must(ApplyStarterInventory(d, StarterInventoryChange{Custom: &blade}, weaponID))
			must(ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "dagger", Quantity: 1}}, plainID))
			preview := func(id string) StarterWeaponView {
				t.Helper()
				w, err := ProjectStarterWeapon(d, 1, StarterWeaponChange{ItemID: id, Mode: weapon.Melee, Hands: 1, Distance: 5, Eligible: true})
				if err != nil {
					t.Fatal(err)
				}
				return w
			}
			if !preview(weaponID).Advantage || preview(plainID).Advantage {
				t.Fatal("weapon mode leaked to another instance")
			}
		})
	}
}

func TestRejectInvalidExtendedProperties(t *testing.T) {
	for _, row := range []StarterItemModifier{
		{Target: "save_bonus", TargetID: "wrong", Amount: 1},
		{Target: "resistance", TargetID: "fire", Amount: 1},
		{Target: "weapon_attack", Operation: "advantage", Amount: 1},
		{Target: "con", Operation: "minimum", Amount: 31},
		{Target: "walking_speed", Amount: 3, PerLevel: 1},
		{Target: "armor_class", Amount: 1, When: &effect.FactCondition{All: []string{"unknown"}}},
		{Target: "armor_class", Amount: 1, When: &effect.FactCondition{All: []string{"unarmored"}, None: []string{"unarmored"}}},
	} {
		if err := validateStarterItemModifiers([]StarterItemModifier{row}); err == nil {
			t.Fatal("accepted invalid property", row)
		}
	}
}

package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterCustomWeaponProperties(t *testing.T) {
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
			preview := func(id string) StarterWeaponView {
				t.Helper()
				v, err := ProjectStarterWeapon(d, 1, StarterWeaponChange{ItemID: id, Mode: weapon.Melee, Hands: 1, Distance: 5, Eligible: true})
				if err != nil {
					t.Fatal(err)
				}
				return v
			}
			baseHP := sheet().Session.HP.Maximum
			customID, ordinaryID := fmt.Sprintf("acquired:%064x", 1), fmt.Sprintf("acquired:%064x", 2)
			c := StarterCustomItemChange{Name: "Ember dagger", Kind: inventory.Weapon, WeaponBase: "dagger", RequiresAttunement: true, Modifiers: []StarterItemModifier{
				{Target: "weapon_attack", Amount: 2},
				{Target: "weapon_damage", Amount: 3},
				{Target: "weapon_damage", Component: &damage.Component{Type: damage.Fire, Dice: &dice.Pool{Count: 1, Sides: 6}}, Condition: "no_shield"},
				{Target: "con", Amount: 2},
			}}
			apply(StarterInventoryChange{Custom: &c}, customID)
			apply(StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "dagger", Quantity: 1}}, ordinaryID)
			ordinary := preview(ordinaryID)
			if v := preview(customID); v.AttackBonus != ordinary.AttackBonus || len(v.Damage) != 1 {
				t.Fatal("unattuned weapon received magical bonuses", v)
			}
			apply(StarterInventoryChange{Attune: &customID}, "")
			if v := preview(customID); v.AttackBonus != ordinary.AttackBonus+2 || len(v.Damage) != 2 || v.Damage[0].Flat != ordinary.Damage[0].Flat+3 || v.Damage[1].Type != "fire" {
				t.Fatal("weapon-local properties missing", v)
			}
			if v := preview(ordinaryID); v.AttackBonus != ordinary.AttackBonus || len(v.Damage) != 1 {
				t.Fatal("weapon-local bonuses leaked to another instance", v)
			}
			if s := sheet(); s.Session.HP.Maximum != baseHP {
				t.Fatal("attunement alone applied wearer property")
			}
			apply(StarterInventoryChange{ActivateMagic: &customID}, "")
			if s := sheet(); s.Session.HP.Maximum != baseHP+1 {
				t.Fatal("wearer CON property missing")
			}
			d, err = ApplyStarterManualHP(d, int64(baseHP)+1)
			if err != nil {
				t.Fatal(err)
			}
			d, err = ApplyStarterTracking(d, action.Tracked)
			if err != nil {
				t.Fatal(err)
			}
			d, err = StartStarterTurn(d, 1, d.ID, 30)
			if err != nil {
				t.Fatal(err)
			}
			target := WeaponTarget{AC: 5, Creature: true, Size: "medium"}
			d, err = ApplyStarterWeaponAttack(d, StarterWeaponChange{ItemID: customID, Mode: weapon.Melee, Hands: 1, Distance: 5, Eligible: true, Target: target, Attack: roll.Faces{D20: []int{10}}, Damage: &WeaponDamageFaces{Initial: []int{2}, Extra: []int{3}}})
			if err != nil {
				t.Fatal(err)
			}
			if s := sheet(); s.RollHistory[0].WeaponName != c.Name || s.RollHistory[0].Damage.ByType[damage.Fire] != 3 {
				t.Fatal("manual custom weapon history missing", s.RollHistory)
			}
			d, err = StartStarterTurn(d, 2, d.ID, 30)
			if err != nil {
				t.Fatal(err)
			}
			d, err = ApplyStarterDigitalWeaponAttack(d, StarterWeaponChange{ItemID: customID, Mode: weapon.Ranged, Hands: 1, Distance: 10, Eligible: true, Target: target}, func(sides int) (int, error) {
				if sides == 20 {
					return 20, nil
				}
				return 2, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if s := sheet(); s.Session.HP.Maximum != baseHP || s.Session.HP.Current != baseHP || len(s.CustomItemModifiers) != 0 ||
				len(s.AttunedItemIDs) != 0 || len(s.ActiveMagicItemIDs) != 0 || s.RollHistory[1].WeaponName != c.Name || s.RollHistory[1].Damage.ByType[damage.Fire] != 4 {
				t.Fatal("thrown weapon cleanup or historical critical damage failed", s.RollHistory)
			}
			if v := preview(ordinaryID); v.AttackBonus != ordinary.AttackBonus || len(v.Damage) != 1 {
				t.Fatal("removed weapon left local bonuses", v)
			}
		})
	}
}

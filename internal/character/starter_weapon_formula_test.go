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

func TestStarterCustomWeaponFormulaAndAttacks(t *testing.T) {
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
			id := fmt.Sprintf("acquired:%064x", 1)
			item := StarterCustomItemChange{
				Name: "Elemental blade", Kind: inventory.Weapon, WeaponBase: "longsword",
				WeaponDamage: damage.Formula{
					{Type: damage.Fire, Dice: &dice.Pool{Count: 3, Sides: 8}, Flat: 2},
					{Type: damage.Cold, Dice: &dice.Pool{Count: 1, Sides: 4}, Flat: 1, Ability: &damage.AbilityTerm{Stat: damage.WIS, Coefficient: 1}},
				},
				UseAttackAbility: true,
				WeaponAttacks: []inventory.Attack{
					{ID: "arc", Name: "Arc", Mode: inventory.OverrideDamage, Damage: damage.Formula{
						{Type: damage.Psychic, Dice: &dice.Pool{Count: 2, Sides: 100}, Flat: 3},
					}},
					{ID: "sweep", Name: "Sweep", Mode: inventory.InheritDamage},
				},
				Modifiers: []StarterItemModifier{{Target: "weapon_damage", Amount: 1}},
			}
			apply(StarterInventoryChange{Custom: &item}, id)
			preview := func(variant string, hands int) StarterWeaponView {
				t.Helper()
				v, err := ProjectStarterWeapon(d, 1, StarterWeaponChange{ItemID: id, AttackID: variant, Mode: weapon.Melee, Hands: hands, Distance: 5, Eligible: true})
				if err != nil {
					t.Fatal(err)
				}
				return v
			}
			s, err := ProjectStarterSheet(d, 1)
			if err != nil {
				t.Fatal(err)
			}
			base := preview("", 1)
			if base.NormalDiceCount != 3 || base.CriticalDiceCount != 6 || base.DiceSides != 8 || len(base.Damage) != 2 ||
				base.Damage[0].Type != "fire" || int(base.Damage[0].Flat) != 3+s.Modifiers.STR ||
				int(base.Damage[1].Flat) != 1+s.Modifiers.WIS {
				t.Fatal("base formula not resolved", base)
			}
			if two := preview("sweep", 2); two.AttackName != "Sweep" || two.DiceSides != 8 || two.NormalDiceCount != 3 {
				t.Fatal("inherited custom formula changed with grip", two)
			}
			arc := preview("arc", 1)
			if arc.AttackName != "Arc" || arc.DiceSides != 100 || arc.NormalDiceCount != 2 || arc.Damage[0].Flat != 4 || len(arc.Damage) != 1 {
				t.Fatal("override did not replace base formula", arc)
			}
			if _, err := ProjectStarterWeapon(d, 1, StarterWeaponChange{ItemID: id, AttackID: "missing", Mode: weapon.Melee, Hands: 1, Eligible: true}); err == nil {
				t.Fatal("unknown variant accepted")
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
			d, err = ApplyStarterWeaponAttack(d, StarterWeaponChange{ItemID: id, AttackID: "sweep", Mode: weapon.Melee, Hands: 1, Distance: 5, Eligible: true, Target: target, Attack: roll.Faces{D20: []int{10}}, Damage: &WeaponDamageFaces{Initial: []int{2, 2, 2}, Extra: []int{3}}})
			if err != nil {
				t.Fatal(err)
			}
			d, err = StartStarterTurn(d, 2, d.ID, 30)
			if err != nil {
				t.Fatal(err)
			}
			d, err = ApplyStarterDigitalWeaponAttack(d, StarterWeaponChange{ItemID: id, AttackID: "arc", Mode: weapon.Melee, Hands: 1, Distance: 5, Eligible: true, Target: target}, func(sides int) (int, error) {
				if sides == 20 {
					return 20, nil
				}
				return 2, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			d, err = ApplyStarterTracking(d, action.Untracked)
			if err != nil {
				t.Fatal(err)
			}
			item.InstanceID = id
			item.WeaponAttacks = nil
			item.WeaponDamage = nil
			item.UseAttackAbility = false
			apply(StarterInventoryChange{Custom: &item}, "")
			s, err = ProjectStarterSheet(d, 1)
			if err != nil {
				t.Fatal(err)
			}
			if len(s.RollHistory) != 2 || s.RollHistory[0].AttackName != "Sweep" ||
				s.RollHistory[0].Damage.ByType[damage.Fire] != wireDecimal(9+s.Modifiers.STR) ||
				s.RollHistory[1].AttackName != "Arc" || s.RollHistory[1].Damage.Total != 12 {
				t.Fatal("historical custom attack changed after edit", s.RollHistory)
			}
			if reset := preview("", 1); reset.NormalDiceCount != 1 || reset.DiceSides != 8 || len(reset.Damage) != 1 {
				t.Fatal("catalog inheritance not restored", reset)
			}
		})
	}
}

// Unknown AC never requires an invented target or a repeated roll.
func TestStarterWeaponConfirmationWithoutAC(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		for _, mode := range []action.Mode{action.Untracked, action.Tracked} {
			d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
			if err != nil {
				t.Fatal(err)
			}
			id := fmt.Sprintf("acquired:%064x", 1)
			d, err = ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "dagger", Quantity: 1}}, id)
			if err != nil {
				t.Fatal(err)
			}
			if mode == action.Tracked {
				d, err = ApplyStarterTracking(d, mode)
				if err != nil {
					t.Fatal(err)
				}
				d, err = StartStarterTurn(d, 1, d.ID, 30)
				if err != nil {
					t.Fatal(err)
				}
			}
			c := StarterWeaponChange{ItemID: id, Mode: weapon.Melee, Hands: 1, Distance: 5, Eligible: true, Attack: roll.Faces{D20: []int{12}}, Damage: &WeaponDamageFaces{Initial: []int{3}}}
			rolled, err := ApplyStarterWeaponAttack(d, c)
			if err != nil {
				t.Fatal(err)
			}
			seq := pendingStarterWeaponSequence(rolled.Starter)
			if seq < 1 || rolled.Starter.LastWeaponAttack.Outcome.Kind != inventory.AttackUnresolved {
				t.Fatal("pending result missing")
			}
			for _, hit := range []bool{false, true} {
				resolved, err := ApplyStarterWeaponConfirmation(rolled, StarterWeaponConfirmation{Sequence: seq, Hit: hit})
				if err != nil {
					t.Fatal(err)
				}
				if pendingStarterWeaponSequence(resolved.Starter) != 0 || resolved.Starter.Turn.MainAvailable != rolled.Starter.Turn.MainAvailable || resolved.Starter.Turn.AttacksRemaining != rolled.Starter.Turn.AttacksRemaining || resolved.Starter.LastWeaponAttack.Outcome.Roll.Natural != 12 {
					t.Fatal("confirmation repeated attack or changed dice")
				}
				view, err := ProjectStarterSheet(resolved, 1)
				if err != nil {
					t.Fatal(err)
				}
				row := view.RollHistory[len(view.RollHistory)-1]
				want := "miss"
				if hit {
					want = "hit"
				}
				if row.Outcome != want || (row.Damage != nil) != hit {
					t.Fatal("confirmed outcome projection", row)
				}
				if _, err := ApplyStarterWeaponConfirmation(resolved, StarterWeaponConfirmation{Sequence: seq, Hit: !hit}); err == nil {
					t.Fatal("duplicate confirmation")
				}
				b, err := EncodeDocument(resolved)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := DecodeDocument(b); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

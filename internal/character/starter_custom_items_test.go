package character

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterCustomItemModifiers(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d := scrollWizard(t, edition)
			project := func() (StarterSheet, WeaponAttackPreview) {
				t.Helper()
				s, err := ProjectStarterSheet(d, 1)
				if err != nil {
					t.Fatal(err)
				}
				w, err := PreviewSavedWeaponAttack(d.savedStarter(), WeaponAttackRequest{WeaponID: "quarterstaff", Mode: weapon.Melee, Hands: 1, Distance: 5})
				if err != nil {
					t.Fatal(err)
				}
				return s, w
			}
			apply := func(c StarterInventoryChange, id string) {
				t.Helper()
				next, err := ApplyStarterInventory(d, c, id)
				if err != nil {
					t.Fatal(err)
				}
				d = next
			}
			spell := func(s StarterSheet, id string) SheetSpellMode {
				t.Helper()
				for _, spell := range s.Spells {
					if spell.ID == id {
						return spell.Modes[0]
					}
				}
				t.Fatalf("missing spell %s", id)
				return SheetSpellMode{}
			}
			base, baseWeapon := project()
			id := fmt.Sprintf("acquired:%064x", 1)
			c := StarterCustomItemChange{Name: "Test charm", RequiresAttunement: true, Modifiers: []StarterItemModifier{
				{Target: "str", Amount: 2},
				{Target: "str", Amount: 2},
				{Target: "armor_class", Amount: 1},
				{Target: "armor_class", PerLevel: 1},
				{Target: "weapon_attack", Amount: 2},
				{Target: "weapon_damage", Amount: 3},
				{Target: "spell_attack", Amount: 4},
				{Target: "spell_save_dc", Amount: 5},
				{Target: "spell_damage", Amount: 6},
				{Target: "weapon_damage", Component: &damage.Component{Type: damage.Fire, Dice: &dice.Pool{Count: 1, Sides: 6}, Flat: 2, Ability: &damage.AbilityTerm{Stat: damage.STR, Coefficient: 1}}},
				{Target: "weapon_damage", Component: &damage.Component{Type: damage.Thunder, Flat: 1}},
				{Target: "spell_damage", Component: &damage.Component{Type: damage.Cold, Dice: &dice.Pool{Count: 2, Sides: 4}}},
			}}
			apply(StarterInventoryChange{Custom: &c}, id)
			if _, err := ApplyStarterInventory(d, StarterInventoryChange{ActivateMagic: &id}, ""); err == nil {
				t.Fatal("activated without required attunement")
			}
			apply(StarterInventoryChange{Attune: &id}, "")
			if s, _ := project(); s.Abilities != base.Abilities || s.ArmorClass != base.ArmorClass {
				t.Fatal("attuning alone applied a modifier")
			}
			apply(StarterInventoryChange{ActivateMagic: &id}, "")
			got, gotWeapon := project()
			if !reflect.DeepEqual(got.CustomItemModifiers[id], c.Modifiers) {
				t.Fatal("independent modifier rows were not preserved")
			}
			if got.Abilities.STR != base.Abilities.STR+4 || got.ArmorClass != base.ArmorClass+2 ||
				gotWeapon.AttackBonus != baseWeapon.AttackBonus+4 || gotWeapon.Damage[0].Flat != baseWeapon.Damage[0].Flat+5 {
				t.Fatal("unexpected strength, AC or weapon effect", got.Abilities, got.ArmorClass, gotWeapon)
			}
			if _, err := ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SavingThrow, ID: "str", Faces: &roll.Faces{D20: []int{10}}}, nil); err != nil {
				t.Fatal("same-source contributions broke actual saving throw", err)
			}
			fire, oldFire := spell(got, "fire-bolt"), spell(base, "fire-bolt")
			hands, oldHands := spell(got, "burning-hands"), spell(base, "burning-hands")
			if *fire.AttackBonus != *oldFire.AttackBonus+4 || *hands.SaveDC != *oldHands.SaveDC+5 || fire.Options[0].Effects[0].Flat != oldFire.Options[0].Effects[0].Flat+6 {
				t.Fatal("unexpected spell effect", fire, hands)
			}
			if added := fire.Options[0].Effects[1]; added.Type != "cold" || added.Count != 2 || added.Sides != 4 {
				t.Fatal("typed spell property missing", added)
			}
			plan, err := NewWeaponDamagePlan(gotWeapon, true, false)
			if err != nil {
				t.Fatal(err)
			}
			input := WeaponDamageFaces{Initial: []int{2, 2}, Extra: []int{2, 2}}
			damageRoll, err := plan.Manual(input)
			if err != nil || damageRoll.ByType[damage.Fire] != int64(6+got.Modifiers.STR) || damageRoll.ByType[damage.Thunder] != 1 {
				t.Fatal("critical supplemental damage differs", damageRoll, err)
			}
			digital, err := plan.Digital(func(int) (int, error) { return 2, nil })
			if err != nil || !reflect.DeepEqual(digital, damageRoll) {
				t.Fatal("manual and digital damage differ", digital, err)
			}
			weaponID := fmt.Sprintf("acquired:%064x", 2)
			apply(StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "quarterstaff", Quantity: 1}}, weaponID)
			d, err = ApplyStarterTracking(d, action.Tracked)
			if err != nil {
				t.Fatal(err)
			}
			d, err = StartStarterTurn(d, 1, d.ID, 30)
			if err != nil {
				t.Fatal(err)
			}
			d, err = ApplyStarterDigitalWeaponAttack(d, StarterWeaponChange{ItemID: weaponID, Mode: weapon.Melee, Hands: 1, Distance: 5, Eligible: true}, func(sides int) (int, error) {
				if sides == 20 {
					return 20, nil
				}
				return 2, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			s, _ := project()
			if s.RollHistory[0].Damage.ByType[damage.Fire] != wireDecimal(6+got.Modifiers.STR) {
				t.Fatal("persisted damage history lost type")
			}
			d, err = ApplyStarterTracking(d, action.Untracked)
			if err != nil {
				t.Fatal(err)
			}
			c.InstanceID = id
			c.Modifiers = []StarterItemModifier{{Target: "str", Amount: 3}}
			apply(StarterInventoryChange{Custom: &c}, "")
			if s, _ := project(); s.Abilities.STR != base.Abilities.STR+3 || s.ArmorClass != base.ArmorClass || !reflect.DeepEqual(s.CustomItemModifiers[id], c.Modifiers) {
				t.Fatal("edit did not update active effects")
			}
			apply(StarterInventoryChange{Remove: &StarterItemRemoval{InstanceID: id, Quantity: 1}}, "")
			if s, w := project(); s.Abilities != base.Abilities || s.ArmorClass != base.ArmorClass || len(s.CustomItemModifiers) != 0 || !reflect.DeepEqual(w, baseWeapon) {
				t.Fatal("removal left modifier effects")
			}
		})
	}
}

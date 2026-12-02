package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterCustomEquipmentConditions(t *testing.T) {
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
			project := func() StarterDocumentView {
				t.Helper()
				v, err := ProjectStarterDocument(d)
				if err != nil {
					t.Fatal(err)
				}
				return v
			}
			ids := make([]string, 7)
			for i := range ids {
				ids[i] = fmt.Sprintf("acquired:%064x", i+1)
			}
			base := project()
			maxHP := base.Build.Preview.Starter.Session.HP.Maximum
			armorBase, shieldBonus := 16, 3
			charm := StarterCustomItemChange{Name: "Unarmored charm", Modifiers: []StarterItemModifier{
				{Target: "maximum_hp", Amount: 4, Condition: "unarmored"},
				{Target: "weapon_damage", Component: &damage.Component{Type: damage.Fire, Dice: &dice.Pool{Count: 1, Sides: 6}}, Condition: "no_shield"},
			}}
			apply(StarterInventoryChange{Custom: &charm}, ids[0])
			apply(StarterInventoryChange{ActivateMagic: &ids[0]}, "")
			apply(StarterInventoryChange{Custom: &StarterCustomItemChange{Name: "Custom plate", Kind: inventory.Armor, ArmorCategory: inventory.HeavyArmor, ArmorBase: &armorBase, RequiresAttunement: true, Modifiers: []StarterItemModifier{
				{Target: "armor_class", Amount: 2, Condition: "no_shield"},
				{Target: "armor_class", Amount: 1, Condition: "shield"},
			}}}, ids[1])
			apply(StarterInventoryChange{Custom: &StarterCustomItemChange{Name: "Custom shield", Kind: inventory.Shield, ShieldAC: &shieldBonus, Modifiers: []StarterItemModifier{{Target: "armor_class", Amount: 1, Condition: "armored"}}}}, ids[2])
			if v := project(); v.AC.AC != base.AC.AC || v.Build.Preview.Starter.Session.HP.Maximum != maxHP+4 || len(v.Build.Preview.Starter.Preview.Snapshot.itemDamage.Weapon) != 1 {
				t.Fatal("unequipped armor or shield applied properties", v.AC)
			}
			apply(StarterInventoryChange{Equip: &StarterEquipmentSelection{ArmorID: ids[1]}}, "")
			if v := project(); v.AC.AC != 17 || v.Build.Preview.Starter.Session.HP.Maximum != maxHP {
				t.Fatal("unattuned armor should supply only base armor and defense style", v.AC)
			}
			apply(StarterInventoryChange{Attune: &ids[1]}, "")
			if v := project(); v.AC.AC != 19 {
				t.Fatal("equipped and attuned armor did not grant conditional bonus", v.AC)
			}
			apply(StarterInventoryChange{Equip: &StarterEquipmentSelection{ArmorID: ids[1], ShieldID: ids[2]}}, "")
			if v := project(); v.AC.AC != 22 || len(v.Build.Preview.Starter.Preview.Snapshot.itemDamage.Weapon) != 0 {
				t.Fatal("shield condition did not update AC and damage together", v.AC)
			}
			apply(StarterInventoryChange{Unattune: &ids[1]}, "")
			if v := project(); v.AC.AC != 21 {
				t.Fatal("armor bonus survived release", v.AC)
			}
			apply(StarterInventoryChange{Equip: &StarterEquipmentSelection{}}, "")
			if v := project(); v.AC.AC != base.AC.AC || v.Build.Preview.Starter.Session.HP.Maximum != maxHP+4 {
				t.Fatal("unequip failed to restore original conditions", v.AC)
			}
			for i, kind := range []inventory.Kind{inventory.Tool, inventory.Consumable, inventory.Container, inventory.Other} {
				apply(StarterInventoryChange{Custom: &StarterCustomItemChange{Name: string(kind), Kind: kind}}, ids[3+i])
			}
			apply(StarterInventoryChange{Move: &StarterContainerMove{InstanceID: ids[3], ContainerID: ids[5]}}, "")
			apply(StarterInventoryChange{Remove: &StarterItemRemoval{InstanceID: ids[5], Quantity: 1}}, "")
			if d.Starter.ItemContainers[ids[3]] != "" {
				t.Fatal("custom container removal lost placement integrity")
			}
			invalid := StarterCustomItemChange{Name: "Invalid condition", Modifiers: []StarterItemModifier{{Target: "str", Amount: 1, Condition: "unknown"}}}
			if _, err := ApplyStarterInventory(d, StarterInventoryChange{Custom: &invalid}, ids[5]); err == nil {
				t.Fatal("unknown condition accepted")
			}
			invalid = StarterCustomItemChange{Name: "Wrong defense", Kind: inventory.Tool, ArmorBase: &armorBase}
			if _, err := ApplyStarterInventory(d, StarterInventoryChange{Custom: &invalid}, ids[5]); err == nil {
				t.Fatal("armor fields on a tool accepted")
			}
		})
	}
}

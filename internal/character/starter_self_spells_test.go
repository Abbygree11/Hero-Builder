package character

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterOwnSpellEffects(t *testing.T) {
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
				got, err := ProjectStarterSheet(d, 1)
				if err != nil {
					t.Fatal(err)
				}
				return got
			}
			baseline := sheet()
			armorScroll := fmt.Sprintf("acquired:%064x", 1)
			must(ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: starterScrollCatalogID, ItemID: "mage-armor", Quantity: 1}}, armorScroll))
			must(ApplyStarterInventory(d, StarterInventoryChange{CastScroll: &StarterScrollUse{InstanceID: armorScroll, ClassID: "wizard", Self: true}}, ""))
			if got := sheet(); got.ArmorClass != baseline.ArmorClass+3 || !starterSelfSpellActive(d.Starter, "mage-armor") {
				t.Fatal("Mage Armor did not set the unarmored base")
			}
			armorID := fmt.Sprintf("acquired:%064x", 2)
			must(ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-starter-gear", ItemID: "plate-armor", Quantity: 1}}, armorID))
			must(ApplyStarterInventory(d, StarterInventoryChange{Equip: &StarterEquipmentSelection{ArmorID: armorID}}, ""))
			must(ApplyStarterInventory(d, StarterInventoryChange{Equip: &StarterEquipmentSelection{}}, ""))
			if got := sheet(); got.ArmorClass != baseline.ArmorClass || starterSelfSpellActive(d.Starter, "mage-armor") {
				t.Fatal("Mage Armor returned after taking off armor")
			}
			gate := action.Gate{Eligible: true}
			if _, err := ApplyStarterSpellCast(d, "wizard:false-life", "magic:slot:1", gate, false, StarterSpellUse{Faces: []int{5}}, nil); err == nil {
				t.Fatal("invalid manual die accepted")
			}
			faces := []int{3}
			want := int64(7)
			if edition == ruleset.DnD2024 {
				faces, want = []int{3, 2}, 9
			}
			must(ApplyStarterSpellCast(d, "wizard:false-life", "magic:slot:1", gate, false, StarterSpellUse{Faces: faces}, nil))
			if d.Starter.TemporaryHP != want || d.Starter.Remaining["magic:slot:1"] != 1 || d.Starter.RollHistory[0].Free.Result.Total != want {
				t.Fatal("False Life did not grant and record the rolled temporary HP")
			}
			must(AdvanceStarterTime(d, d.Starter.Lifecycle.Sequence+1, 3600))
			if edition == ruleset.DnD2014 {
				want = 0
			}
			if d.Starter.TemporaryHP != want {
				t.Fatal("wrong edition-specific temporary HP expiry", d.Starter.TemporaryHP)
			}
			must(ApplyStarterSpellCast(d, "wizard:false-life", "magic:slot:1", gate, false, StarterSpellUse{Faces: faces, TemporaryChoice: "replace"}, nil))
			must(ApplyStarterLife(d, StarterLifeChange{Temporary: &StarterTemporary{Amount: 2, Choice: health.ReplaceTemporary}}))
			must(AdvanceStarterTime(d, d.Starter.Lifecycle.Sequence+1, 3600))
			if d.Starter.TemporaryHP != 2 || starterSelfSpellActive(d.Starter, "false-life") {
				t.Fatal("a replaced effect cleared unrelated temporary HP")
			}
		})
	}
}

func TestStarterAbilityItemChanges(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d := scrollWizard(t, edition)
			if edition == ruleset.DnD2024 {
				d.Draft.Base.INT = 14
			}
			sheet := func() StarterSheet {
				t.Helper()
				got, err := ProjectStarterSheet(d, 1)
				if err != nil {
					t.Fatal(err)
				}
				return got
			}
			apply := func(c StarterInventoryChange, id string) {
				t.Helper()
				next, err := ApplyStarterInventory(d, c, id)
				if err != nil {
					t.Fatal(err)
				}
				d = next
			}
			baseline := sheet()
			itemIDs := []string{fmt.Sprintf("acquired:%064x", 1), fmt.Sprintf("acquired:%064x", 2)}
			for i, name := range []string{"gauntlets-of-ogre-power", "headband-of-intellect"} {
				id := itemIDs[i]
				apply(StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-magic-items", ItemID: name, Quantity: 1}}, id)
				apply(StarterInventoryChange{Attune: &id}, "")
				apply(StarterInventoryChange{ActivateMagic: &id}, "")
			}
			got := sheet()
			if got.Abilities.STR != 19 || got.Abilities.INT != 19 || len(got.AbilityItemChanges) != 2 ||
				d.Draft.Base.STR == 19 || d.Draft.Base.INT == 19 || got.InventoryWeight.CapacityMilliLB <= baseline.InventoryWeight.CapacityMilliLB {
				t.Fatal("ability items did not project sourced runtime changes")
			}
			for _, row := range got.Checks {
				if row.Stat != "str" && row.Stat != "int" {
					continue
				}
				if !slices.ContainsFunc(row.Contributions, func(c SheetContribution) bool {
					return c.ID == "magic-item:"+itemIDs[0] || c.ID == "magic-item:"+itemIDs[1]
				}) {
					t.Fatal("check calculation missing active item", row)
				}
			}
			spellBonus := func(s StarterSheet) wireInt {
				for _, spell := range s.Spells {
					if spell.ID == "fire-bolt" {
						return *spell.Modes[0].AttackBonus
					}
				}
				t.Fatal("missing Fire Bolt")
				return 0
			}
			if spellBonus(got) <= spellBonus(baseline) || len(got.Spells) != len(baseline.Spells) {
				t.Fatal("spell casting calculation or preparation changed incorrectly")
			}
			apply(StarterInventoryChange{Unattune: &itemIDs[1]}, "")
			apply(StarterInventoryChange{DeactivateMagic: &itemIDs[0]}, "")
			restored := sheet()
			if restored.Abilities != baseline.Abilities || len(restored.AbilityItemChanges) != 0 || spellBonus(restored) != spellBonus(baseline) {
				t.Fatal("ability items did not restore the normal sheet")
			}
		})
	}
}

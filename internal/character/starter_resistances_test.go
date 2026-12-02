package character

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterResistanceItems(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		apply := func(c StarterInventoryChange, id string) {
			t.Helper()
			next, e := ApplyStarterInventory(d, c, id)
			if e != nil {
				t.Fatal(e)
			}
			d = next
		}
		ids := make([]string, 4)
		for i, name := range []string{"ring-of-resistance-fire", "potion-of-resistance-fire", "brooch-of-shielding", "cloak-of-protection"} {
			ids[i] = fmt.Sprintf("acquired:%064x", i+1)
			apply(StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-magic-items", ItemID: name, Quantity: 1}}, ids[i])
		}
		if edition == ruleset.DnD2014 {
			if _, err := ApplyStarterInventory(d, StarterInventoryChange{ActivateMagic: &ids[0]}, ""); err == nil {
				t.Fatal("2014 ring requires attunement")
			}
			apply(StarterInventoryChange{Attune: &ids[0]}, "")
		}
		apply(StarterInventoryChange{ActivateMagic: &ids[0]}, "")
		for _, id := range ids[2:] {
			apply(StarterInventoryChange{Attune: &id}, "")
			apply(StarterInventoryChange{ActivateMagic: &id}, "")
		}
		d, err = ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 25)
		if err != nil {
			t.Fatal(err)
		}
		apply(StarterInventoryChange{DrinkPotion: &StarterPotionUse{InstanceID: ids[1]}}, "")
		if d.Starter.Turn.MainAvailable != (edition == ruleset.DnD2024) || d.Starter.Turn.BonusAvailable != (edition == ruleset.DnD2014) {
			t.Fatal("wrong potion action")
		}
		hp := d.Starter.CurrentHP
		d, err = ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: 5, Type: damage.Fire}})
		if err != nil || d.Starter.CurrentHP != hp-2 {
			t.Fatal("duplicate resistance must not stack", err)
		}
		d, err = ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: 5, Type: damage.Force, MagicMissile: true}})
		if err != nil || d.Starter.CurrentHP != hp-2 {
			t.Fatal("brooch immunity", err)
		}
		d, err = ApplyStarterTracking(d, action.Untracked)
		if err != nil {
			t.Fatal(err)
		}
		apply(StarterInventoryChange{DeactivateMagic: &ids[0]}, "")
		d, err = AdvanceStarterTime(d, 1, 3599)
		if err != nil {
			t.Fatal(err)
		}
		sheet, err := ProjectStarterSheet(d, 1)
		if err != nil || !slices.Contains(sheet.DamageResistances, damage.Fire) || !sheet.MagicMissileImmune {
			t.Fatal("effect or defense projection", err)
		}
		d, err = AdvanceStarterTime(d, 2, 1)
		if err != nil {
			t.Fatal(err)
		}
		sheet, err = ProjectStarterSheet(d, 1)
		if err != nil || slices.Contains(sheet.DamageResistances, damage.Fire) {
			t.Fatal("expired potion retained", err)
		}
		d, err = ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: d.Starter.CurrentHP}})
		if err != nil || d.Starter.Conditions.Status != health.UnstableLife {
			t.Fatal(err)
		}
		d, err = ApplyStarterLife(d, StarterLifeChange{DeathSave: &StarterDeathSave{Request: roll.Request{D20: true}, Faces: roll.Faces{D20: []int{9}}}})
		if err != nil || d.Starter.Conditions.Successes != 1 || d.Starter.LastDeathSave.Result.Total != 10 {
			t.Fatal("death save protection bonus", err)
		}
	}
}

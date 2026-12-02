package character

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func scrollWizard(t *testing.T, edition ruleset.EditionID) Document {
	t.Helper()
	d := completeStarterDocument(t, edition)
	d.Draft.Progression.Steps[0] = BuilderLevel{ClassID: "wizard", HPMode: health.First}
	d.Draft.Choices.Skills = []check.Skill{check.Arcana, check.History}
	d.Draft.Choices.Wizard = &magic.WizardChoices{CatalogID: "srd-spells", Version: "v4", Cantrips: []string{"fire-bolt", "acid-splash", "ray-of-frost"}}
	for _, id := range []string{"burning-hands", "shield", "thunderwave", "magic-missile", "mage-armor", "detect-magic"} {
		d.Draft.Choices.Wizard.Book = append(d.Draft.Choices.Wizard.Book, magic.LearnedWizardSpell{SpellID: id, ClassLevel: 1})
	}
	if edition == ruleset.DnD2014 {
		d.Draft.Choices.Equipment = &StarterEquipmentChoices{ClassPackage: "gold", GoldRolls: []int{4, 4, 4, 4}}
	} else {
		d.Draft.Choices.Equipment = &StarterEquipmentChoices{ClassPackage: "b"}
	}
	p, err := PreviewBuilderDraft(*d.Draft)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range d.Draft.Choices.Wizard.Book[:p.Wizard.PreparedLimit] {
		d.Draft.Choices.Wizard.Prepared = append(d.Draft.Choices.Wizard.Prepared, entry.SpellID)
	}
	next, err := InitializeStarterDocument(d)
	if err != nil {
		t.Fatal(err)
	}
	return next
}

func TestStarterScrollUse(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := scrollWizard(t, edition)
		ids := []string{fmt.Sprintf("acquired:%064x", 1), fmt.Sprintf("acquired:%064x", 2)}
		for i, spell := range []string{"magic-missile", "fireball"} {
			next, err := ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: starterScrollCatalogID, ItemID: spell, Quantity: 2}}, ids[i])
			if err != nil {
				t.Fatal(err)
			}
			d = next
		}
		sheet, err := ProjectStarterSheet(d, 1)
		if err != nil || len(sheet.Scrolls) != 2 || sheet.Scrolls[0].Modes[0].CheckDC != 0 || sheet.Scrolls[1].Modes[0].CheckDC != 13 || sheet.Scrolls[1].SaveDC != 15 || sheet.Scrolls[1].AttackBonus != 7 {
			t.Fatal("scroll projection", err)
		}
		d, err = ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 25)
		if err != nil {
			t.Fatal(err)
		}
		before := d.Starter.Remaining
		use := StarterInventoryChange{CastScroll: &StarterScrollUse{InstanceID: ids[0], ClassID: "wizard"}}
		next, err := ApplyStarterInventory(d, use, "")
		if err != nil || next.Starter.Turn.MainAvailable || len(next.Starter.Turn.Casts) != 1 || next.Starter.Turn.Casts[0].UsesSlot || !reflect.DeepEqual(before, next.Starter.Remaining) || next.Starter.Items[len(next.Starter.Items)-2].Quantity != 1 {
			t.Fatal("normal scroll", err)
		}
		if _, err := ApplyStarterInventory(next, use, ""); err == nil {
			t.Fatal("double action")
		}
		d, err = StartStarterTurn(next, 2, next.ID, 25)
		if err != nil {
			t.Fatal(err)
		}
		use.CastScroll.InstanceID = ids[1]
		use.CastScroll.Faces = []int{1}
		next, err = ApplyStarterInventory(d, use, "")
		if err != nil || next.Starter.Turn.MainAvailable || len(next.Starter.Turn.Casts) != 0 || next.Starter.LastScroll.Check.Result.Total >= 13 || next.Starter.Items[len(next.Starter.Items)-1].Quantity != 1 {
			t.Fatal("failed scroll check", err)
		}
		d, err = StartStarterTurn(next, 3, next.ID, 25)
		if err != nil {
			t.Fatal(err)
		}
		use.CastScroll.Faces = nil
		next, err = ApplyStarterInventoryWithRNG(d, use, "", func(int) (int, error) { return 20, nil })
		if err != nil || len(next.Starter.Turn.Casts) != 1 || len(next.Starter.RollHistory) != 2 || next.Starter.LastScroll.Check.Result.Source != roll.DigitalSource || !reflect.DeepEqual(before, next.Starter.Remaining) {
			t.Fatal("digital high-level scroll", err)
		}
		b, err := EncodeDocument(next)
		if err != nil {
			t.Fatal(err)
		}
		reloaded, err := DecodeDocument(b)
		if err != nil {
			t.Fatal(err)
		}
		sheet, err = ProjectStarterSheet(reloaded, 4)
		if err != nil || !sheet.LastScroll.Success || len(sheet.Scrolls) != 1 {
			t.Fatal("persisted scroll outcome", err)
		}
		fighter, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		fighter, err = ApplyStarterInventory(fighter, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: starterScrollCatalogID, ItemID: "fireball", Quantity: 1}}, ids[1])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ApplyStarterInventory(fighter, use, ""); err == nil {
			t.Fatal("noncaster accepted")
		}
	}
}

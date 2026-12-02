package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterArmorConsequences(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		const id = "acquired:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		d, err = ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-starter-gear", ItemID: "plate-armor", Quantity: 1}}, id)
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterInventory(d, StarterInventoryChange{Equip: &StarterEquipmentSelection{ArmorID: id}}, "")
		if err != nil {
			t.Fatal(err)
		}
		sheet, err := ProjectStarterSheet(d, 1)
		if err != nil || !sheet.ArmorConsequences.StealthDisadvantage || sheet.ArmorConsequences.Untrained {
			t.Fatal(sheet.ArmorConsequences, err)
		}
		for _, row := range sheet.Checks {
			if row.Kind == check.SkillCheck && row.ID == "stealth" && !row.Disadvantage {
				t.Fatal("stealth penalty missing")
			}
		}
		rolled, err := ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SkillCheck, ID: "stealth", Faces: &roll.Faces{D20: []int{17, 3}}}, nil)
		if err != nil || !rolled.Starter.RollHistory[0].Free.Result.Disadvantage {
			t.Fatal("roll did not use armor penalty", err)
		}
		cancelled, err := ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SkillCheck, ID: "stealth", Advantage: true, Faces: &roll.Faces{D20: []int{12}}}, nil)
		if err != nil || cancelled.Starter.RollHistory[0].Free.Result.Disadvantage || cancelled.Starter.RollHistory[0].Free.Result.Advantage {
			t.Fatal("advantage cancellation", err)
		}
		d, err = ApplyStarterInventory(d, StarterInventoryChange{Equip: &StarterEquipmentSelection{}}, "")
		if err != nil {
			t.Fatal(err)
		}
		sheet, err = ProjectStarterSheet(d, 1)
		if err != nil || sheet.ArmorConsequences.StealthDisadvantage || sheet.ArmorConsequences.SpeedPenalty != 0 {
			t.Fatal("armor penalty survived removal", err)
		}
	}
}

func TestStarterShieldACByEdition(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		template, err := starterAcquisitionTemplate(d.Profile, "srd-starter-gear", "shield")
		if err != nil {
			t.Fatal(err)
		}
		item, err := inventory.FromTemplate("test-shield", template, 1)
		if err != nil {
			t.Fatal(err)
		}
		scores := ability.Scores{STR: 10, DEX: 10, CON: 10, INT: 10, WIS: 10, CHA: 10}
		for _, trained := range []bool{false, true} {
			e := inventory.Equipment{ShieldID: item.ID, ShieldTrained: trained}
			got, err := starterACEquipment(d.Profile, e).CalculateAC([]inventory.Instance{item}, scores, ability.Standard, nil, "equipment:unarmored", nil)
			want := int64(10)
			if trained || edition == ruleset.DnD2014 {
				want = 12
			}
			if err != nil || got.AC != want {
				t.Fatalf("%s trained=%t: AC=%d, want %d, err=%v", edition, trained, got.AC, want, err)
			}
		}
		d.Starter.ShieldID = item.ID
		d.Starter.Items = []inventory.Instance{item}
		penalty := starterArmorConsequences(d, ProgressionPreview{})
		wantPenalty := edition == ruleset.DnD2014
		if penalty.Untrained != wantPenalty || penalty.SpellcastingBlocked != wantPenalty {
			t.Fatalf("%s: wrong untrained shield consequences: %+v", edition, penalty)
		}
	}
}

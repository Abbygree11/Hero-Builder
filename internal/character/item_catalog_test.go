package character

import (
	"regexp"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestExpandedEquipmentCatalog(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
		rows, err := starterAcquisitionRows(p)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != map[ruleset.EditionID]int{ruleset.DnD2014: 578, ruleset.DnD2024: 438}[edition] {
			t.Fatal("incomplete acquisition view", len(rows))
		}
		validID := regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*package character

import (
	"regexp"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestExpandedEquipmentCatalog(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
		rows, err := starterAcquisitionRows(p)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != map[ruleset.EditionID]int{ruleset.DnD2014: 578, ruleset.DnD2024: 438}[edition] {
			t.Fatal("incomplete acquisition view", len(rows))
		}
)
		seen := map[string]bool{}
		for _, row := range rows {
			k := row.CatalogID + "/" + row.ID
			if !validID.MatchString(row.ID) || !validID.MatchString(row.CatalogID) {
				t.Fatal("invalid localization key", k)
			}
			if seen[k] {
				t.Fatal("duplicate", k)
			}
			seen[k] = true
			tpl, err := starterAcquisitionTemplate(p, row.CatalogID, row.ID)
			if err != nil {
				t.Fatal(k, err)
			}
			item, err := inventory.FromTemplate("acquired:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", tpl, 1)
			if err != nil {
				t.Fatal(k, err)
			}
			if err := validateAcquiredStarterItem(p, item); err != nil {
				t.Fatal(k, err)
			}
		}
		hide, err := starterAcquisitionTemplate(p, "srd-starter-gear", "hide-armor")
		if err != nil || hide.Details.Armor.Category != inventory.MediumArmor || hide.Details.Armor.Formula.Base != 12 || *hide.Details.Armor.Formula.Terms[0].Cap != 2 {
			t.Fatal(hide, err)
		}
		plate, err := starterAcquisitionTemplate(p, "srd-starter-gear", "plate-armor")
		if err != nil || *plate.Details.ValueCP != 150000 || plate.Details.Armor.Formula.Base != 18 {
			t.Fatal(plate, err)
		}
		cloak, err := starterAcquisitionTemplate(p, "srd-magic-items", "cloak-of-protection")
		if err != nil || !cloak.Details.RequiresAttunement || !slices.Contains(cloak.Details.Tags, "manual-effect") || cloak.Details.Armor != nil {
			t.Fatal(cloak, err)
		}
		if _, err := starterAcquisitionTemplate(p, "srd-magic-items", "ammunition"); err == nil {
			t.Fatal("variant family accepted")
		}
	}
	a := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2014, Version: ruleset.InitialVersion}
	item, err := starterAcquisitionTemplate(a, "srd-gear", "component-pouch")
	if err != nil {
		t.Fatal(err)
	}
	*item.Details.ValueCP = 1
	fresh, err := starterAcquisitionTemplate(a, "srd-gear", "component-pouch")
	if err != nil || *fresh.Details.ValueCP != 2500 {
		t.Fatal("mutable catalog escaped", fresh, err)
	}
}

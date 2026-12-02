package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestModernClassEquipmentPackages(t *testing.T) {
	d := starterDraft(ruleset.DnD2024)
	d.Selection.Choices["acolyte"]["equipment"] = []string{"gold"}
	for _, classID := range []string{"barbarian", "bard", "cleric", "druid", "fighter", "monk", "paladin", "ranger", "rogue", "sorcerer", "warlock", "wizard"} {
		packages, err := modernCreatorPackages(d.Selection.Profile, classID)
		if err != nil || len(packages) == 0 {
			t.Fatal(classID, err)
		}
		for _, pkg := range packages {
			c := StarterEquipmentChoices{ClassPackage: pkg.ID}
			if len(pkg.Options) > 0 {
				missing, err := PreviewStarterEquipment(d, classID, &c)
				if err != nil || len(missing.Missing) != 1 {
					t.Fatal("missing choice", classID, err)
				}
				c.GearChoice = "not-a-tool"
				if _, err := PreviewStarterEquipment(d, classID, &c); err == nil {
					t.Fatal("invalid choice accepted", classID)
				}
				c.GearChoice = pkg.Options[0].ID
			}
			result, err := PreviewStarterEquipment(d, classID, &c)
			if err != nil || len(result.Items) == 0 || len(result.Missing) != 0 || len(result.Pending) != 0 || result.GoldGP != 50+pkg.GoldGP {
				t.Fatal(classID, pkg.ID, err, result.Missing, result.Pending)
			}
			seen := map[string]bool{}
			for _, item := range result.Items {
				if seen[item.ID] {
					t.Fatal("duplicate", classID, item.ID)
				}
				seen[item.ID] = true
			}
			if result.FocusItemID != "" && !seen[result.FocusItemID] {
				t.Fatal("missing focus", classID)
			}
		}
	}
}

package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestLegacyGroupedEquipment(t *testing.T) {
	d := starterDraft(ruleset.DnD2014)
	for _, id := range []string{"barbarian", "bard", "cleric", "druid", "fighter", "monk", "paladin", "ranger", "rogue", "sorcerer", "warlock", "wizard"} {
		plan, err := legacyCreatorPackage(d.Selection.Profile, id)
		if err != nil || len(plan.Groups) == 0 {
			t.Fatal(id, err)
		}
		picks := map[string]string{}
		for _, group := range plan.Groups {
			if len(group.Options) == 0 {
				t.Fatal(id, group.ID)
			}
			picks[group.ID] = group.Options[0].ID
		}
		c := StarterEquipmentChoices{ClassPackage: "standard", AcolytePrayer: "book", LegacyPicks: picks}
		result, err := PreviewStarterEquipment(d, id, &c)
		if err != nil || len(result.Items) == 0 || len(result.Missing) != 0 || len(result.Pending) != 0 || result.GoldGP != 15 {
			t.Fatal(id, err, result.Missing, result.Pending)
		}
		seen := map[string]bool{}
		for _, item := range result.Items {
			if seen[item.ID] {
				t.Fatal(id, "duplicate item", item.ID)
			}
			seen[item.ID] = true
		}
		if result.FocusItemID != "" && !seen[result.FocusItemID] {
			t.Fatal(id, "focus not owned")
		}
		picks["foreign"] = "x"
		if _, err := PreviewStarterEquipment(d, id, &c); err == nil {
			t.Fatal(id, "unknown group accepted")
		}
	}
}

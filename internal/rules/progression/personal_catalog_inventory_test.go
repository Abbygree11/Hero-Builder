package progression

import (
	"strings"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Run with -v for the inventory of actual definitions, in addition to the
// per-level feature manifest. The test only proves catalog identity here.
func TestProgressionCatalogInventory(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
		classes, err := StarterClasses(p, "srd-progression", "v1")
		if err != nil || len(classes) != 12 {
			t.Fatal("class catalog", edition, err)
		}
		seen := map[string]bool{}
		record := func(kind, id, note, owner, evidence string) {
			key := kind + "/" + id
			if id == "" || seen[key] {
				t.Fatal("duplicate/empty identity", edition, key)
			}
			seen[key] = true
			t.Logf("coverage\t%s\t%s\t%s\t%s\t%s\t%s", edition, kind, id, note, owner, evidence)
		}
		owners := map[string]string{"barbarian": "HB-CLS-01", "fighter": "HB-CLS-02", "monk": "HB-CLS-03", "rogue": "HB-CLS-04", "paladin": "HB-CLS-05", "ranger": "HB-CLS-06", "bard": "HB-CLS-07", "cleric": "HB-CLS-08", "druid": "HB-CLS-09", "sorcerer": "HB-CLS-10", "warlock": "HB-CLS-11", "wizard": "HB-CLS-12"}
		for _, c := range classes {
			owner := owners[c.ID]
			if owner == "" {
				t.Fatal("unassigned class", c.ID)
			}
			record("srd-progression/v1/class", c.ID, "history covered; class effects separate", owner, "expanded_classes_test.go:TestAllCoreClassHistories")
			for _, sub := range c.Subclasses {
				record("srd-progression/v1/subclass", c.ID+"/"+sub, "history covered; subclass effects separate", owner, "expanded_classes_test.go:TestAllCoreClassHistories")
			}
		}
		for _, f := range advancementFeats(p) {
			owner := "HB-FEAT-07"
			evidence := "progression_test.go:TestAdvancementFeatCatalog"
			if strings.HasPrefix(f.ID, "boon-of-") {
				owner = "HB-FEAT-19"
				evidence = "epic_boons_test.go:TestEpicBoonPrerequisitesAndCap"
			}
			record("srd-progression/v1/feat", f.ID, "acquisition evidence; effects review", owner, evidence)
		}
	}
}

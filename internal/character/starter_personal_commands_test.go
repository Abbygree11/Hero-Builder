package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterCheckAndCorrection(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		sheet, err := ProjectStarterSheet(d, 1)
		if err != nil {
			t.Fatal(err)
		}
		var bonus int64
		for _, row := range sheet.Checks {
			if row.Kind == check.SkillCheck && row.ID == "perception" {
				bonus = int64(row.Total)
			}
		}
		c := StarterCheckRoll{Kind: check.SkillCheck, ID: "perception", Flat: 2, Advantage: true, Faces: &roll.Faces{D20: []int{3, 15}}}
		next, err := ApplyStarterCheckRoll(d, c, nil)
		if err != nil {
			t.Fatal(err)
		}
		entry := next.Starter.RollHistory[0].Free
		if entry.Result.Total != 17+bonus || entry.CheckID != c.ID || entry.CheckKind != c.Kind {
			t.Fatal(entry)
		}
		next.Starter.RollHistory = nil
		if !reflect.DeepEqual(d.Starter, next.Starter) {
			t.Fatal("check spent unrelated state")
		}
		initiative := StarterCheckRoll{Kind: starterInitiativeKind, ID: "initiative", Faces: &roll.Faces{D20: []int{12}}}
		rolled, err := ApplyStarterCheckRoll(d, initiative, nil)
		if err != nil {
			t.Fatal(err)
		}
		record := rolled.Starter.RollHistory[0].Free
		if record.CheckKind != starterInitiativeKind || record.CheckID != "initiative" || record.Result.Total != 12+int64(sheet.Initiative.Total) {
			t.Fatal(record)
		}
		rolled.Starter.RollHistory = nil
		if !reflect.DeepEqual(d.Starter, rolled.Starter) {
			t.Fatal("initiative started a turn or spent resources")
		}
		initiative.ID = "dex"
		if _, err := ApplyStarterCheckRoll(d, initiative, nil); err == nil {
			t.Fatal("invalid initiative identity accepted")
		}
		if _, err := ApplyStarterResourceCorrection(d, "hit-dice:fighter", 999); err == nil {
			t.Fatal("over-capacity correction accepted")
		}
		corrected, err := ApplyStarterResourceCorrection(d, "hit-dice:fighter", 0)
		if err != nil || corrected.Starter.Remaining["hit-dice:fighter"] != 0 || d.Starter.Remaining["hit-dice:fighter"] == 0 {
			t.Fatal(corrected, err)
		}
	}
}

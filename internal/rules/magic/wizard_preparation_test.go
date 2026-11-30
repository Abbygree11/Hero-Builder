package magic

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestWizardPreparationQuotaAndUnchangedSet(t *testing.T) {
	w := wizardChoices()
	w.Prepared = []string{"shield", "burning-hands"}
	classes := []ClassLevel{{ClassID: "wizard", Level: 1}}
	p := profile(ruleset.DnD2014)
	r, err := PrepareWizardAfterLongRest(p, classes, 12, w, WizardPreparation{Prepared: []string{"burning-hands", "shield"}})
	if err != nil || !reflect.DeepEqual(r, w) {
		t.Fatal(r, err)
	}
	r.Book[0].SpellID = "unknown"
	if w.Book[0].SpellID != "shield" {
		t.Fatal("book aliased")
	}
	if _, err := PrepareWizardAfterLongRest(p, classes, 16, w, WizardPreparation{Prepared: w.Prepared, StudyMinutes: 2}); err == nil {
		t.Fatal("2014 INT-based quota not enforced")
	}
	if _, err := PrepareWizardAfterLongRest(profile(ruleset.DnD2024), classes, 12, w, WizardPreparation{Prepared: w.Prepared}); err == nil {
		t.Fatal("2024 table quota not enforced")
	}
}

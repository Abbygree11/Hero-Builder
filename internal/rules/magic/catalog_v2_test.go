package magic

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterCatalogV2KeepsV1AndFillsWizardBook(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := profile(edition)
		v1, err := StarterSpellCatalog(p, "srd-spells", "v1")
		if err != nil {
			t.Fatal(err)
		}
		v2, err := StarterSpellCatalog(p, "srd-spells", "v2")
		if err != nil || len(v1.Spells) != 4 || len(v2.Spells) != 14 || !reflect.DeepEqual(v1.Spells, v2.Spells[:4]) {
			t.Fatal(v2, err)
		}
		w := WizardChoices{
			CatalogID: "srd-spells", Version: "v2",
			Cantrips: []string{"fire-bolt", "acid-splash", "mage-hand"},
			Book: []LearnedWizardSpell{
				{SpellID: "burning-hands", ClassLevel: 1}, {SpellID: "shield", ClassLevel: 1},
				{SpellID: "thunderwave", ClassLevel: 1}, {SpellID: "magic-missile", ClassLevel: 1},
				{SpellID: "mage-armor", ClassLevel: 1}, {SpellID: "detect-magic", ClassLevel: 1},
			},
			Prepared: []string{"shield", "thunderwave", "mage-armor", "detect-magic"},
		}
		classes := []ClassLevel{{ClassID: "wizard", Level: 1}}
		r, err := ResolveWizardChoices(p, classes, 16, w)
		if err != nil || len(r.Missing) != 0 || len(r.Selection.Access) != 7 {
			t.Fatal(r, err)
		}
		classes[0].Level = 2
		w.Book = append(w.Book, LearnedWizardSpell{SpellID: "charm-person", ClassLevel: 2}, LearnedWizardSpell{SpellID: "feather-fall", ClassLevel: 2})
		w.Prepared = append(w.Prepared, "feather-fall")
		r, err = ResolveWizardChoices(p, classes, 16, w)
		if err != nil || len(r.Missing) != 0 || len(r.Selection.Access) != 8 {
			t.Fatal(r, err)
		}
		l, err := ResolveSlots(p, classes, "")
		if err != nil {
			t.Fatal(err)
		}
		views, err := PreviewSpellList(r.Selection, classes, "", InitialPools(l), map[check.Stat]int{check.INT: 3})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, v := range views {
			if v.Definition.ID == "mage-armor" {
				e := v.Modes[0].Options[0].Effects[0]
				found = e.Kind == ManualEffect && e.Count == 0 && e.Flat == 0 && e.RuleRef != ""
			}
		}
		if !found {
			t.Fatal("manual effect lost")
		}
		w.Version = "v1"
		if _, err := ResolveWizardChoices(p, classes, 16, w); err == nil {
			t.Fatal("v1 accepted new spell")
		}
		acid, err := v2.lookup("acid-splash")
		if err != nil {
			t.Fatal(err)
		}
		want := "conjuration"
		if edition == ruleset.DnD2024 {
			want = "evocation"
		}
		if acid.School != want || acid.Save != check.DEX {
			t.Fatal(acid)
		}
	}
}

package magic

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func wizardChoices() WizardChoices {
	return WizardChoices{CatalogID: "srd-spells", Version: "v1", Cantrips: []string{"fire-bolt"}, Book: []LearnedWizardSpell{{SpellID: "shield", ClassLevel: 1}, {SpellID: "burning-hands", ClassLevel: 1}}, Prepared: []string{"shield"}}
}

func TestWizardChoicesDeriveAccessAndGaps(t *testing.T) {
	for _, ed := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		w := wizardChoices()
		r, err := ResolveWizardChoices(profile(ed), []ClassLevel{{ClassID: "fighter", Level: 4}, {ClassID: "wizard", Level: 1}}, 16, w)
		if err != nil {
			t.Fatal(err)
		}
		if r.CantripLimit != 3 || r.PreparedLimit != 4 || len(r.Selection.Access) != 2 || r.Selection.Access[0].SpellID != "fire-bolt" || r.Selection.Access[1].SpellID != "shield" {
			t.Fatal(r)
		}
		for _, a := range r.Selection.Access {
			if a.Source != ClassSource || a.SourceID != "wizard" || a.Ability != "" || a.AllowSlots {
				t.Fatal(a)
			}
		}
		want := []WizardChoiceGap{{Kind: "cantrips", Count: 2}, {Kind: "spellbook", ClassLevel: 1, Count: 4}}
		want = append(want, WizardChoiceGap{Kind: "prepared", Count: 3})
		if !reflect.DeepEqual(r.Missing, want) {
			t.Fatal(r.Missing, want)
		}
		w.Prepared = []string{"burning-hands"}
		next, err := ResolveWizardChoices(profile(ed), []ClassLevel{{ClassID: "wizard", Level: 1}}, 16, w)
		if err != nil || next.Selection.Access[0].SpellID != "burning-hands" || r.Selection.Access[1].SpellID != "shield" {
			t.Fatal(next, err)
		}
	}
}

func TestWizardChoiceTablesAndClassLevel(t *testing.T) {
	prepared := [20]int{4, 5, 6, 7, 9, 10, 11, 12, 14, 15, 16, 16, 17, 18, 19, 21, 22, 23, 24, 25}
	for l := 1; l <= 20; l++ {
		for _, ed := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
			r, err := ResolveWizardChoices(profile(ed), []ClassLevel{{ClassID: "wizard", Level: l}}, 8, WizardChoices{CatalogID: "srd-spells", Version: "v1"})
			if err != nil {
				t.Fatal(err)
			}
			want := max(1, l-1)
			if ed == ruleset.DnD2024 {
				want = prepared[l-1]
			}
			cantrips := 3
			if l >= 4 {
				cantrips = 4
			}
			if l >= 10 {
				cantrips = 5
			}
			if r.PreparedLimit != want || r.CantripLimit != cantrips || r.Missing[l].ClassLevel != l {
				t.Fatal(l, r)
			}
		}
	}
}

func TestWizardChoiceInvalid(t *testing.T) {
	for _, name := range []string{"version", "unknown", "wrong class", "cantrip book", "levelled cantrip", "duplicate book", "future", "zero", "duplicate prepared", "unlearned prepared", "duplicate cantrip", "too many prepared"} {
		t.Run(name, func(t *testing.T) {
			w := wizardChoices()
			intelligence := 16
			switch name {
			case "version":
				w.Version = "latest"
			case "unknown":
				w.Cantrips[0] = "invented"
			case "wrong class":
				w.Book[0].SpellID = "cure-wounds"
			case "cantrip book":
				w.Cantrips = nil
				w.Book[0].SpellID = "fire-bolt"
			case "levelled cantrip":
				w.Cantrips[0] = "shield"
			case "duplicate book":
				w.Book[1] = w.Book[0]
			case "future":
				w.Book[0].ClassLevel = 2
			case "zero":
				w.Book[0].ClassLevel = 0
			case "duplicate prepared":
				w.Prepared = []string{"shield", "shield"}
			case "unlearned prepared":
				w.Book = w.Book[:1]
				w.Prepared = []string{"burning-hands"}
			case "duplicate cantrip":
				w.Cantrips = []string{"fire-bolt", "fire-bolt"}
			case "too many prepared":
				intelligence = 1
				w.Prepared = []string{"shield", "burning-hands"}
			}
			r, err := ResolveWizardChoices(profile(ruleset.DnD2014), []ClassLevel{{ClassID: "wizard", Level: 1}}, intelligence, w)
			if err == nil || !reflect.DeepEqual(r, WizardAcquisition{}) {
				t.Fatal(r, err)
			}
		})
	}
	for _, classes := range [][]ClassLevel{nil, {{ClassID: "fighter", Level: 1}}, {{ClassID: "wizard", Level: 21}}, {{ClassID: "wizard", Level: 1}, {ClassID: "wizard", Level: 1}}} {
		if _, err := ResolveWizardChoices(profile(ruleset.DnD2024), classes, 16, wizardChoices()); err == nil {
			t.Fatal(classes)
		}
	}
}

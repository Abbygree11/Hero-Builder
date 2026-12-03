package magic

import (
	"slices"
	"strings"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestSupplementalSpellCatalogIsolation(t *testing.T) {
	profile := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2014, Version: ruleset.InitialVersion}
	base, err := StarterSpellCatalog(profile, "srd-spells", "v4")
	if err != nil {
		t.Fatal(err)
	}
	supplement, err := StarterSpellCatalog(profile, STDSCatalogID, STDSCatalogVersion)
	if err != nil || len(supplement.Spells) != 180 {
		t.Fatal(len(supplement.Spells), err)
	}
	combined, err := StarterSpellCatalog(profile, STDSCombinedCatalogID, STDSCombinedCatalogVersion)
	if err != nil || len(combined.Spells) != len(base.Spells)+180 {
		t.Fatal(len(combined.Spells), err)
	}
	seen := map[string]bool{}
	for _, spell := range combined.Spells {
		if seen[spell.ID] {
			t.Fatal("duplicate id", spell.ID)
		}
		seen[spell.ID] = true
	}
	for _, spell := range supplement.Spells {
		if !strings.HasPrefix(spell.ID, "stds-") || spell.Attack || spell.Save != "" || len(spell.Effects) != 1 || spell.Effects[0].Kind != ManualEffect {
			t.Fatal("unreviewed effect must stay manual", spell)
		}
		if _, err := base.lookup(spell.ID); err == nil {
			t.Fatal("supplement leaked into SRD")
		}
	}
	a, err := combined.lookup("stds-adaptation")
	if err != nil || a.Level != 2 || !slices.Contains(a.Classes, "wizard") {
		t.Fatal(a, err)
	}
	a.Classes[0] = "invalid"
	b, err := combined.lookup("stds-adaptation")
	if err != nil || slices.Contains(b.Classes, "invalid") {
		t.Fatal("mutable definition leaked")
	}
	profile.Edition = ruleset.DnD2024
	for _, id := range []string{STDSCatalogID, STDSCombinedCatalogID} {
		if _, err := StarterSpellCatalog(profile, id, "v1"); err == nil {
			t.Fatal("2014 package leaked into 2024")
		}
	}
}

func TestSupplementalClassChoicesAndPreparation(t *testing.T) {
	profile := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2014, Version: ruleset.InitialVersion}
	const pkg = STDSCatalogID + "/" + STDSCatalogVersion
	classes := []ClassLevel{{ClassID: "cleric", Level: 1}}
	scores := ability.Scores{STR: 10, DEX: 10, CON: 10, INT: 10, WIS: 12, CHA: 10}
	before := []ClassSpellChoices{{ClassID: "cleric", Cantrips: []string{"guidance", "sacred-flame", "light"}, Spells: []string{"bless", "cure-wounds"}}}
	changes := []ClassPreparation{{ClassID: "cleric", Spells: []string{"stds-detect-otherworldly-influence", "cure-wounds"}, StudyMinutes: 2}}
	if _, err := PrepareClassesAfterLongRest(profile, classes, scores, before, changes); err == nil {
		t.Fatal("disabled supplement accepted")
	}
	next, err := PrepareClassesAfterLongRest(profile, classes, scores, before, changes, pkg)
	if err != nil || len(next) != 1 || !slices.Contains(next[0].Spells, "stds-detect-otherworldly-influence") || before[0].Spells[0] != "bless" {
		t.Fatal(next, err)
	}
	out, err := ResolveClassSpellChoices(profile, classes, scores, next, pkg)
	if err != nil || out.Missing != 0 || out.Selection.CatalogID != STDSCombinedCatalogID {
		t.Fatal(out, err)
	}
	for _, packages := range [][]string{{pkg, pkg}, {"unknown/v1"}, {STDSCatalogID + "/v999"}} {
		if _, err := ResolveClassSpellChoices(profile, classes, scores, before, packages...); err == nil {
			t.Fatal("invalid packages accepted", packages)
		}
	}
}

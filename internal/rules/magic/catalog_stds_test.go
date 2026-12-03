package magic

import (
	"slices"
	"strings"
	"testing"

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

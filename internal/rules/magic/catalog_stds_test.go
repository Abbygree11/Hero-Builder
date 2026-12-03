package magic

import (
	"slices"
	"strings"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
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
		if !strings.HasPrefix(spell.ID, "stds-") || !slices.ContainsFunc(spell.Effects, func(e Effect) bool { return e.Kind == ManualEffect }) {
			t.Fatal("supplement must retain manual target resolution", spell.ID)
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

func TestReviewedSTDSFormulaPreviews(t *testing.T) {
	profile := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2014, Version: ruleset.InitialVersion}
	c, err := StarterSpellCatalog(profile, STDSCatalogID, STDSCatalogVersion)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		id     string
		slot   int
		level  int
		count  int
		sides  int
		flat   int
		save   check.Stat
		attack bool
	}{
		{"black-ice", 0, 17, 4, 6, 0, check.DEX, false},
		{"ghost-touch", 0, 11, 3, 8, 0, "", true},
		{"arctic-breath", 3, 5, 4, 8, 0, check.DEX, false},
		{"eldritch-rift", 4, 7, 9, 4, 0, check.STR, false},
		{"fireblast", 5, 9, 9, 6, 0, check.DEX, false},
		{"death-ray", 9, 17, 12, 10, 30, "", true},
		{"wound", 9, 17, 14, 6, 0, check.CON, false},
		{"caustic-quarrel", 5, 9, 9, 4, 0, "", true},
		{"lunar-beam", 4, 7, 4, 10, 0, check.CON, false},
		{"impaling-spires", 8, 15, 5, 10, 0, check.DEX, false},
		{"phantasmal-nightmares", 9, 17, 6, 10, 0, check.WIS, false},
		{"whirlpool", 7, 13, 7, 8, 0, check.STR, false},
		{"glacial-orbs", 8, 15, 3, 8, 0, check.DEX, false},
		{"form-of-fire", 6, 11, 6, 6, 0, check.DEX, false},
		{"form-of-ice", 6, 11, 4, 8, 0, check.CON, false},
		{"form-of-stone", 6, 11, 4, 8, 0, check.DEX, false},
		{"form-of-water", 6, 11, 5, 6, 0, check.STR, false},
		{"form-of-wind", 6, 11, 4, 8, 0, check.STR, false},
	}
	for _, tc := range tests {
		d, err := c.lookup("stds-" + tc.id)
		if err != nil {
			t.Fatal(err)
		}
		o := spellOption(d, tc.level, PoolSpec{Level: tc.slot}, 1, 4)
		e := o.Effects[0]
		if e.Kind != Damage || e.Count != tc.count || e.Sides != tc.sides || e.Flat != tc.flat || d.Save != tc.save || d.Attack != tc.attack {
			t.Fatal(tc.id, e, d.Save, d.Attack)
		}
	}
	d, err := c.lookup("stds-stinging-insects")
	if err != nil {
		t.Fatal(err)
	}
	o := spellOption(d, 11, PoolSpec{}, 0, 3)
	if len(o.Effects) != 3 || o.Effects[0].Count != 3 || o.Effects[1].Count != 3 || o.Effects[0].Type != "piercing" || o.Effects[1].Type != "poison" {
		t.Fatal(o)
	}
	d, err = c.lookup("stds-wellspring")
	if err != nil {
		t.Fatal(err)
	}
	o = spellOption(d, 9, PoolSpec{Level: 5}, 1, 4)
	if o.Effects[0].Kind != Healing || o.Effects[0].Count != 5 || o.Effects[0].Sides != 4 || o.Effects[0].RuleRef != "stds-pool-healing" {
		t.Fatal(o)
	}
	d, err = c.lookup("stds-hailstorm")
	if err != nil {
		t.Fatal(err)
	}
	o = spellOption(d, 11, PoolSpec{Level: 6}, 1, 4)
	if len(o.Effects) != 3 || o.Effects[0].Count != 7 || o.Effects[1].Count != 7 || o.Effects[0].RuleRef != "stds-periodic-half" || o.Effects[1].Type != "cold" {
		t.Fatal(o)
	}
	for _, tc := range []struct {
		id    string
		count int
	}{
		{"corrosive-burst", 4},
		{"mass-freeze", 1},
	} {
		d, err := c.lookup("stds-" + tc.id)
		if err != nil {
			t.Fatal(err)
		}
		o := spellOption(d, 17, PoolSpec{Level: 9}, 1, 4)
		if len(o.Effects) != 3 || o.Effects[0].RuleRef != "stds-initial-half" || o.Effects[1].Count != tc.count || o.Effects[1].RuleRef != "stds-periodic" {
			t.Fatal(tc.id, o)
		}
	}
	for _, tc := range []struct {
		id   string
		save check.Stat
	}{
		{"animal-transformation", check.CHA},
		{"command-beast", check.WIS},
		{"false-foes", check.INT},
		{"wall-of-dust", check.STR},
		{"expose-weakness", check.CHA},
		{"expulsion", check.CHA},
		{"injunction", check.WIS},
		{"psychokinesis", check.STR},
		{"seal-away", check.WIS},
		{"mind-link", check.WIS},
		{"soul-transfer", check.CHA},
		{"scintillant-blast", check.DEX},
		{"divine-temple", check.CHA},
		{"sky-omen", check.WIS},
	} {
		d, err := c.lookup("stds-" + tc.id)
		if err != nil || d.Save != tc.save || len(d.Effects) != 1 || d.Effects[0].Kind != ManualEffect {
			t.Fatal(tc.id, d, err)
		}
	}
	for _, id := range []string{"adaptation", "draining-bolt", "prismatic-bolt", "grave-call", "deflect"} {
		d, err := c.lookup("stds-" + id)
		if err != nil || len(d.Effects) != 1 || d.Effects[0].Kind != ManualEffect || d.Attack || d.Save != "" {
			t.Fatal("unreviewed or conditional formula not guessed", id, err)
		}
	}
}

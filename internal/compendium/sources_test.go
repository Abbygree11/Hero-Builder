package compendium

import "testing"

func TestSourceRegistryEditionIsolation(t *testing.T) {
	c := &Catalog{records: map[string]map[string][]Entry{
		"2014":                 {"Spell": {{ID: "original"}}},
		"2024":                 {"Spell": {{ID: "revised"}}},
		"shared":               {"Skill": {{ID: "acrobatics"}}},
		"supplement-2014-stds": {"Spell": {{ID: "replacement"}}},
	}}
	for _, edition := range []string{"2014", "2024"} {
		r, ok := c.Sources(edition)
		if !ok || len(r.Sources) == 0 {
			t.Fatal("source registry unavailable", edition)
		}
		seen := map[string]bool{}
		for _, d := range r.Sources {
			if seen[d.ID] || d.ID == "bfrd" || d.GameSystem == "a5e" || len(d.Files) == 0 {
				t.Fatal("wrong registry entry", d.ID)
			}
			seen[d.ID] = true
			if d.ID == "toh" && d.Status != "candidate_license_and_rules_review" {
				t.Fatal("candidate advertised as installed")
			}
		}
		if !seen["srd-"+edition] || seen["spells-that-dont-suck"] != (edition == "2014") {
			t.Fatal("mixed source editions", edition)
		}
	}
	if _, _, ok := c.Search("2024", "stds-Spell", "", 0, 10); ok {
		t.Fatal("supplement leaked across editions")
	}
	r, n, ok := c.Search("2014", "stds-Spell", "", 0, 10)
	if !ok || n != 1 || r[0].ID != "replacement" {
		t.Fatal("supplement not separate", r, n)
	}
	r, n, ok = c.Search("2014", "Spell", "", 0, 10)
	if !ok || n != 1 || r[0].ID != "original" {
		t.Fatal("base spell was replaced", r, n)
	}
}

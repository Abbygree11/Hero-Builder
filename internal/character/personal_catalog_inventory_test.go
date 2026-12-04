package character

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/shape"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Inventory the actual versioned catalogs, not an independently maintained
// copy of their names. Log each identity and a follow-up owner. Structural
// checks and existing test references do not certify every personal effect.
func TestPersonalCatalogInventory(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			p := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
			seen := map[string]bool{}
			counts := map[string]int{}
			record := func(catalog, id, state, task, evidence string) {
				key := catalog + "/" + id
				if id == "" || seen[key] || task == "" || evidence == "" {
					t.Fatal("duplicate/empty/unassigned identity", key)
				}
				seen[key] = true
				counts[catalog]++
				t.Logf("coverage\t%s\t%s\t%s\t%s\t%s\t%s", edition, catalog, id, state, task, evidence)
			}

			version := "v1"
			if edition == ruleset.DnD2024 {
				version = "v2"
			}
			origins, err := origin.StarterCatalog(p, "srd-origin", version)
			if err != nil || len(origins.Definitions) == 0 {
				t.Fatal("origin catalog", err)
			}
			originCatalog := origins.ID + "/" + origins.Version
			for _, d := range origins.Definitions {
				record(originCatalog, d.ID, string(d.Kind)+": acquisition and grants review", "HB-FEAT-06", "internal/rules/origin/starter_expanded_test.go")
				recordGrant := func(prefix string, g origin.Grant) {
					state := fmt.Sprintf("%s:%s@%d value=%d", g.Kind, g.Target, g.MinLevel, g.Value)
					owner := "HB-FEAT-06"
					switch g.Kind {
					case origin.Spell:
						owner = "HB-FEAT-10"
					case origin.Feat:
						owner = "HB-FEAT-07"
					}
					record(originCatalog+"/grant", prefix+"/"+g.ID, state, owner, "internal/rules/origin/origin.go")
				}
				for _, g := range d.Grants {
					recordGrant(d.ID, g)
				}
				for _, group := range d.Choices {
					record(originCatalog+"/choice", d.ID+"/"+group.ID, fmt.Sprintf("choose=%d", group.Count), "HB-FEAT-06", "internal/rules/origin/origin.go")
					for _, g := range group.Options {
						recordGrant(d.ID+"/"+group.ID, g)
					}
				}
				for _, a := range d.FixedASI {
					record(originCatalog+"/fixed-asi", d.ID+"/"+string(a.Stat), fmt.Sprintf("amount=%d", a.Amount), "HB-FEAT-06", "internal/rules/origin/origin.go")
				}
				for _, stat := range d.AllowedASI {
					record(originCatalog+"/allowed-asi", d.ID+"/"+string(stat), "choice", "HB-FEAT-06", "internal/rules/origin/origin.go")
				}
				for _, bonus := range d.Bonuses {
					record(originCatalog+"/bonus", d.ID+"/"+bonus.ID, "numeric definition; application review", "HB-FEAT-06", "internal/rules/origin/origin.go")
				}
			}

			spellCatalogs := [][2]string{{"srd-spells", "v4"}}
			if edition == ruleset.DnD2014 {
				spellCatalogs = append(spellCatalogs, [2]string{magic.STDSCatalogID, magic.STDSCatalogVersion})
			}
			for _, ref := range spellCatalogs {
				c, err := magic.StarterSpellCatalog(p, ref[0], ref[1])
				if err != nil || len(c.Spells) == 0 {
					t.Fatal("spell catalog", ref, err)
				}
				evidence := "internal/rules/magic/catalog_full_test.go"
				if c.ID == magic.STDSCatalogID {
					evidence = "internal/rules/magic/catalog_stds_test.go"
				}
				for _, s := range c.Spells {
					var effects []string
					for _, e := range s.Effects {
						effects = append(effects, string(e.Kind))
					}
					state := fmt.Sprintf("level=%d timing=%s effects=%s concentration=%t self=%t", s.Level, s.Timing, strings.Join(effects, ","), s.Concentration, supportsStarterSelfSpell(s.ID) || starterRequiredSelfSpell(s.ID))
					record(c.ID+"/"+c.Version, s.ID, state, "HB-FEAT-09", evidence)
				}
			}

			items, err := starterAcquisitionRows(p)
			if err != nil || len(items) == 0 {
				t.Fatal("acquisition catalog", err)
			}
			for _, row := range items {
				tpl, err := starterAcquisitionTemplate(p, row.CatalogID, row.ID)
				if err != nil {
					t.Fatal("invalid acquisition template", row.CatalogID, row.ID, err)
				}
				state := fmt.Sprintf("kind=%s attunement=%t manual-tag=%t", tpl.Details.Kind, tpl.Details.RequiresAttunement, slices.Contains(tpl.Details.Tags, "manual-effect"))
				owner := "HB-FEAT-12"
				if row.CatalogID == starterScrollCatalogID {
					owner = "HB-FEAT-10"
				}
				record(row.CatalogID+"/"+tpl.Ref.Version, row.ID, state, owner, "internal/character/item_catalog_test.go:TestExpandedEquipmentCatalog")
			}

			beasts, err := shape.Catalog(p)
			if err != nil || len(beasts) == 0 {
				t.Fatal("shape catalog", err)
			}
			for _, b := range beasts {
				record("wild-shape", b.ID, "form metadata; personal transformation review", "HB-CLS-09", "internal/rules/shape/catalog_test.go")
				for _, a := range b.Actions {
					record("wild-shape/action", b.ID+"/"+a.ID, "action definition; external outcome manual", "HB-CLS-09", "internal/rules/shape/catalog.go")
				}
			}
			for _, id := range []string{"blinded", "charmed", "deafened", "frightened", "grappled", "invisible", "paralyzed", "petrified", "poisoned", "prone", "restrained", "stunned", "unconscious"} {
				if !validStarterPersonalCondition(id) {
					t.Fatal("condition no longer supported", id)
				}
				record("condition", id, "personal state; interactions review", "HB-FEAT-08", "internal/character/starter_condition_rules_test.go")
			}
			record("condition", "incapacitated", "separate state and derived condition", "HB-FEAT-08", "internal/character/starter_spell_effects_test.go")
			record("condition", "exhaustion", "nonzero integration outstanding", "HB-FEAT-14", "internal/rules/exhaustion/exhaustion_test.go")
			t.Logf("coverage-counts\t%s\t%v", edition, counts)
		})
	}
}

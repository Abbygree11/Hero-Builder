package localization

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func bundles(t *testing.T) (Bundle, Bundle) {
	t.Helper()
	en, err := Load(English)
	if err != nil {
		t.Fatal(err)
	}
	ru, err := Load(Russian)
	if err != nil {
		t.Fatal(err)
	}
	return en, ru
}

func TestResourceParity(t *testing.T) {
	en, ru := bundles(t)
	param := regexp.MustCompile(`\{[a-zA-Z][a-zA-Z0-9_]*\}`)
	for _, pair := range [][2]map[string]string{{en.UI, ru.UI}, {en.Content, ru.Content}} {
		if len(pair[0]) != len(pair[1]) {
			t.Fatal("locale key count differs")
		}
		for key, value := range pair[0] {
			translated, ok := pair[1][key]
			if !ok {
				t.Fatal("missing translation", key)
			}
			a, b := param.FindAllString(value, -1), param.FindAllString(translated, -1)
			slices.Sort(a)
			slices.Sort(b)
			if !slices.Equal(a, b) {
				t.Fatal("parameter mismatch", key)
			}
		}
	}
	for _, key := range []string{"sheet.hit_points", "sheet.start_turn", "error.revision_conflict", "block.ammunition_unavailable"} {
		if en.UI[key] == "" || ru.UI[key] == "" {
			t.Fatal("required UI key missing", key)
		}
	}
	if _, err := Load(Locale("en-US")); err == nil {
		t.Fatal("unsupported locale")
	}
}

func TestPinnedCatalogNameCoverage(t *testing.T) {
	en, ru := bundles(t)
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
		require := func(cat, version, kind, id, name string) {
			t.Helper()
			key, err := ContentKey(p, cat, version, kind, id, "name")
			if err != nil || en.Content[key] == "" || ru.Content[key] == "" || name != "" && en.Content[key] != name {
				t.Fatalf("missing or mismatched catalog translation %s: %v", key, err)
			}
		}
		weapons, err := weapon.StarterCatalog(p, weapon.StarterCatalogID, weapon.StarterVersion)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range weapons.Weapons {
			require(weapons.ID, weapons.Version, "weapon", w.ID, w.Name)
		}
		versions := []string{"v1", "v2"}
		originVersions := []string{"v1"}
		if edition == ruleset.DnD2024 {
			versions = append(versions, "v3")
			originVersions = append(originVersions, "v2")
		}
		for _, version := range versions {
			catalog, err := magic.StarterSpellCatalog(p, "srd-spells", version)
			if err != nil {
				t.Fatal(err)
			}
			for _, spell := range catalog.Spells {
				require(catalog.ID, catalog.Version, "spell", spell.ID, spell.Name)
			}
		}
		if edition == ruleset.DnD2014 {
			catalog, err := magic.StarterSpellCatalog(p, magic.STDSCatalogID, magic.STDSCatalogVersion)
			if err != nil {
				t.Fatal(err)
			}
			for _, spell := range catalog.Spells {
				require(catalog.ID, catalog.Version, "spell", spell.ID, spell.Name)
				if spell.Description == "" {
					t.Fatal("missing licensed source text", spell.ID)
				}
				for field, original := range map[string]string{"description": spell.Description, "higher-level": spell.HigherLevel} {
					if original == "" {
						continue
					}
					key, err := ContentKey(p, catalog.ID, catalog.Version, "spell", spell.ID, field)
					if err != nil || en.Content[key] != original || ru.Content[key] == "" || ru.Content[key] == original {
						t.Fatal("missing or mismatched rules translation", spell.ID, field, err)
					}
				}
			}
		}
		for _, version := range originVersions {
			catalog, err := origin.StarterCatalog(p, "srd-origin", version)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range catalog.Definitions {
				require(catalog.ID, catalog.Version, string(d.Kind), d.ID, d.Name)
			}
		}
		classes, err := progression.StarterClasses(p, "srd-progression", "v1")
		if err != nil {
			t.Fatal(err)
		}
		for _, class := range classes {
			require("srd-progression", "v1", "class", class.ID, "")
			for _, sub := range class.Subclasses {
				require("srd-progression", "v1", "subclass", sub, "")
			}
		}
		styles, err := progression.StarterFightingStyles(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, style := range styles {
			require("srd-progression", "v1", "style", style.ID, "")
		}
	}
}

func TestExactFallbackAndIndependentData(t *testing.T) {
	en, ru := bundles(t)
	p := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2014, Version: ruleset.InitialVersion}
	before, err := weapon.StarterCatalog(p, weapon.StarterCatalogID, weapon.StarterVersion)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ContentKey(p, "srd-weapons", "v1", "weapon", "longsword", "name")
	if err != nil {
		t.Fatal(err)
	}
	if value, locale, ok := Lookup(ru, en, true, key); !ok || locale != Russian || value != "Длинный меч" {
		t.Fatal(value, locale, ok)
	}
	delete(ru.Content, key)
	if value, locale, ok := Lookup(ru, en, true, key); !ok || locale != English || value != "Longsword" {
		t.Fatal(value, locale, ok)
	}
	other := p
	other.Edition = ruleset.DnD2024
	otherKey, err := ContentKey(other, "srd-weapons", "v1", "weapon", "longsword", "name")
	if err != nil || otherKey == key {
		t.Fatal(otherKey, err)
	}
	delete(en.Content, key)
	if _, _, ok := Lookup(ru, en, true, key); ok {
		t.Fatal("cross-edition fallback")
	}
	if _, _, ok := Lookup(ru, en, true, otherKey); !ok {
		t.Fatal("independent edition lost")
	}
	_, fresh := bundles(t)
	if fresh.Content[key] == "" {
		t.Fatal("mutable bundle leaked")
	}
	after, err := weapon.StarterCatalog(p, weapon.StarterCatalogID, weapon.StarterVersion)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("translation changed mechanics")
	}
}

func TestBarbarianFeatureDescriptions(t *testing.T) {
	en, ru := bundles(t)
	count := 0
	for key, name := range en.Content {
		if !strings.HasSuffix(key, "/name") || !strings.Contains(key, "/feature/manual-barbarian-") && !strings.Contains(key, "/feature/manual-path-of-the-berserker-") {
			continue
		}
		desc := strings.TrimSuffix(key, "/name") + "/description"
		if en.Content[desc] == "" || ru.Content[desc] == "" || strings.HasSuffix(name, "(manual)") || strings.HasSuffix(ru.Content[key], "(вручную)") {
			t.Fatal("missing or outdated barbarian feature text", key)
		}
		count++
	}
	if count != 35 {
		t.Fatal("unexpected distinct barbarian feature identities", count)
	}
}

func TestFighterFeatureDescriptions(t *testing.T) {
	en, ru := bundles(t)
	count := 0
	for key, name := range en.Content {
		if !strings.HasSuffix(key, "/name") || !strings.Contains(key, "/feature/manual-fighter-") && !strings.Contains(key, "/feature/manual-champion-") {
			continue
		}
		desc := strings.TrimSuffix(key, "/name") + "/description"
		if en.Content[desc] == "" || ru.Content[desc] == "" || strings.HasSuffix(name, "(manual)") || strings.HasSuffix(ru.Content[key], "(вручную)") {
			t.Fatal("missing or outdated fighter feature text", key)
		}
		count++
	}
	if count != 12 {
		t.Fatal("unexpected distinct fighter feature identities", count)
	}
}

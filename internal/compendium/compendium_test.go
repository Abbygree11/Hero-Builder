package compendium

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"
)

func TestManifestAndIsolation(t *testing.T) {
	m := spec()
	if m.Version != 1 || len(m.Revision) != 40 || len(m.Files) != 84 {
		t.Fatal("unexpected manifest", m.Version, m.Revision, len(m.Files))
	}
	seen := map[string]bool{}
	for _, f := range m.Files {
		key := f.Edition + "/" + f.File
		if seen[key] || f.Size <= 0 || len(f.SHA) != 40 || (f.Edition != "shared" && f.Edition != "supplement-2014-stds" && !validEdition(f.Edition)) {
			t.Fatal("invalid manifest path", key)
		}
		seen[key] = true
	}
	for _, edition := range []string{"2014", "2024"} {
		for _, kind := range []string{"CharacterClass", "Species", "Spell", "Item", "MagicItem", "Weapon", "SkillDescription"} {
			if !seen[edition+"/"+kind+".json"] {
				t.Fatal("missing category", edition, kind)
			}
		}
	}
	c := &Catalog{records: map[string]map[string][]Entry{
		"2014":   {"Species": {{ID: "old-dwarf"}, {ID: "old-elf"}}},
		"2024":   {"Species": {{ID: "new-dwarf"}}},
		"shared": {"Skill": {{ID: "acrobatics"}}},
	}}
	r, n, ok := c.Search("2014", "Species", "dwarf", 0, 10)
	if !ok || n != 1 || len(r) != 1 || r[0].ID != "old-dwarf" {
		t.Fatal("wrong search", r, n, ok)
	}
	r, n, ok = c.Search("2024", "Species", "", 0, 10)
	if !ok || n != 1 || r[0].ID != "new-dwarf" {
		t.Fatal("mixed editions", r, n, ok)
	}
	r, n, ok = c.Search("2014", "Species", "", 1, 1)
	if !ok || n != 2 || len(r) != 1 || r[0].ID != "old-elf" {
		t.Fatal("paging", r, n, ok)
	}
	if _, _, ok := c.Search("2024", "../bad", "", 0, 10); ok {
		t.Fatal("unknown category accepted")
	}
	if s, ok := c.Summary("2024"); !ok || len(s.Categories) != 2 || s.Coverage != "reference_only" {
		t.Fatal("wrong summary", s)
	}
}

func TestFixtureIntegrity(t *testing.T) {
	data := []byte("[{\"pk\":\"a\",\"model\":\"api_v2.species\",\"fields\":{}}]")
	h := sha1.New()
	fmt.Fprintf(h, "blob %d%c", len(data), byte(0))
	_, _ = h.Write(data)
	f := fileSpec{Size: int64(len(data)), SHA: hex.EncodeToString(h.Sum(nil))}
	if r, err := rows(f, data); err != nil || len(r) != 1 {
		t.Fatal("valid fixture rejected", err)
	}
	data[len(data)-2] = ' '
	if _, err := rows(f, data); err == nil {
		t.Fatal("corrupt fixture accepted")
	}
}

func TestReferencePrimaryKeys(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want string
	}{
		{`{"pk":"srd-2024_dwarf","model":"api_v2.species","fields":{}}`, "srd-2024_dwarf"},
		{`{"pk":5005,"model":"api_v2.spellcastingoption","fields":{}}`, "5005"},
		{`{"pk":9007199254740993,"model":"api_v2.spellcastingoption","fields":{}}`, "9007199254740993"},
		{`{"pk":null,"model":"api_v2.species","fields":{}}`, ""},
		{`{"pk":1.5,"model":"api_v2.species","fields":{}}`, ""},
		{`{"pk":-1,"model":"api_v2.species","fields":{}}`, ""},
	} {
		var e Entry
		err := json.Unmarshal([]byte(tc.raw), &e)
		if tc.want == "" {
			if err == nil {
				t.Fatal("invalid identifier accepted", tc.raw)
			}
		} else if err != nil || e.ID != tc.want {
			t.Fatal("wrong identifier", tc.raw, e.ID, err)
		}
	}
}

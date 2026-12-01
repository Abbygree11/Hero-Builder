// Package compendium imports an immutable, licensed reference snapshot.
// Reference records are not executable rules or proof of character readiness.
package compendium

import (
	"context"
	"crypto/sha1"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed manifest.json
var manifestJSON []byte

type fileSpec struct {
	Path    string `json:"path"`
	Edition string `json:"edition"`
	File    string `json:"file"`
	SHA     string `json:"sha"`
	Size    int64  `json:"size"`
}

type manifest struct {
	Version  int        `json:"version"`
	Upstream string     `json:"upstream"`
	Revision string     `json:"revision"`
	Files    []fileSpec `json:"files"`
}

func spec() manifest {
	var m manifest
	if err := json.Unmarshal(manifestJSON, &m); err != nil {
		panic(err)
	}
	return m
}

type Entry struct {
	ID     string                     `json:"pk"`
	Model  string                     `json:"model"`
	Fields map[string]json.RawMessage `json:"fields"`
}

// Open5e Django fixtures use string identifiers for most definitions and
// integer primary keys for some relation records. Preserve both losslessly as
// canonical strings in the reference API; original snapshot bytes stay intact.
func (e *Entry) UnmarshalJSON(b []byte) error {
	var raw struct {
		ID     json.RawMessage            `json:"pk"`
		Model  string                     `json:"model"`
		Fields map[string]json.RawMessage `json:"fields"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	var id string
	if err := json.Unmarshal(raw.ID, &id); err != nil {
		var n json.Number
		if err := json.Unmarshal(raw.ID, &n); err != nil {
			return err
		}
		v, err := n.Int64()
		if err != nil || v < 0 {
			return fmt.Errorf("invalid numeric fixture identifier")
		}
		id = n.String()
	}
	if id == "" {
		return fmt.Errorf("empty fixture identifier")
	}
	*e = Entry{ID: id, Model: raw.Model, Fields: raw.Fields}
	return nil
}

type Category struct {
	ID    string `json:"id"`
	Count int    `json:"count"`
}

type Summary struct {
	Edition     string     `json:"edition"`
	Source      string     `json:"source"`
	Revision    string     `json:"revision"`
	License     string     `json:"license"`
	Attribution string     `json:"attribution"`
	Coverage    string     `json:"coverage"`
	Categories  []Category `json:"categories"`
}

type Catalog struct {
	records map[string]map[string][]Entry
}

func validEdition(edition string) bool { return edition == "2014" || edition == "2024" }

func checkBytes(f fileSpec, b []byte) error {
	if int64(len(b)) != f.Size {
		return fmt.Errorf("wrong size: %s", f.Path)
	}
	h := sha1.New() // Git blob identity, not a password or signature.
	fmt.Fprintf(h, "blob %d%c", len(b), byte(0))
	_, _ = h.Write(b)
	if hex.EncodeToString(h.Sum(nil)) != f.SHA {
		return fmt.Errorf("wrong blob hash: %s", f.Path)
	}
	return nil
}

func rows(f fileSpec, b []byte) ([]Entry, error) {
	if err := checkBytes(f, b); err != nil {
		return nil, err
	}
	var entries []Entry
	if err := json.Unmarshal(b, &entries); err != nil {
		return nil, fmt.Errorf("invalid fixture: %s: %w", f.Path, err)
	}
	if entries == nil {
		return nil, fmt.Errorf("null fixture: %s", f.Path)
	}
	seen := map[string]bool{}
	for _, e := range entries {
		if e.ID == "" || seen[e.ID] || !strings.HasPrefix(e.Model, "api_v2.") || e.Fields == nil {
			return nil, fmt.Errorf("invalid or duplicate entry: %s", f.Path)
		}
		seen[e.ID] = true
	}
	return entries, nil
}

// Load reads only fixed manifest paths and validates all bytes before use.
// Shared concepts remain separate; edition-specific definitions never merge.
func Load(dir string) (*Catalog, error) {
	if dir == "" {
		return nil, fmt.Errorf("compendium directory required")
	}
	c := &Catalog{records: map[string]map[string][]Entry{}}
	for _, f := range spec().Files {
		b, err := os.ReadFile(filepath.Join(dir, f.Edition, f.File))
		if err != nil {
			return nil, fmt.Errorf("missing compendium file: %s/%s", f.Edition, f.File)
		}
		entries, err := rows(f, b)
		if err != nil {
			return nil, err
		}
		if c.records[f.Edition] == nil {
			c.records[f.Edition] = map[string][]Entry{}
		}
		c.records[f.Edition][strings.TrimSuffix(f.File, ".json")] = entries
	}
	return c, nil
}

// Sync downloads only the embedded pinned upstream revision. An existing
// snapshot is verified, not overwritten. New snapshots publish atomically.
func Sync(ctx context.Context, client *http.Client, dir string) error {
	if dir == "" || client == nil {
		return fmt.Errorf("compendium directory and client required")
	}
	if _, err := os.Stat(dir); err == nil {
		_, err = Load(dir)
		return err
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(dir), ".compendium-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	m := spec()
	for _, f := range m.Files {
		url := "https://raw.githubusercontent.com/" + m.Upstream + "/" + m.Revision + "/" + f.Path
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		res, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("download failed: %s: %w", f.Path, err)
		}
		b, readErr := io.ReadAll(io.LimitReader(res.Body, f.Size+1))
		_ = res.Body.Close()
		if readErr != nil || res.StatusCode != http.StatusOK {
			return fmt.Errorf("download failed: %s (HTTP %d)", f.Path, res.StatusCode)
		}
		if _, err := rows(f, b); err != nil {
			return err
		}
		dst := filepath.Join(stage, f.Edition, f.File)
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, b, 0644); err != nil {
			return err
		}
	}
	if err := os.Chmod(stage, 0755); err != nil {
		return err
	}
	if _, err := Load(stage); err != nil {
		return err
	}
	return os.Rename(stage, dir)
}

func (c *Catalog) categories(edition string) map[string][]Entry {
	out := map[string][]Entry{}
	for k, v := range c.records["shared"] {
		out["shared-"+k] = v
	}
	for k, v := range c.records[edition] {
		out[k] = v
	}
	// Replacement spells are a separate optional reference source, not a
	// replacement of SRD spell IDs or a change to the selected ruleset.
	if edition == "2014" {
		for k, v := range c.records["supplement-2014-stds"] {
			out["stds-"+k] = v
		}
	}
	return out
}

func (c *Catalog) Summary(edition string) (Summary, bool) {
	if !validEdition(edition) {
		return Summary{}, false
	}
	source := "System Reference Document 5.1"
	if edition == "2024" {
		source = "System Reference Document 5.2 (Open5e snapshot; not yet audited against 5.2.1)"
	}
	s := Summary{Edition: edition, Source: source, Revision: spec().Revision, License: "CC-BY-4.0", Attribution: "Wizards of the Coast LLC, https://www.dndbeyond.com/srd; structured by Open5e, https://github.com/open5e/open5e-api; https://creativecommons.org/licenses/by/4.0/", Coverage: "reference_only"}
	if edition == "2014" && len(c.records["supplement-2014-stds"]) != 0 {
		s.Attribution += "; Spells That Don't Suck by Ben Somers (somanyrobots) and Omega Ankh, CC BY 4.0, https://www.somanyrobots.com/s/Spells-That-Dont-Suck-compressed.pdf; includes Kibbles' Casting Compendium 2.0 by KibblesTasty Homebrew LLC, CC BY, https://www.kthomebrew.com/krd"
	}
	for k, v := range c.categories(edition) {
		s.Categories = append(s.Categories, Category{ID: k, Count: len(v)})
	}
	sort.Slice(s.Categories, func(i, j int) bool { return s.Categories[i].ID < s.Categories[j].ID })
	return s, true
}

// ValidateBaseline checks the known core entity counts in this exact upstream
// snapshot. It does not certify relationships or playable rules.
func (c *Catalog) ValidateBaseline() error {
	if len(c.records["supplement-2014-stds"]["Spell"]) == 0 || len(c.records["supplement-2014-stds"]["Document"]) != 1 {
		return fmt.Errorf("missing separate supplemental spell reference")
	}
	for _, edition := range []string{"2014", "2024"} {
		kinds := c.records[edition]
		base, subclasses := 0, 0
		for _, e := range kinds["CharacterClass"] {
			if string(e.Fields["subclass_of"]) == "null" {
				base++
			} else {
				subclasses++
			}
		}
		wantSpecies, wantBackground, wantFeats := 13, 1, 1
		if edition == "2024" {
			wantSpecies, wantBackground, wantFeats = 9, 4, 17
		}
		if base != 12 || subclasses != 12 || len(kinds["Species"]) != wantSpecies || len(kinds["Background"]) != wantBackground || len(kinds["Feat"]) != wantFeats || len(c.records["shared"]["Skill"]) != 18 {
			return fmt.Errorf("unexpected reference coverage: %s", edition)
		}
		for _, k := range []string{"Spell", "Item", "MagicItem", "Armor", "Weapon", "ClassFeature", "SpeciesTrait"} {
			if len(kinds[k]) == 0 {
				return fmt.Errorf("empty required reference category: %s/%s", edition, k)
			}
		}
	}
	return nil
}

// Search filters names and stable IDs only, preserving raw source fields.
// Unknown edition/category is distinct from an empty search result.
func (c *Catalog) Search(edition, category, query string, offset, limit int) ([]Entry, int, bool) {
	if !validEdition(edition) || offset < 0 || limit < 1 || limit > 100 {
		return nil, 0, false
	}
	entries, ok := c.categories(edition)[category]
	if !ok {
		return nil, 0, false
	}
	query = strings.ToLower(strings.TrimSpace(query))
	out := []Entry{}
	total := 0
	for _, e := range entries {
		var name string
		_ = json.Unmarshal(e.Fields["name"], &name)
		if query != "" && !strings.Contains(strings.ToLower(name+" "+e.ID), query) {
			continue
		}
		if total >= offset && len(out) < limit {
			out = append(out, e)
		}
		total++
	}
	return out, total, true
}

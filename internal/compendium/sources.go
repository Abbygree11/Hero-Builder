package compendium

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
)

// Metadata only. File paths and hashes come from the same pinned upstream
// tree as the SRD snapshot. No candidate's data is implicitly installed.
//
//go:embed sources-a.json
var sourcesA []byte

//go:embed sources-b.json
var sourcesB []byte

type SourceFile struct {
	Category string `json:"category"`
	Path     string `json:"path"`
	SHA      string `json:"sha"`
	Bytes    int64  `json:"bytes"`
}

type SourceDocument struct {
	ID               string       `json:"id"`
	Title            string       `json:"title"`
	Author           string       `json:"author"`
	Publisher        string       `json:"publisher"`
	Publication      string       `json:"publication"`
	GameSystem       string       `json:"gameSystem"`
	DeclaredLicenses []string     `json:"declaredLicenses"`
	Files            []SourceFile `json:"files"`
	Status           string       `json:"status"`
}

type SourceRegistry struct {
	Version  int              `json:"version"`
	Provider string           `json:"provider"`
	Revision string           `json:"revision"`
	Sources  []SourceDocument `json:"sources"`
}

// Sources distinguishes installed reference data, discovery candidates and
// separate game systems. A document's own license is metadata, not a grant
// of permission to redistribute every file or to enable its rules.
func (c *Catalog) Sources(edition string) (SourceRegistry, bool) {
	if !validEdition(edition) {
		return SourceRegistry{}, false
	}
	m := spec()
	r := SourceRegistry{Version: 1, Provider: m.Upstream, Revision: m.Revision, Sources: []SourceDocument{}}
	for _, data := range [][]byte{sourcesA, sourcesB} {
		var docs []SourceDocument
		if err := json.Unmarshal(data, &docs); err != nil {
			panic(err)
		}
		for _, d := range docs {
			if d.ID == "bfrd" || !strings.HasPrefix(d.GameSystem, "5e-") {
				continue // A5E and Black Flag are not automatic D&D overlays.
			}
			if d.ID != "core" && d.GameSystem != "5e-"+edition {
				continue
			}
			d.Status = "candidate_license_and_rules_review"
			switch d.ID {
			case "core":
				if len(c.records["shared"]) != 0 {
					d.Status = "reference_installed"
				}
			case "srd-" + edition:
				if len(c.records[edition]) != 0 {
					d.Status = "reference_installed"
				}
			case "spells-that-dont-suck":
				if len(c.records["supplement-2014-stds"]) != 0 {
					d.Status = "reference_installed_optional"
				}
			}
			r.Sources = append(r.Sources, d)
		}
	}
	sort.Slice(r.Sources, func(i, j int) bool { return r.Sources[i].ID < r.Sources[j].ID })
	return r, true
}

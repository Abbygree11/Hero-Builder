// Package shape provides edition-specific Wild Shape reference forms.
// Data: SRD 5.1 and SRD 5.2.1, CC BY 4.0, Open5e pinned revision
// 1253adb7e58dde6cae556c6bd3515dcb521b723e. The 2024 octopus CON/CHA fields and CON save are corrected
// against the D&D Beyond 2024 Basic Rules creature stat block.
// Attack numbers are extracted from action text, not the inconsistent damage relation.
// Additional effects in the original action text require table adjudication.
package shape

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

//go:embed beasts.json
var beastJSON []byte

type Damage struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
	Sides int    `json:"sides"`
	Flat  int    `json:"flat"`
}

type Action struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Text        string  `json:"text"`
	Timing      string  `json:"timing"`
	AttackBonus *int    `json:"attackBonus,omitempty"`
	Damage      *Damage `json:"damage,omitempty"`
}

type Trait struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

type Beast struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	CRQuarter int            `json:"crQuarter"`
	AC        int            `json:"ac"`
	HP        int            `json:"hp"`
	HitDice   string         `json:"hitDice"`
	Size      string         `json:"size"`
	Scores    [6]int         `json:"scores"`
	Speeds    map[string]int `json:"speeds"`
	Skills    map[string]int `json:"skills"`
	Saves     map[string]int `json:"saves"`
	Actions   []Action       `json:"actions"`
	Traits    []Trait        `json:"traits"`
}

func Catalog(profile ruleset.Ref) ([]Beast, error) {
	if _, err := ruleset.Resolve(profile); err != nil {
		return nil, err
	}
	var editions map[string][]Beast
	if err := json.Unmarshal(beastJSON, &editions); err != nil {
		return nil, err
	}
	rows, ok := editions[string(profile.Edition)]
	if !ok {
		return nil, fmt.Errorf("unsupported beast edition")
	}
	seen := map[string]bool{}
	for _, b := range rows {
		if b.ID == "" || seen[b.ID] || b.HP < 1 || b.AC < 1 || b.CRQuarter < 0 || b.CRQuarter > 4 {
			return nil, fmt.Errorf("invalid beast %q", b.ID)
		}
		seen[b.ID] = true
		for _, score := range b.Scores {
			if score < 1 || score > 30 {
				return nil, fmt.Errorf("invalid beast ability %q", b.ID)
			}
		}
	}
	return rows, nil
}

func Eligible(profile ruleset.Ref, level int, b Beast) bool {
	if level < 2 {
		return false
	}
	limit := 1
	if level >= 8 {
		limit = 4
	} else if level >= 4 {
		limit = 2
	}
	return b.CRQuarter <= limit && (level >= 8 || b.Speeds["fly"] == 0) &&
		(profile.Edition != ruleset.DnD2014 || level >= 4 || b.Speeds["swim"] == 0)
}

func KnownLimit(profile ruleset.Ref, level int) int {
	if profile.Edition != ruleset.DnD2024 || level < 2 {
		return 0
	}
	if level >= 8 {
		return 8
	}
	if level >= 4 {
		return 6
	}
	return 4
}

func Lookup(profile ruleset.Ref, id string) (Beast, error) {
	rows, err := Catalog(profile)
	if err != nil {
		return Beast{}, err
	}
	for _, b := range rows {
		if b.ID == id {
			return b, nil
		}
	}
	return Beast{}, fmt.Errorf("unknown beast %q", id)
}

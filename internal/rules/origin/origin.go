// Package origin resolves version-pinned D&D origin selections into grants.
// It does not activate a document profile or import copyrighted catalog text.
package origin

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type Kind string

const (
	Species    Kind = "species"
	Variant    Kind = "variant"
	Background Kind = "background"
)

type GrantKind string

const (
	Skill           GrantKind = "skill"
	Tool            GrantKind = "tool"
	Language        GrantKind = "language"
	Proficiency     GrantKind = "proficiency"
	Movement        GrantKind = "movement"
	Sense           GrantKind = "sense"
	Resistance      GrantKind = "resistance"
	Size            GrantKind = "size"
	Feature         GrantKind = "feature"
	Feat            GrantKind = "feat"
	Spell           GrantKind = "spell"
	Action          GrantKind = "action"
	Resource        GrantKind = "resource"
	AbilityIncrease GrantKind = "ability-increase"
)

// Grant describes an entitlement. Movement/sense values are feet, not
// additive bonuses; other grants are references to versioned content IDs.
// MinLevel gates a grant by total level, with zero meaning immediately.
type Grant struct {
	ID       string
	Kind     GrantKind
	Target   string
	Value    int
	MinLevel int
}

type ChoiceGroup struct {
	ID      string
	Count   int
	Options []Grant
}

type Increase struct {
	Stat   effect.Stat `json:"stat"`
	Amount int         `json:"amount"`
}

type Definition struct {
	ID              string
	Name            string
	Kind            Kind
	Parent          string
	RequiresVariant bool
	FixedASI        []Increase
	AllowedASI      []effect.Stat
	Bonuses         []effect.NumericEffect
	Grants          []Grant
	Choices         []ChoiceGroup
}

type Catalog struct {
	ID          string
	Version     string
	Profile     ruleset.Ref
	Source      string
	License     string
	Definitions []Definition
}

type Selection struct {
	CatalogID      string                         `json:"catalogId"`
	CatalogVersion string                         `json:"catalogVersion"`
	Profile        ruleset.Ref                    `json:"profile"`
	SpeciesID      string                         `json:"speciesId"`
	VariantID      string                         `json:"variantId"`
	BackgroundID   string                         `json:"backgroundId"`
	BackgroundASI  []Increase                     `json:"backgroundAsi"`
	Choices        map[string]map[string][]string `json:"choices"`
}

type Entitlement struct {
	SourceID string
	Grant    Grant
}

type Result struct {
	Profile        ruleset.Ref
	CatalogID      string
	CatalogVersion string
	Sources        []effect.Source
	Entitlements   []Entitlement
}

func id(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

func stat(s effect.Stat) bool {
	switch s {
	case effect.STR, effect.DEX, effect.CON, effect.INT, effect.WIS, effect.CHA:
		return true
	}
	return false
}

func validateGrant(g Grant) error {
	if !id(g.ID) || !id(g.Target) || g.MinLevel < 0 || g.MinLevel > 20 {
		return fmt.Errorf("invalid origin grant")
	}
	switch g.Kind {
	case AbilityIncrease:
		if stat(effect.Stat(g.Target)) && g.Value == 1 && g.MinLevel == 0 {
			return nil
		}
	case Movement, Sense:
		if g.Value > 0 && g.Value <= 1000000 {
			return nil
		}
	case Skill:
		if _, err := check.DefaultStat(check.Skill(g.Target)); err == nil && g.Value == 0 {
			return nil
		}
	case Tool, Language, Proficiency, Resistance, Size, Feature, Feat, Spell, Action, Resource:
		if g.Value == 0 {
			return nil
		}
	}
	return fmt.Errorf("invalid origin grant kind or value")
}

func validateDefinition(d Definition, edition ruleset.EditionID) error {
	if !id(d.ID) || strings.TrimSpace(d.Name) == "" || len(d.Name) > 512 || len(d.Grants) > 100 || len(d.Choices) > 32 {
		return fmt.Errorf("invalid origin definition")
	}
	switch d.Kind {
	case Species:
		if d.Parent != "" {
			return fmt.Errorf("species cannot have parent")
		}
	case Variant:
		if !id(d.Parent) || d.RequiresVariant {
			return fmt.Errorf("invalid variant")
		}
	case Background:
		if d.Parent != "" || d.RequiresVariant {
			return fmt.Errorf("invalid background")
		}
	default:
		return fmt.Errorf("unknown origin kind")
	}
	if edition == ruleset.DnD2014 {
		if len(d.AllowedASI) != 0 || d.Kind == Background && len(d.FixedASI) != 0 {
			return fmt.Errorf("2014 origin ASI belongs to species or variant")
		}
	} else if len(d.FixedASI) != 0 || d.Kind != Background && len(d.AllowedASI) != 0 || d.Kind == Background && len(d.AllowedASI) != 3 {
		return fmt.Errorf("2024 ASI belongs to background")
	}
	seen := map[effect.Stat]bool{}
	for _, a := range d.FixedASI {
		if !stat(a.Stat) || seen[a.Stat] || a.Amount < 1 || a.Amount > 2 {
			return fmt.Errorf("invalid fixed ASI")
		}
		seen[a.Stat] = true
	}
	for _, a := range d.AllowedASI {
		if !stat(a) || seen[a] {
			return fmt.Errorf("invalid background ASI options")
		}
		seen[a] = true
	}
	grantIDs := map[string]bool{}
	add := func(g Grant) error {
		if err := validateGrant(g); err != nil {
			return err
		}
		if g.Kind == AbilityIncrease && (edition != ruleset.DnD2014 || d.Kind == Background) {
			return fmt.Errorf("selected ability increase belongs to 2014 species")
		}
		if grantIDs[g.ID] {
			return fmt.Errorf("duplicate grant ID")
		}
		grantIDs[g.ID] = true
		return nil
	}
	for _, g := range d.Grants {
		if err := add(g); err != nil {
			return err
		}
	}
	groups := map[string]bool{}
	for _, g := range d.Choices {
		if !id(g.ID) || groups[g.ID] || g.Count < 1 || g.Count > len(g.Options) || len(g.Options) > 100 {
			return fmt.Errorf("invalid origin choice group")
		}
		groups[g.ID] = true
		targets := map[[2]string]bool{}
		for _, o := range g.Options {
			key := [2]string{string(o.Kind), o.Target}
			if targets[key] {
				return fmt.Errorf("duplicate choice target")
			}
			targets[key] = true
			if err := add(o); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateASI(d Definition, selected []Increase, edition ruleset.EditionID) error {
	if edition == ruleset.DnD2014 {
		if len(selected) != 0 {
			return fmt.Errorf("unexpected background ASI")
		}
		return nil
	}
	allowed := map[effect.Stat]bool{}
	for _, s := range d.AllowedASI {
		allowed[s] = true
	}
	seen := map[effect.Stat]bool{}
	total := 0
	for _, a := range selected {
		if !allowed[a.Stat] || seen[a.Stat] || a.Amount < 1 || a.Amount > 2 {
			return fmt.Errorf("invalid background ASI allocation")
		}
		seen[a.Stat] = true
		total += a.Amount
	}
	if total != 3 || len(selected) < 2 || len(selected) > 3 {
		return fmt.Errorf("background ASI must allocate three points")
	}
	return nil
}

// Resolve requires exact catalog and profile identity. The selected grants are
// recomputed, not appended to a saved character. Catalogs are trusted inputs.
func Resolve(c Catalog, s Selection, level int) (Result, error) {
	if _, err := ruleset.Resolve(c.Profile); err != nil {
		return Result{}, err
	}
	if c.Profile.Edition != ruleset.DnD2014 && c.Profile.Edition != ruleset.DnD2024 {
		return Result{}, ruleset.ErrUnavailable
	}
	if !id(c.ID) || !id(c.Version) || strings.TrimSpace(c.Source) == "" || strings.TrimSpace(c.License) == "" ||
		c.Profile != s.Profile || c.ID != s.CatalogID || c.Version != s.CatalogVersion ||
		level < 1 || level > 20 || len(c.Definitions) > 10000 {
		return Result{}, fmt.Errorf("invalid origin catalog or selection identity")
	}
	defs := map[string]Definition{}
	for _, d := range c.Definitions {
		if err := validateDefinition(d, c.Profile.Edition); err != nil {
			return Result{}, err
		}
		if _, exists := defs[d.ID]; exists {
			return Result{}, fmt.Errorf("duplicate origin definition")
		}
		defs[d.ID] = d
	}
	for _, d := range c.Definitions {
		if d.Kind == Variant && defs[d.Parent].Kind != Species {
			return Result{}, fmt.Errorf("unknown variant parent")
		}
	}
	species, bg := defs[s.SpeciesID], defs[s.BackgroundID]
	if species.Kind != Species || bg.Kind != Background {
		return Result{}, fmt.Errorf("invalid origin selection")
	}
	selected := []Definition{species}
	if s.VariantID != "" {
		v := defs[s.VariantID]
		if v.Kind != Variant || v.Parent != species.ID {
			return Result{}, fmt.Errorf("variant does not belong to selected species")
		}
		selected = append(selected, v)
	} else if species.RequiresVariant {
		return Result{}, fmt.Errorf("variant selection required")
	}
	selected = append(selected, bg)
	if err := validateASI(bg, s.BackgroundASI, c.Profile.Edition); err != nil {
		return Result{}, err
	}
	out := Result{Profile: c.Profile, CatalogID: c.ID, CatalogVersion: c.Version}
	used := map[string]bool{}
	knownLanguages := map[string]bool{}
	knownSkills := map[string]bool{}
	for _, d := range selected {
		for _, g := range d.Grants {
			if g.Kind == Skill && g.MinLevel <= level {
				knownSkills[g.Target] = true
			}
		}
	}
	if c.Profile.Edition == ruleset.DnD2014 {
		for _, d := range selected {
			for _, g := range d.Grants {
				if g.Kind == Language && g.MinLevel <= level {
					knownLanguages[g.Target] = true
				}
			}
		}
	}
	for _, d := range selected {
		used[d.ID] = true
		sid := "origin:" + c.ID + ":" + c.Version + ":" + d.ID
		src := effect.Source{ID: sid, Name: d.Name, Kind: effect.Species, Bonuses: d.Bonuses}
		asi := d.FixedASI
		if d.Kind == Background {
			src.Kind = effect.Background
			asi = s.BackgroundASI
		}
		for _, a := range asi {
			src.Effects = append(src.Effects, effect.AbilityEffect{ID: "asi-" + string(a.Stat), Stat: a.Stat, Amount: a.Amount})
		}
		add := func(g Grant) {
			if g.Kind == AbilityIncrease {
				src.Effects = append(src.Effects, effect.AbilityEffect{ID: "choice-asi-" + g.Target, Stat: effect.Stat(g.Target), Amount: g.Value})
			}
			if g.MinLevel <= level {
				out.Entitlements = append(out.Entitlements, Entitlement{SourceID: sid, Grant: g})
			}
		}
		for _, g := range d.Grants {
			add(g)
		}
		picks := s.Choices[d.ID]
		if len(picks) != len(d.Choices) {
			return Result{}, fmt.Errorf("missing or extra origin choices")
		}
		for _, group := range d.Choices {
			ids := picks[group.ID]
			if len(ids) != group.Count {
				return Result{}, fmt.Errorf("wrong number of origin choices")
			}
			seen := map[string]bool{}
			for _, chosen := range ids {
				found := false
				for _, opt := range group.Options {
					if opt.ID == chosen && !seen[chosen] {
						if c.Profile.Edition == ruleset.DnD2014 && opt.Kind == Language && opt.MinLevel <= level {
							if knownLanguages[opt.Target] {
								return Result{}, fmt.Errorf("language already granted: %s", opt.Target)
							}
							knownLanguages[opt.Target] = true
						}
						if opt.Kind == Skill && opt.MinLevel <= level {
							if knownSkills[opt.Target] {
								return Result{}, fmt.Errorf("skill already granted: %s", opt.Target)
							}
							knownSkills[opt.Target] = true
						}
						add(opt)
						seen[chosen], found = true, true
						break
					}
				}
				if !found {
					return Result{}, fmt.Errorf("invalid or duplicate origin choice")
				}
			}
		}
		out.Sources = append(out.Sources, src)
	}
	for k := range s.Choices {
		if !used[k] {
			return Result{}, fmt.Errorf("choices for unselected origin")
		}
	}
	// Copy nested effect conditions as well as slices; the result owns its data.
	b, err := json.Marshal(out)
	if err != nil {
		return Result{}, err
	}
	var independent Result
	if err := json.Unmarshal(b, &independent); err != nil {
		return Result{}, err
	}
	return independent, nil
}

// Package effect resolves numeric effects from owned sources without mutation.
package effect

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
)

type SourceKind string

const (
	Feat       SourceKind = "feat"
	Class      SourceKind = "class"
	Subclass   SourceKind = "subclass"
	Species    SourceKind = "species"
	Background SourceKind = "background"
	Item       SourceKind = "item"
	Spell      SourceKind = "spell"
	Condition  SourceKind = "condition"
	Manual     SourceKind = "manual"
)

type Stat string

const (
	STR      Stat = "str"
	DEX      Stat = "dex"
	CON      Stat = "con"
	INT      Stat = "int"
	WIS      Stat = "wis"
	CHA      Stat = "cha"
	MaxScore      = 1000000
)

// AbilityEffect adds to one score. Cap limits positive increases without reducing
// an already higher score. Empty Condition means the owned source is sufficient.
type AbilityEffect struct {
	ID        string `json:"id"`
	Stat      Stat   `json:"stat"`
	Amount    int    `json:"amount"`
	Cap       *int   `json:"cap,omitempty"`
	Condition string `json:"condition,omitempty"`
	Priority  int    `json:"priority,omitempty"`
}
type Source struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Kind    SourceKind      `json:"kind"`
	Effects []AbilityEffect `json:"effects"`
}
type Change struct {
	SourceID   string `json:"sourceId"`
	SourceName string `json:"sourceName"`
	EffectID   string `json:"effectId"`
	Stat       Stat   `json:"stat"`
	Before     int    `json:"before"`
	After      int    `json:"after"`
}
type Result struct {
	Scores  ability.Scores `json:"scores"`
	Changes []Change       `json:"changes"`
}

func validID(s string) bool { return s != "" && strings.TrimSpace(s) == s && len(s) <= 256 }
func (k SourceKind) valid() bool {
	switch k {
	case Feat, Class, Subclass, Species, Background, Item, Spell, Condition, Manual:
		return true
	}
	return false
}
func (e AbilityEffect) validate() error {
	switch e.Stat {
	case STR, DEX, CON, INT, WIS, CHA:
	default:
		return fmt.Errorf("invalid ability target: %q", e.Stat)
	}
	if !validID(e.ID) || e.Amount == 0 || e.Amount < -1000 || e.Amount > 1000 || e.Priority < -1000 || e.Priority > 1000 || (e.Condition != "" && !validID(e.Condition)) {
		return fmt.Errorf("invalid effect: %q", e.ID)
	}
	if e.Cap != nil && (e.Amount < 0 || *e.Cap < 1 || *e.Cap > MaxScore) {
		return fmt.Errorf("invalid increase cap: %q", e.ID)
	}
	return nil
}

type entry struct {
	source Source
	effect AbilityEffect
}

func commute(a, b AbilityEffect) bool {
	return (a.Cap == nil && b.Cap == nil) || (a.Cap != nil && b.Cap != nil && *a.Cap == *b.Cap)
}

// ResolveAbilities evaluates an explicit collection of owned sources from the
// original scores. Condition facts are supplied by the caller, never inferred
// from the result. Equal-priority noncommuting effects are rejected.
func ResolveAbilities(base ability.Scores, policy ability.ScorePolicy, sources []Source, facts map[string]bool) (Result, error) {
	if err := base.Validate(policy); err != nil {
		return Result{}, err
	}
	values := map[Stat]int{STR: base.STR, DEX: base.DEX, CON: base.CON, INT: base.INT, WIS: base.WIS, CHA: base.CHA}
	for _, v := range values {
		if v > MaxScore {
			return Result{}, fmt.Errorf("base score out of range")
		}
	}
	if len(sources) > 100 {
		return Result{}, fmt.Errorf("too many sources")
	}
	seen := map[string]bool{}
	var active []entry
	for _, s := range sources {
		if !validID(s.ID) || seen[s.ID] || strings.TrimSpace(s.Name) == "" || len(s.Name) > 512 || !s.Kind.valid() || len(s.Effects) > 100 {
			return Result{}, fmt.Errorf("invalid or duplicate source: %q", s.ID)
		}
		seen[s.ID] = true
		ids := map[string]bool{}
		for _, e := range s.Effects {
			if err := e.validate(); err != nil {
				return Result{}, err
			}
			if ids[e.ID] {
				return Result{}, fmt.Errorf("duplicate effect: %s/%s", s.ID, e.ID)
			}
			ids[e.ID] = true
			if e.Condition == "" || facts[e.Condition] {
				active = append(active, entry{s, e})
			}
		}
	}
	sort.Slice(active, func(i, j int) bool {
		a, b := active[i], active[j]
		if a.effect.Priority != b.effect.Priority {
			return a.effect.Priority < b.effect.Priority
		}
		if a.source.ID != b.source.ID {
			return a.source.ID < b.source.ID
		}
		return a.effect.ID < b.effect.ID
	})
	previous := map[Stat]AbilityEffect{}
	out := Result{Changes: make([]Change, 0, len(active))}
	for _, a := range active {
		e := a.effect
		if p, ok := previous[e.Stat]; ok && p.Priority == e.Priority && !commute(p, e) {
			return Result{}, fmt.Errorf("ambiguous priority for %s", e.Stat)
		}
		previous[e.Stat] = e
		before := values[e.Stat]
		after := before + e.Amount
		if e.Cap != nil {
			after = max(before, min(after, *e.Cap))
		}
		values[e.Stat] = after
		out.Changes = append(out.Changes, Change{SourceID: a.source.ID, SourceName: a.source.Name, EffectID: e.ID, Stat: e.Stat, Before: before, After: after})
	}
	out.Scores = ability.Scores{STR: values[STR], DEX: values[DEX], CON: values[CON], INT: values[INT], WIS: values[WIS], CHA: values[CHA]}
	for _, v := range values {
		if v > MaxScore {
			return Result{}, fmt.Errorf("effective score out of range")
		}
	}
	if err := out.Scores.Validate(policy); err != nil {
		return Result{}, err
	}
	return out, nil
}

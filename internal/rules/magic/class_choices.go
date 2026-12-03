package magic

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// ClassSpellChoices stores ordinary selections, not granted source or ability.
// Wizard retains its distinct spellbook model. Subclass bonus spells, Arcanum,
// Magical Secrets, ritual access and other special grants are separate work.
type ClassSpellChoices struct {
	ClassID  string   `json:"classId"`
	Cantrips []string `json:"cantrips"`
	Spells   []string `json:"spells"`
}

type ClassSpellLimit struct {
	Ability       check.Stat
	Cantrips      int
	Spells        int
	MaxSpellLevel int
	Known         bool
}

var known2014 = map[string][21]int{
	"bard":     {0, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 15, 16, 18, 19, 19, 20, 22, 22, 22},
	"ranger":   {0, 0, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11},
	"sorcerer": {0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 12, 13, 13, 14, 14, 15, 15, 15, 15},
	"warlock":  {0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 10, 11, 11, 12, 12, 13, 13, 14, 14, 15, 15},
}

var prepared2024 = map[string][21]int{
	"bard":     {0, 4, 5, 6, 7, 9, 10, 11, 12, 14, 15, 16, 16, 17, 17, 18, 18, 19, 20, 21, 22},
	"cleric":   {0, 4, 5, 6, 7, 9, 10, 11, 12, 14, 15, 16, 16, 17, 17, 18, 18, 19, 20, 21, 22},
	"druid":    {0, 4, 5, 6, 7, 9, 10, 11, 12, 14, 15, 16, 16, 17, 17, 18, 18, 19, 20, 21, 22},
	"paladin":  {0, 2, 3, 4, 5, 6, 6, 7, 7, 9, 9, 10, 10, 11, 11, 12, 12, 14, 14, 15, 15},
	"ranger":   {0, 2, 3, 4, 5, 6, 6, 7, 7, 9, 9, 10, 10, 11, 11, 12, 12, 14, 14, 15, 15},
	"sorcerer": {0, 2, 4, 6, 7, 9, 10, 11, 12, 14, 15, 16, 16, 17, 17, 18, 18, 19, 20, 21, 22},
	"warlock":  {0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 10, 11, 11, 12, 12, 13, 13, 14, 14, 15, 15},
}

// OrdinaryClassSpellLimit uses class level, not effective multiclass caster
// level. The score is the permanent casting score at the current character level.
func OrdinaryClassSpellLimit(profile ruleset.Ref, c ClassLevel, score int) (ClassSpellLimit, error) {
	if c.ClassID == "wizard" || c.ClassID == "fighter" || c.ClassID == "rogue" || c.ClassID == "monk" || c.ClassID == "barbarian" {
		return ClassSpellLimit{}, nil
	}
	layout, err := ResolveSlots(profile, []ClassLevel{c}, "")
	if err != nil {
		return ClassSpellLimit{}, err
	}
	if len(layout.Classes) == 0 {
		return ClassSpellLimit{}, nil
	}
	a := layout.Classes[0]
	mod, err := ability.Modifier(score)
	if err != nil {
		return ClassSpellLimit{}, err
	}
	out := ClassSpellLimit{Ability: a.Ability, MaxSpellLevel: a.MaxSpellLevel}
	switch c.ClassID {
	case "bard", "druid", "warlock":
		out.Cantrips = 2
	case "cleric":
		out.Cantrips = 3
	case "sorcerer":
		out.Cantrips = 4
	}
	if out.Cantrips > 0 {
		if c.Level >= 4 {
			out.Cantrips++
		}
		if c.Level >= 10 {
			out.Cantrips++
		}
	}
	if profile.Edition == ruleset.DnD2024 {
		out.Spells = prepared2024[c.ClassID][c.Level]
	} else if c.ClassID == "cleric" || c.ClassID == "druid" {
		out.Spells = max(1, c.Level+mod)
	} else if c.ClassID == "paladin" {
		out.Spells = max(1, c.Level/2+mod)
	} else {
		out.Known = true
		out.Spells = known2014[c.ClassID][c.Level]
	}
	return out, nil
}

type ClassSpellAcquisition struct {
	Selection SpellSelection
	Limits    map[string]ClassSpellLimit
	Missing   int
}

// ResolveClassSpellChoices rejects duplicates, wrong classes and spell levels,
// even if a multiclass character has higher-level ordinary slots. It validates
// the current bounded selections; replacement timing and level-up acquisition
// are governed by the character command layer, not by arbitrary client grants.
func ResolveClassSpellChoices(profile ruleset.Ref, classes []ClassLevel, scores ability.Scores, choices []ClassSpellChoices, packages ...string) (ClassSpellAcquisition, error) {
	id, version, err := ClassSpellCatalogRef(profile, packages)
	if err != nil {
		return ClassSpellAcquisition{}, err
	}
	out := ClassSpellAcquisition{Selection: SpellSelection{Profile: profile, CatalogID: id, Version: version}, Limits: map[string]ClassSpellLimit{}}
	for _, c := range classes {
		score := scores.CHA
		if c.ClassID == "cleric" || c.ClassID == "druid" || c.ClassID == "ranger" {
			score = scores.WIS
		}
		limit, err := OrdinaryClassSpellLimit(profile, c, score)
		if err != nil {
			return ClassSpellAcquisition{}, err
		}
		if limit.Ability != "" {
			out.Limits[c.ClassID] = limit
			out.Missing += limit.Cantrips + limit.Spells
		}
	}
	if len(choices) == 0 {
		return out, nil
	}
	catalog, err := StarterSpellCatalog(profile, out.Selection.CatalogID, out.Selection.Version)
	if err != nil {
		return ClassSpellAcquisition{}, err
	}
	seenClasses := map[string]bool{}
	for _, choice := range choices {
		limit, ok := out.Limits[choice.ClassID]
		if !ok || seenClasses[choice.ClassID] || len(choice.Cantrips) > limit.Cantrips || len(choice.Spells) > limit.Spells {
			return ClassSpellAcquisition{}, fmt.Errorf("invalid class spell selection or quota")
		}
		seenClasses[choice.ClassID] = true
		seen := map[string]bool{}
		add := func(ids []string, cantrip bool) error {
			for _, id := range ids {
				d, err := catalog.lookup(id)
				if err != nil || seen[id] || !slices.Contains(d.Classes, choice.ClassID) || (d.Level == 0) != cantrip || d.Level > limit.MaxSpellLevel {
					return fmt.Errorf("invalid spell choice for %s: %s", choice.ClassID, id)
				}
				seen[id] = true
				out.Selection.Access = append(out.Selection.Access, SpellAccess{ID: "class:" + choice.ClassID + ":" + id, SpellID: id, Source: ClassSource, SourceID: choice.ClassID})
				out.Missing--
			}
			return nil
		}
		if err := add(choice.Cantrips, true); err != nil {
			return ClassSpellAcquisition{}, err
		}
		if err := add(choice.Spells, false); err != nil {
			return ClassSpellAcquisition{}, err
		}
	}
	return out, nil
}

// AdditionsLimit uses the next class's actual quotas; a pre-existing 2014
// daily-preparation list may remain unchanged until its next long rest.
func AdditionsLimit(profile ruleset.Ref, previous ClassSpellLimit, next ClassSpellLimit, choice ClassSpellChoices) (cantrips, spells int) {
	cantrips = max(0, next.Cantrips-len(choice.Cantrips))
	spells = max(0, next.Spells-len(choice.Spells))
	if profile.Edition == ruleset.DnD2014 && previous.Ability != "" && !next.Known {
		spells = 0
	}
	return
}

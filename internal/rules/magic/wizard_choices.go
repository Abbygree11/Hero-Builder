package magic

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// LearnedWizardSpell is a level-up acquisition, not an adventure copy or grant.
type LearnedWizardSpell struct {
	SpellID    string `json:"spellId"`
	ClassLevel int    `json:"classLevel"`
}

// WizardChoices stores choices only. Source, ability and slot permission are
// derived from the trusted catalog and actual class levels, never supplied here.
type WizardChoices struct {
	CatalogID string               `json:"catalogId"`
	Version   string               `json:"version"`
	Cantrips  []string             `json:"cantrips"`
	Book      []LearnedWizardSpell `json:"book"`
	Prepared  []string             `json:"prepared"`
}

type WizardChoiceGap struct {
	Kind       string
	ClassLevel int
	Count      int
}

type WizardAcquisition struct {
	Selection     SpellSelection
	CantripLimit  int
	PreparedLimit int
	Missing       []WizardChoiceGap
}

// ResolveWizardChoices validates the supported part of an unfinished build.
// Missing choices are explicit, not proof of a complete legal Wizard. The small
// v1 catalog cannot fill a complete spellbook; this does not relax its quotas.
// Copies, replacements, rituals and subclass bonus spells require other rules.
func ResolveWizardChoices(profile ruleset.Ref, classes []ClassLevel, intelligence int, choices WizardChoices) (WizardAcquisition, error) {
	catalog, err := StarterSpellCatalog(profile, choices.CatalogID, choices.Version)
	if err != nil {
		return WizardAcquisition{}, err
	}
	if _, err := ResolveSlots(profile, classes, ""); err != nil {
		return WizardAcquisition{}, err
	}
	level := 0
	for _, c := range classes {
		if c.ClassID == "wizard" {
			level = c.Level
		}
	}
	if level == 0 || intelligence < 1 || intelligence > 30 {
		return WizardAcquisition{}, fmt.Errorf("wizard choices require a wizard and valid Intelligence")
	}
	mod, err := ability.Modifier(intelligence)
	if err != nil {
		return WizardAcquisition{}, err
	}
	out := WizardAcquisition{Selection: SpellSelection{Profile: profile, CatalogID: catalog.ID, Version: catalog.Version}, CantripLimit: 3, PreparedLimit: max(1, level+mod)}
	if level >= 4 {
		out.CantripLimit = 4
	}
	if level >= 10 {
		out.CantripLimit = 5
	}
	if profile.Edition == ruleset.DnD2024 {
		limits := [21]int{0, 4, 5, 6, 7, 9, 10, 11, 12, 14, 15, 16, 16, 17, 18, 19, 21, 22, 23, 24, 25}
		out.PreparedLimit = limits[level]
	}
	if len(choices.Cantrips) > out.CantripLimit || len(choices.Prepared) > out.PreparedLimit || len(choices.Book) > 44 {
		return WizardAcquisition{}, fmt.Errorf("wizard selection exceeds quota")
	}
	seen := map[string]bool{}
	validate := func(id string, cantrip bool, maxLevel int) error {
		d, err := catalog.lookup(id)
		if err != nil {
			return err
		}
		if seen[id] || !slices.Contains(d.Classes, "wizard") || (d.Level == 0) != cantrip || d.Level > maxLevel {
			return fmt.Errorf("invalid wizard acquisition: %s", id)
		}
		seen[id] = true
		return nil
	}
	grant := func(id string) {
		out.Selection.Access = append(out.Selection.Access, SpellAccess{ID: "wizard:" + id, SpellID: id, Source: ClassSource, SourceID: "wizard"})
	}
	for _, id := range choices.Cantrips {
		if err := validate(id, true, 0); err != nil {
			return WizardAcquisition{}, err
		}
		grant(id)
	}
	if missing := out.CantripLimit - len(choices.Cantrips); missing > 0 {
		out.Missing = append(out.Missing, WizardChoiceGap{Kind: "cantrips", Count: missing})
	}
	counts := make([]int, level+1)
	book := map[string]bool{}
	for _, entry := range choices.Book {
		if entry.ClassLevel < 1 || entry.ClassLevel > level {
			return WizardAcquisition{}, fmt.Errorf("invalid acquisition class level")
		}
		if err := validate(entry.SpellID, false, min(9, (entry.ClassLevel+1)/2)); err != nil {
			return WizardAcquisition{}, err
		}
		book[entry.SpellID] = true
		counts[entry.ClassLevel]++
	}
	for l := 1; l <= level; l++ {
		limit := 2
		if l == 1 {
			limit = 6
		}
		if counts[l] > limit {
			return WizardAcquisition{}, fmt.Errorf("too many spells acquired at wizard level %d", l)
		}
		if counts[l] < limit {
			out.Missing = append(out.Missing, WizardChoiceGap{Kind: "spellbook", ClassLevel: l, Count: limit - counts[l]})
		}
	}
	prepared := map[string]bool{}
	for _, id := range choices.Prepared {
		if !book[id] || prepared[id] {
			return WizardAcquisition{}, fmt.Errorf("prepared spell is duplicate or absent from book")
		}
		prepared[id] = true
		grant(id)
	}
	if len(prepared) < out.PreparedLimit {
		out.Missing = append(out.Missing, WizardChoiceGap{Kind: "prepared", Count: out.PreparedLimit - len(prepared)})
	}
	slices.SortFunc(out.Selection.Access, func(a, b SpellAccess) int {
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})
	return out, nil
}

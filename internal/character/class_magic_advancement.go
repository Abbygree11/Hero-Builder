package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type SheetClassMagicPlan struct {
	ClassID        string           `json:"classId"`
	CatalogID      string           `json:"catalogId"`
	CatalogVersion string           `json:"catalogVersion"`
	CantripCount   wireInt          `json:"cantripCount"`
	SpellCount     wireInt          `json:"spellCount"`
	CantripOptions []SheetSpellName `json:"cantripOptions"`
	SpellOptions   []SheetSpellName `json:"spellOptions"`
}

func storedClassSpells(choices []magic.ClassSpellChoices, id string) (magic.ClassSpellChoices, int) {
	for i, choice := range choices {
		if choice.ClassID == id {
			return choice, i
		}
	}
	return magic.ClassSpellChoices{ClassID: id}, -1
}

func classMagicPlan(profile ruleset.Ref, id string, choices []magic.ClassSpellChoices, before, after magic.ClassSpellAcquisition) (*SheetClassMagicPlan, error) {
	limit, ok := after.Limits[id]
	if !ok {
		return nil, nil
	}
	current, _ := storedClassSpells(choices, id)
	cantrips, spells := magic.AdditionsLimit(profile, before.Limits[id], limit, current)
	if cantrips == 0 && spells == 0 {
		return nil, nil
	}
	out := &SheetClassMagicPlan{ClassID: id, CatalogID: after.Selection.CatalogID, CatalogVersion: after.Selection.Version, CantripCount: wireInt(cantrips), SpellCount: wireInt(spells)}
	catalog, err := magic.StarterSpellCatalog(profile, out.CatalogID, out.CatalogVersion)
	if err != nil {
		return nil, err
	}
	for _, def := range catalog.Spells {
		if !slices.Contains(def.Classes, id) {
			continue
		}
		row := SheetSpellName{ID: def.ID, Name: def.Name, Level: wireInt(def.Level)}
		if def.Level == 0 && !slices.Contains(current.Cantrips, def.ID) {
			out.CantripOptions = append(out.CantripOptions, row)
		}
		if def.Level > 0 && def.Level <= limit.MaxSpellLevel && !slices.Contains(current.Spells, def.ID) {
			out.SpellOptions = append(out.SpellOptions, row)
		}
	}
	return out, nil
}

// Validate and apply new ordinary choices without mutating earlier selections.
// No replacement or acquisition from a different class is implied.
func applyClassMagicAdditions(d *BuilderDraft, id string, before, after magic.ClassSpellAcquisition, additions *magic.ClassSpellChoices) error {
	plan, err := classMagicPlan(d.Progression.Profile, id, d.Choices.ClassSpells, before, after)
	if err != nil {
		return err
	}
	if plan == nil {
		if additions != nil {
			return fmt.Errorf("class spell additions unavailable")
		}
		return nil
	}
	if additions == nil || additions.ClassID != id || len(additions.Cantrips) != int(plan.CantripCount) || len(additions.Spells) != int(plan.SpellCount) {
		return fmt.Errorf("incomplete or invalid class spell additions")
	}
	current, index := storedClassSpells(d.Choices.ClassSpells, id)
	current.Cantrips = append(slices.Clone(current.Cantrips), additions.Cantrips...)
	current.Spells = append(slices.Clone(current.Spells), additions.Spells...)
	d.Choices.ClassSpells = slices.Clone(d.Choices.ClassSpells)
	if index < 0 {
		d.Choices.ClassSpells = append(d.Choices.ClassSpells, current)
	} else {
		d.Choices.ClassSpells[index] = current
	}
	// The subsequent full draft preview revalidates the spell list, class,
	// duplicate choices and independent class spell-level limit.
	return nil
}

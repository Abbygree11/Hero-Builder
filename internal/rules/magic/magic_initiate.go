package magic

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const MagicInitiatePoolID = "origin:magic-initiate"

type MagicInitiateChoices struct {
	Ability  check.Stat `json:"ability"`
	Cantrips []string   `json:"cantrips"`
	Spell    string     `json:"spell"`
}

type MagicInitiateAcquisition struct {
	Selection SpellSelection
	List      string
	Ability   check.Stat
	Spell     string
}

// ResolveMagicInitiate requires the list supplied by the actual background.
// This bounded 2024 starter origin pins srd-spells/v3; it is not a class
// level or a freely editable SpellAccess list.
func ResolveMagicInitiate(profile ruleset.Ref, list string, c MagicInitiateChoices) (MagicInitiateAcquisition, error) {
	if profile.Edition != ruleset.DnD2024 || (list != "cleric" && list != "wizard") ||
		(c.Ability != check.INT && c.Ability != check.WIS && c.Ability != check.CHA) || len(c.Cantrips) != 2 || c.Cantrips[0] == c.Cantrips[1] {
		return MagicInitiateAcquisition{}, fmt.Errorf("invalid starter magic initiate choice")
	}
	catalog, err := StarterSpellCatalog(profile, "srd-spells", "v3")
	if err != nil {
		return MagicInitiateAcquisition{}, err
	}
	out := MagicInitiateAcquisition{
		Selection: SpellSelection{Profile: profile, CatalogID: catalog.ID, Version: catalog.Version},
		List:      list, Ability: c.Ability, Spell: c.Spell,
	}
	for i, id := range append(slices.Clone(c.Cantrips), c.Spell) {
		def, err := catalog.lookup(id)
		level := 0
		if i == 2 {
			level = 1
		}
		if err != nil || def.Level != level || !slices.Contains(def.Classes, list) {
			return MagicInitiateAcquisition{}, fmt.Errorf("spell not in selected magic initiate list: %q", id)
		}
		out.Selection.Access = append(out.Selection.Access, SpellAccess{
			ID: "origin:magic-initiate:" + id, SpellID: id, Source: OriginSource,
			SourceID: "magic-initiate-" + list, Ability: c.Ability, AllowSlots: level > 0,
		})
	}
	return out, nil
}

// PreviewMagicInitiate uses the normal spell resolver for class slot choices,
// and includes one distinct level-one free-cast option. Exhausted options can
// remain visible; free casting never counts as spending a spell slot.
func PreviewMagicInitiate(a MagicInitiateAcquisition, classes []ClassLevel, slots []resource.Recoverable, modifier int, remaining int64, includeExhausted bool) ([]SpellView, error) {
	if remaining < 0 || remaining > 1 {
		return nil, fmt.Errorf("invalid magic initiate balance")
	}
	if len(a.Selection.Access) != 3 {
		return nil, fmt.Errorf("invalid magic initiate acquisition")
	}
	verified, err := ResolveMagicInitiate(a.Selection.Profile, a.List, MagicInitiateChoices{
		Ability: a.Ability, Cantrips: []string{a.Selection.Access[0].SpellID, a.Selection.Access[1].SpellID}, Spell: a.Spell,
	})
	if err != nil || a.Selection.CatalogID != verified.Selection.CatalogID || a.Selection.Version != verified.Selection.Version || !slices.Equal(a.Selection.Access, verified.Selection.Access) {
		return nil, fmt.Errorf("invalid magic initiate acquisition")
	}
	views, err := previewSpellList(a.Selection, classes, "", slots, map[check.Stat]int{a.Ability: modifier}, includeExhausted)
	if err != nil {
		return nil, err
	}
	if remaining > 0 || includeExhausted {
		layout, err := ResolveSlots(a.Selection.Profile, classes, "")
		if err != nil {
			return nil, err
		}
		for i := range views {
			if views[i].Definition.ID == a.Spell {
				mode := &views[i].Modes[0]
				free := spellOption(views[i].Definition, layout.CharacterLevel, PoolSpec{ID: MagicInitiatePoolID, Level: 1}, remaining, modifier)
				mode.Options = append([]SpellOption{free}, mode.Options...)
			}
		}
	}
	return views, nil
}

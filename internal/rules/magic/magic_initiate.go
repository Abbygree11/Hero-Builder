package magic

import (
	"fmt"
	"slices"
	"strings"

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
	PoolID    string
}

// ResolveMagicInitiate requires the list supplied by the actual background.
// This bounded 2024 starter origin pins srd-spells/v3; it is not a class
// level or a freely editable SpellAccess list.
func ResolveMagicInitiate(profile ruleset.Ref, list string, c MagicInitiateChoices) (MagicInitiateAcquisition, error) {
	return resolveMagicInitiate(profile, list, c, "background")
}

// ResolveFeatMagicInitiate keeps each chosen list and its daily use independent.
func ResolveFeatMagicInitiate(profile ruleset.Ref, list string, c MagicInitiateChoices) (MagicInitiateAcquisition, error) {
	return resolveMagicInitiate(profile, list, c, "feat")
}

func ResolveHumanMagicInitiate(profile ruleset.Ref, list string, c MagicInitiateChoices) (MagicInitiateAcquisition, error) {
	return resolveMagicInitiate(profile, list, c, "human")
}

const HumanMagicInitiatePrefix = "origin:human-magic-initiate-"

func magicInitiateSource(pool string) string {
	if pool == MagicInitiatePoolID {
		return "background"
	}
	if strings.HasPrefix(pool, HumanMagicInitiatePrefix) {
		return "human"
	}
	return "feat"
}

func resolveMagicInitiate(profile ruleset.Ref, list string, c MagicInitiateChoices, mode string) (MagicInitiateAcquisition, error) {
	if profile.Edition != ruleset.DnD2024 || (list != "cleric" && list != "wizard" && !(mode != "background" && list == "druid")) ||
		(c.Ability != check.INT && c.Ability != check.WIS && c.Ability != check.CHA) || len(c.Cantrips) != 2 || c.Cantrips[0] == c.Cantrips[1] {
		return MagicInitiateAcquisition{}, fmt.Errorf("invalid starter magic initiate choice")
	}
	version, pool, prefix, source := "v3", MagicInitiatePoolID, "origin:magic-initiate:", OriginSource
	if mode == "feat" {
		version, pool, prefix, source = "v4", "feat:magic-initiate-"+list, "feat:magic-initiate-"+list+":", FeatureSource
	} else if mode == "human" {
		version, pool, prefix = "v4", HumanMagicInitiatePrefix+list, HumanMagicInitiatePrefix+list+":"
	}
	catalog, err := StarterSpellCatalog(profile, "srd-spells", version)
	if err != nil {
		return MagicInitiateAcquisition{}, err
	}
	out := MagicInitiateAcquisition{
		Selection: SpellSelection{Profile: profile, CatalogID: catalog.ID, Version: catalog.Version},
		List:      list, Ability: c.Ability, Spell: c.Spell, PoolID: pool,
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
			ID: prefix + id, SpellID: id, Source: source,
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
	verified, err := resolveMagicInitiate(a.Selection.Profile, a.List, MagicInitiateChoices{
		Ability: a.Ability, Cantrips: []string{a.Selection.Access[0].SpellID, a.Selection.Access[1].SpellID}, Spell: a.Spell,
	}, magicInitiateSource(a.PoolID))
	if err != nil || a.PoolID != verified.PoolID || a.Selection.CatalogID != verified.Selection.CatalogID || a.Selection.Version != verified.Selection.Version || !slices.Equal(a.Selection.Access, verified.Selection.Access) {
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
				free := spellOption(views[i].Definition, layout.CharacterLevel, PoolSpec{ID: a.PoolID, Level: 1}, remaining, modifier)
				mode.Options = append([]SpellOption{free}, mode.Options...)
			}
		}
	}
	return views, nil
}

// MagicInitiateChange records one exchange at an actual character level.
type MagicInitiateChange struct {
	AtLevel int    `json:"atLevel"`
	From    string `json:"from"`
	To      string `json:"to"`
}

// ReplayMagicInitiate reconstructs the acquired spells without editing the
// original choice. A replacement must stay within the same list and level.
func ReplayMagicInitiate(profile ruleset.Ref, list string, initial MagicInitiateChoices, changes []MagicInitiateChange, level int) (MagicInitiateAcquisition, error) {
	if level < 1 || level > 20 {
		return MagicInitiateAcquisition{}, fmt.Errorf("invalid character level")
	}
	c := initial
	c.Cantrips = slices.Clone(initial.Cantrips)
	out, err := ResolveMagicInitiate(profile, list, c)
	if err != nil {
		return MagicInitiateAcquisition{}, err
	}
	previous := 1
	for _, change := range changes {
		if change.AtLevel <= previous || change.AtLevel > level || change.From == change.To {
			return MagicInitiateAcquisition{}, fmt.Errorf("invalid magic initiate change history")
		}
		if change.From == c.Spell {
			c.Spell = change.To
		} else if i := slices.Index(c.Cantrips, change.From); i >= 0 {
			c.Cantrips[i] = change.To
		} else {
			return MagicInitiateAcquisition{}, fmt.Errorf("magic initiate spell not acquired")
		}
		out, err = ResolveMagicInitiate(profile, list, c)
		if err != nil {
			return MagicInitiateAcquisition{}, err
		}
		previous = change.AtLevel
	}
	return out, nil
}

// MagicInitiateExchange identifies an already acquired source, not a spell slot.
type MagicInitiateExchange struct {
	PoolID string `json:"poolId"`
	From   string `json:"from"`
	To     string `json:"to"`
}

func ExchangeMagicInitiate(a MagicInitiateAcquisition, from, to string) (MagicInitiateAcquisition, error) {
	if from == to || len(a.Selection.Access) != 3 {
		return MagicInitiateAcquisition{}, fmt.Errorf("invalid magic initiate exchange")
	}
	c := MagicInitiateChoices{Ability: a.Ability, Cantrips: []string{a.Selection.Access[0].SpellID, a.Selection.Access[1].SpellID}, Spell: a.Spell}
	if from == c.Spell {
		c.Spell = to
	} else if i := slices.Index(c.Cantrips, from); i >= 0 {
		c.Cantrips[i] = to
	} else {
		return MagicInitiateAcquisition{}, fmt.Errorf("spell not acquired through this feat")
	}
	return resolveMagicInitiate(a.Selection.Profile, a.List, c, magicInitiateSource(a.PoolID))
}

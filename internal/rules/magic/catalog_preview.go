package magic

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type SourceKind string

const (
	ClassSource   SourceKind = "class"
	FeatureSource SourceKind = "feature"
	ItemSource    SourceKind = "item"
	OriginSource  SourceKind = "origin"
)

// SpellAccess is a trusted acquisition, not an arbitrary client selection.
// For class access, SourceID is the class ID and ability/slot permission are
// derived. Other sources must explicitly resolve their ability and permission.
type SpellAccess struct {
	ID         string
	SpellID    string
	Source     SourceKind
	SourceID   string
	Ability    check.Stat
	AllowSlots bool
}

type SpellSelection struct {
	Profile   ruleset.Ref
	CatalogID string
	Version   string
	Access    []SpellAccess
}

type Formula struct {
	Kind    EffectKind
	Type    string
	Count   int
	Sides   int
	Flat    int
	RuleRef string
}

type SpellOption struct {
	PoolID    string
	Level     int
	Remaining int64
	Effects   []Formula
}

type SpellMode struct {
	AccessID    string
	Source      SourceKind
	SourceID    string
	Ability     check.Stat
	AttackBonus *int
	SaveDC      *int
	Options     []SpellOption
}

type SpellView struct {
	Definition SpellDefinition
	Modes      []SpellMode
}

func resolveAccess(layout Layout, def SpellDefinition, a SpellAccess) (check.Stat, error) {
	switch a.Source {
	case ClassSource:
		if a.Ability != "" || a.AllowSlots || !slices.Contains(def.Classes, a.SourceID) {
			return "", fmt.Errorf("invalid class spell access")
		}
		for _, class := range layout.Classes {
			if class.ClassID == a.SourceID && class.MaxSpellLevel >= def.Level {
				return class.Ability, nil
			}
		}
	case FeatureSource, ItemSource, OriginSource:
		// This subset supports trusted slot-compatible grants and at-will
		// cantrips only. Free leveled casts and item charges are not inferred.
		if a.Ability != check.INT && a.Ability != check.WIS && a.Ability != check.CHA {
			return "", fmt.Errorf("unsupported spellcasting ability")
		}
		if (def.Level > 0) == a.AllowSlots {
			return a.Ability, nil
		}
	}
	return "", fmt.Errorf("unsupported or unavailable spell access")
}

func spellOption(def SpellDefinition, charLevel int, pool PoolSpec, remaining int64, modifier int) SpellOption {
	out := SpellOption{PoolID: pool.ID, Level: pool.Level, Remaining: remaining}
	for _, e := range def.Effects {
		flat := e.Flat
		if e.AddAbility {
			flat += modifier
		}
		out.Effects = append(out.Effects, Formula{
			Kind: e.Kind, Type: e.Type, Count: e.Dice.resolve(def.Level, pool.Level, charLevel), Sides: e.Sides, Flat: flat, RuleRef: e.RuleRef,
		})
	}
	return out
}

// PreviewSpellList resolves a pinned built-in catalog and groups the trusted
// acquired spells by definition, keeping source-specific modes separate.
// Modifiers are already resolved ability modifiers; other attack/DC bonuses
// and actual eligibility/target checks belong to later action integration.
func PreviewSpellList(selection SpellSelection, classes []ClassLevel, rounding RoundingPolicy, pools []resource.Recoverable, modifiers map[check.Stat]int) ([]SpellView, error) {
	return previewSpellList(selection, classes, rounding, pools, modifiers, false)
}

// PreviewSpellListAllSlots retains compatible exhausted pools for display.
// SpendCatalogCast still accepts only available options.
func PreviewSpellListAllSlots(selection SpellSelection, classes []ClassLevel, rounding RoundingPolicy, pools []resource.Recoverable, modifiers map[check.Stat]int) ([]SpellView, error) {
	return previewSpellList(selection, classes, rounding, pools, modifiers, true)
}

func previewSpellList(selection SpellSelection, classes []ClassLevel, rounding RoundingPolicy, pools []resource.Recoverable, modifiers map[check.Stat]int, includeExhausted bool) ([]SpellView, error) {
	catalog, err := StarterSpellCatalog(selection.Profile, selection.CatalogID, selection.Version)
	if err != nil {
		return nil, err
	}
	layout, err := ResolveSlots(selection.Profile, classes, rounding)
	if err != nil {
		return nil, err
	}
	layout, err = layoutWithCreatedSlots(layout, classes, pools)
	if err != nil {
		return nil, err
	}
	states, err := validatePools(layout, pools)
	if err != nil {
		return nil, err
	}
	if len(selection.Access) > 1000 {
		return nil, fmt.Errorf("too many spell grants")
	}
	out := make([]SpellView, 0)
	index := map[string]int{}
	seen := map[string]bool{}
	sources := map[[3]string]bool{}
	for _, a := range selection.Access {
		key := [3]string{a.SpellID, string(a.Source), a.SourceID}
		if !validID(a.ID) || !validID(a.SourceID) || seen[a.ID] || sources[key] {
			return nil, fmt.Errorf("invalid or duplicate spell access")
		}
		seen[a.ID], sources[key] = true, true
		def, err := catalog.lookup(a.SpellID)
		if err != nil {
			return nil, err
		}
		ability, err := resolveAccess(layout, def, a)
		if err != nil {
			return nil, err
		}
		modifier, ok := modifiers[ability]
		if !ok || modifier < -1000000 || modifier > 1000000 {
			return nil, fmt.Errorf("missing or invalid spellcasting modifier")
		}
		mode := SpellMode{AccessID: a.ID, Source: a.Source, SourceID: a.SourceID, Ability: ability}
		pb := 2 + (layout.CharacterLevel-1)/4
		if def.Attack {
			v := pb + modifier
			mode.AttackBonus = &v
		}
		if def.Save != "" {
			v := 8 + pb + modifier
			mode.SaveDC = &v
		}
		if def.Level == 0 {
			mode.Options = []SpellOption{spellOption(def, layout.CharacterLevel, PoolSpec{}, 0, modifier)}
		} else {
			for _, p := range layout.Pools {
				if p.Level >= def.Level && (includeExhausted || states[p.ID].Remaining > 0) {
					mode.Options = append(mode.Options, spellOption(def, layout.CharacterLevel, p, states[p.ID].Remaining, modifier))
				}
			}
		}
		i, exists := index[def.ID]
		if !exists {
			i = len(out)
			index[def.ID] = i
			out = append(out, SpellView{Definition: def})
		}
		out[i].Modes = append(out[i].Modes, mode)
	}
	slices.SortFunc(out, func(a, b SpellView) int {
		if order := cmp.Compare(a.Definition.Level, b.Definition.Level); order != 0 {
			return order
		}
		return cmp.Compare(a.Definition.ID, b.Definition.ID)
	})
	for i := range out {
		slices.SortFunc(out[i].Modes, func(a, b SpellMode) int { return cmp.Compare(a.AccessID, b.AccessID) })
	}
	return out, nil
}

// SpendCatalogCast revalidates the selected source and pool, checks the
// edition-specific turn restriction using catalog timing, then spends one
// slot (or none for a cantrip). Caller still validates components, actual
// action budgets, reactions, acquisition and target eligibility.
func SpendCatalogCast(selection SpellSelection, classes []ClassLevel, rounding RoundingPolicy, pools []resource.Recoverable, modifiers map[check.Stat]int, accessID, poolID string, history []TurnCast, quickened ...bool) ([]resource.Recoverable, SpellOption, TurnCast, error) {
	views, err := PreviewSpellList(selection, classes, rounding, pools, modifiers)
	if err != nil {
		return nil, SpellOption{}, TurnCast{}, err
	}
	for _, v := range views {
		for _, mode := range v.Modes {
			if mode.AccessID != accessID {
				continue
			}
			for _, option := range mode.Options {
				if option.PoolID != poolID {
					continue
				}
				event := TurnCast{Timing: v.Definition.Timing, BaseLevel: v.Definition.Level, UsesSlot: poolID != ""}
				event, err = WithQuickenedTiming(event, len(quickened) > 0 && quickened[0])
				if err != nil {
					return nil, SpellOption{}, TurnCast{}, err
				}
				if err := CheckTurnCasting(selection.Profile, history, event); err != nil {
					return nil, SpellOption{}, TurnCast{}, err
				}
				next := slices.Clone(pools)
				for i := range next {
					next[i].Rules = slices.Clone(next[i].Rules)
					if poolID != "" && next[i].Pool.Definition.ID == poolID {
						next[i].Pool.State, err = next[i].Pool.State.Spend(1)
						if err != nil {
							return nil, SpellOption{}, TurnCast{}, err
						}
					}
				}
				return next, option, event, nil
			}
		}
	}
	return nil, SpellOption{}, TurnCast{}, fmt.Errorf("spell mode or pool unavailable")
}

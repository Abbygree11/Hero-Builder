package action

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Cast uses timing from the pinned catalog, not a user-selected cheaper cost.
// Eligibility and reaction confirmation come from a trusted caller. This
// operation returns the formula preview, not applied effects on a target.
func Cast(s State, selection magic.SpellSelection, classes []magic.ClassLevel, rounding magic.RoundingPolicy, pools []resource.Recoverable, modifiers map[check.Stat]int, accessID, poolID string, eligible, reactionConfirmed bool, quickened ...bool) (State, []resource.Recoverable, magic.SpellOption, error) {
	if err := s.Validate(); err != nil {
		return State{}, nil, magic.SpellOption{}, err
	}
	if s.Profile != selection.Profile {
		return State{}, nil, magic.SpellOption{}, fmt.Errorf("spell profile differs from turn profile")
	}
	balances, option, event, err := magic.SpendCatalogCast(selection, classes, rounding, pools, modifiers, accessID, poolID, s.Casts, quickened...)
	if err != nil {
		return State{}, nil, magic.SpellOption{}, err
	}
	next, err := castBudget(s, event, eligible, reactionConfirmed)
	if err != nil {
		return State{}, nil, magic.SpellOption{}, err
	}
	return next, balances, option, nil
}

func spellCost(t magic.Timing) (Cost, error) {
	switch t {
	case magic.Action:
		return Main, nil
	case magic.Bonus:
		return Bonus, nil
	case magic.Reaction:
		return Reaction, nil
	default:
		return "", fmt.Errorf("unsupported spell timing")
	}
}

func castBudget(s State, event magic.TurnCast, eligible, reactionConfirmed bool) (State, error) {
	if event.Timing == magic.Other && s.Mode == Untracked && eligible {
		return s, nil
	}
	cost, err := spellCost(event.Timing)
	if err != nil {
		return State{}, err
	}
	if cost == Main && s.Mode == Tracked && !s.MainAvailable && s.Profile.Edition == ruleset.DnD2024 {
		return State{}, BlockMain // Action Surge cannot fund the Magic action in 2024.
	}
	next, err := spendBudget(s, Use{Cost: cost, Eligible: eligible, ReactionConfirmed: reactionConfirmed})
	if err != nil {
		return State{}, err
	}
	if next.Mode == Tracked {
		if len(next.Casts) >= 100 {
			return State{}, BlockLedgerLimit
		}
		if err := magic.CheckTurnCasting(s.Profile, s.Casts, event); err != nil {
			return State{}, BlockSpellLimit
		}
		next.Casts = append(next.Casts, event)
	}
	if err := next.Validate(); err != nil {
		return State{}, err
	}
	return next, nil
}

// CastMagicInitiate resolves a trusted origin acquisition and returns all
// independent session pools. The free option spends an origin resource,
// never a spell slot, but still records casting time and the actual action.
func CastMagicInitiate(s State, acquisition magic.MagicInitiateAcquisition, classes []magic.ClassLevel, pools []resource.Recoverable, modifier int, accessID, poolID string, eligible, reactionConfirmed bool, quickened ...bool) (State, []resource.Recoverable, magic.SpellOption, error) {
	if err := s.Validate(); err != nil {
		return State{}, nil, magic.SpellOption{}, err
	}
	if s.Profile != acquisition.Selection.Profile {
		return State{}, nil, magic.SpellOption{}, fmt.Errorf("magic initiate profile mismatch")
	}
	var slots []resource.Recoverable
	remaining := int64(-1)
	seen := map[string]bool{}
	for _, p := range pools {
		if err := p.Pool.Validate(); err != nil {
			return State{}, nil, magic.SpellOption{}, err
		}
		id := p.Pool.Definition.ID
		if seen[id] {
			return State{}, nil, magic.SpellOption{}, fmt.Errorf("duplicate resource pool")
		}
		seen[id] = true
		if p.Pool.Definition.Kind == resource.SpellSlot || p.Pool.Definition.Kind == resource.PactSlot {
			slots = append(slots, p)
		}
		if id == magic.MagicInitiatePoolID {
			if p.Pool.Definition.Kind != resource.Custom || p.Pool.State.Capacity != 1 {
				return State{}, nil, magic.SpellOption{}, fmt.Errorf("invalid magic initiate pool")
			}
			remaining = p.Pool.State.Remaining
		}
	}
	views, err := magic.PreviewMagicInitiate(acquisition, classes, slots, modifier, remaining, false)
	if err != nil {
		return State{}, nil, magic.SpellOption{}, err
	}
	for _, view := range views {
		for _, mode := range view.Modes {
			if mode.AccessID != accessID {
				continue
			}
			for _, option := range mode.Options {
				if option.PoolID != poolID {
					continue
				}
				event := magic.TurnCast{Timing: view.Definition.Timing, BaseLevel: view.Definition.Level, UsesSlot: poolID != "" && poolID != magic.MagicInitiatePoolID}
				event, err = magic.WithQuickenedTiming(event, len(quickened) > 0 && quickened[0])
				if err != nil {
					return State{}, nil, magic.SpellOption{}, err
				}
				next, err := castBudget(s, event, eligible, reactionConfirmed)
				if err != nil {
					return State{}, nil, magic.SpellOption{}, err
				}
				balances := slices.Clone(pools)
				for i := range balances {
					balances[i].Rules = slices.Clone(balances[i].Rules)
					if poolID != "" && balances[i].Pool.Definition.ID == poolID {
						balances[i].Pool.State, err = balances[i].Pool.State.Spend(1)
						if err != nil {
							return State{}, nil, magic.SpellOption{}, err
						}
					}
				}
				return next, balances, option, nil
			}
		}
	}
	return State{}, nil, magic.SpellOption{}, fmt.Errorf("magic initiate mode or pool unavailable")
}

// CastItemSpell spends the ordinary casting-time budget and records a cast
// without expending a spell slot. The caller owns the item and any check.
func CastItemSpell(s State, timing magic.Timing, level int, reactionConfirmed bool) (State, error) {
	return castBudget(s, magic.TurnCast{Timing: timing, BaseLevel: level}, true, reactionConfirmed)
}

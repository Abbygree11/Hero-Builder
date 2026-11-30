package action

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

// Cast uses timing from the pinned catalog, not a user-selected cheaper cost.
// Eligibility and reaction confirmation come from a trusted caller. This
// operation returns the formula preview, not applied effects on a target.
func Cast(s State, selection magic.SpellSelection, classes []magic.ClassLevel, rounding magic.RoundingPolicy, pools []resource.Recoverable, modifiers map[check.Stat]int, accessID, poolID string, eligible, reactionConfirmed bool) (State, []resource.Recoverable, magic.SpellOption, error) {
	if err := s.Validate(); err != nil {
		return State{}, nil, magic.SpellOption{}, err
	}
	if s.Profile != selection.Profile {
		return State{}, nil, magic.SpellOption{}, fmt.Errorf("spell profile differs from turn profile")
	}
	balances, option, event, err := magic.SpendCatalogCast(selection, classes, rounding, pools, modifiers, accessID, poolID, s.Casts)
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
	cost, err := spellCost(event.Timing)
	if err != nil {
		return State{}, err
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

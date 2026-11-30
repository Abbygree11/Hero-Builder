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
	var cost Cost
	switch event.Timing {
	case magic.Action:
		cost = Main
	case magic.Bonus:
		cost = Bonus
	case magic.Reaction:
		cost = Reaction
	default:
		return State{}, nil, magic.SpellOption{}, fmt.Errorf("unsupported spell timing")
	}
	next, err := spendBudget(s, Use{Cost: cost, Eligible: eligible, ReactionConfirmed: reactionConfirmed})
	if err != nil {
		return State{}, nil, magic.SpellOption{}, err
	}
	if next.Mode == Tracked {
		next.Casts = append(next.Casts, event)
	}
	if err := next.Validate(); err != nil {
		return State{}, nil, magic.SpellOption{}, err
	}
	return next, balances, option, nil
}

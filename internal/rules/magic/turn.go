package magic

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type Timing string

const (
	Action   Timing = "action"
	Bonus    Timing = "bonus"
	Reaction Timing = "reaction"
	Other    Timing = "other"
)

// TurnCast records the actual resolved casting time and whether casting
// consumed a spell slot. This is not a record of every action or resource use.
type TurnCast struct {
	Timing    Timing
	BaseLevel int
	UsesSlot  bool
	Quickened bool `json:"Quickened,omitempty"`
}

// CheckTurnCasting applies only edition-specific casting restrictions to
// spells cast by this character during one actual turn (not a round).
// The caller resolves timing, action budgets, eligibility and exceptions.
func CheckTurnCasting(profile ruleset.Ref, history []TurnCast, candidate TurnCast) error {
	if _, err := ruleset.Resolve(profile); err != nil {
		return err
	}
	if profile.Edition != ruleset.DnD2014 && profile.Edition != ruleset.DnD2024 {
		return ruleset.ErrUnavailable
	}
	if len(history) > 100 {
		return fmt.Errorf("too many casts in one turn")
	}
	bonus, slots, other := 0, 0, 0
	quickened, leveled := 0, 0
	add := func(c TurnCast) error {
		switch c.Timing {
		case Action, Bonus, Reaction, Other:
		default:
			return fmt.Errorf("invalid casting time")
		}
		if c.BaseLevel < 0 || c.BaseLevel > 9 || c.BaseLevel == 0 && c.UsesSlot {
			return fmt.Errorf("invalid cast record")
		}
		if c.Quickened {
			if c.Timing != Bonus {
				return fmt.Errorf("invalid quickened timing")
			}
			quickened++
		} else if c.BaseLevel > 0 {
			leveled++
		}
		if c.UsesSlot {
			slots++
		}
		if c.Timing == Bonus {
			bonus++
		} else if c.Timing != Action || c.BaseLevel != 0 {
			other++
		}
		return nil
	}
	for _, c := range history {
		if err := add(c); err != nil {
			return err
		}
	}
	if err := add(candidate); err != nil {
		return err
	}
	if profile.Edition == ruleset.DnD2014 && (bonus > 1 || bonus == 1 && other > 0) {
		return fmt.Errorf("2014 bonus action spell restricts other casts")
	}
	if profile.Edition == ruleset.DnD2024 && quickened > 0 && (quickened > 1 || leveled > 0) {
		return fmt.Errorf("quickened spell restricts other leveled casts")
	}
	if profile.Edition == ruleset.DnD2024 && slots > 1 {
		return fmt.Errorf("2024 spell slot limit per turn")
	}
	return nil
}

// SpendCastOnTurn checks the casting restriction before spending a slot.
// Slot use is derived from the selected pool, not supplied by the caller.
// The returned record is for a trusted turn ledger; no persistence is performed.
func SpendCastOnTurn(profile ruleset.Ref, classes []ClassLevel, rounding RoundingPolicy, grant Grant, pools []resource.Recoverable, poolID string, timing Timing, history []TurnCast) ([]resource.Recoverable, Option, TurnCast, error) {
	event := TurnCast{Timing: timing, BaseLevel: grant.BaseLevel, UsesSlot: poolID != ""}
	if err := CheckTurnCasting(profile, history, event); err != nil {
		return nil, Option{}, TurnCast{}, err
	}
	next, option, err := SpendCast(profile, classes, rounding, grant, pools, poolID)
	if err != nil {
		return nil, Option{}, TurnCast{}, err
	}
	return next, option, event, nil
}

// WithQuickenedTiming applies an already validated metamagic choice.
func WithQuickenedTiming(event TurnCast, quickened bool) (TurnCast, error) {
	if !quickened {
		return event, nil
	}
	if event.Timing != Action {
		return TurnCast{}, fmt.Errorf("quickened spell requires action timing")
	}
	event.Timing, event.Quickened = Bonus, true
	return event, nil
}

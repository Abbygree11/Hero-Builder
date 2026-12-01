package action

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

// Block is a stable machine-readable reason for an otherwise valid use
// being unavailable. Invalid state and definitions remain ordinary errors.
type Block string

const (
	BlockIneligible      Block = "ineligible"
	BlockReactionTrigger Block = "reaction_trigger"
	BlockTracking        Block = "tracking_required"
	BlockNoTurn          Block = "no_active_turn"
	BlockMain            Block = "main_unavailable"
	BlockBonus           Block = "bonus_unavailable"
	BlockReaction        Block = "reaction_unavailable"
	BlockAttack          Block = "attack_part_unavailable"
	BlockMovement        Block = "movement_unavailable"
	BlockResource        Block = "resource_unavailable"
	BlockNoSlot          Block = "spell_slot_unavailable"
	BlockSpellLimit      Block = "spell_turn_limit"
	BlockLedgerLimit     Block = "turn_ledger_limit"
	BlockUnspecified     Block = "unspecified_action_cost"
	BlockLoading         Block = "loading_already_used"
	BlockLightExtra      Block = "light_extra_unavailable"
	BlockAmmunition      Block = "ammunition_unavailable"
)

func (b Block) Error() string { return string(b) }

type Availability struct {
	Available bool
	Reason    Block
}

func availability(err error) (Availability, error) {
	if err == nil {
		return Availability{Available: true}, nil
	}
	if b, ok := err.(Block); ok {
		return Availability{Reason: b}, nil
	}
	return Availability{}, err
}

// PreviewUse runs the same pure transition as Apply, without returning or
// retaining its candidate balances. It never mutates the source.
func PreviewUse(s State, pools []resource.Recoverable, u Use) (Availability, error) {
	_, _, err := Apply(s, pools, u)
	return availability(err)
}

// Gate is the trusted result of contextual eligibility and reaction triggers.
// An omitted gate is not an implicit authorization.
type Gate struct {
	Eligible          bool
	ReactionConfirmed bool
}

type SpellChoice struct {
	Option       *magic.SpellOption
	Availability Availability
}

type SpellModeView struct {
	AccessID    string
	Source      magic.SourceKind
	SourceID    string
	Ability     check.Stat
	AttackBonus *int
	SaveDC      *int
	Choices     []SpellChoice
}

type SpellActionView struct {
	Definition magic.SpellDefinition
	Cost       Cost
	Modes      []SpellModeView
}

// PreviewSpells retains every acquired spell and compatible slot, even
// exhausted ones. A mode with no compatible pool has a blocked nil choice.
// Gates are keyed by access ID and supplied by the same trusted context as Cast.
func PreviewSpells(s State, selection magic.SpellSelection, classes []magic.ClassLevel, rounding magic.RoundingPolicy, pools []resource.Recoverable, modifiers map[check.Stat]int, gates map[string]Gate) ([]SpellActionView, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	if s.Profile != selection.Profile {
		return nil, fmt.Errorf("spell profile differs from turn profile")
	}
	for id := range gates {
		if !slices.ContainsFunc(selection.Access, func(a magic.SpellAccess) bool { return a.ID == id }) {
			return nil, fmt.Errorf("unknown spell eligibility gate")
		}
	}
	views, err := magic.PreviewSpellListAllSlots(selection, classes, rounding, pools, modifiers)
	if err != nil {
		return nil, err
	}
	out := make([]SpellActionView, 0, len(views))
	for _, v := range views {
		cost, err := spellCost(v.Definition.Timing)
		if err != nil {
			return nil, err
		}
		row := SpellActionView{Definition: v.Definition, Cost: cost}
		for _, mode := range v.Modes {
			m := SpellModeView{
				AccessID: mode.AccessID, Source: mode.Source, SourceID: mode.SourceID,
				Ability: mode.Ability, AttackBonus: mode.AttackBonus, SaveDC: mode.SaveDC,
			}
			g := gates[mode.AccessID]
			if cost != Reaction && g.ReactionConfirmed {
				return nil, fmt.Errorf("unexpected reaction confirmation")
			}
			for _, o := range mode.Options {
				var a Availability
				if o.PoolID != "" && o.Remaining == 0 {
					a.Reason = BlockNoSlot
				} else {
					event := magic.TurnCast{Timing: v.Definition.Timing, BaseLevel: v.Definition.Level, UsesSlot: o.PoolID != ""}
					_, err := castBudget(s, event, g.Eligible, g.ReactionConfirmed)
					a, err = availability(err)
					if err != nil {
						return nil, err
					}
				}
				option := o
				m.Choices = append(m.Choices, SpellChoice{Option: &option, Availability: a})
			}
			if len(m.Choices) == 0 {
				m.Choices = []SpellChoice{{Availability: Availability{Reason: BlockNoSlot}}}
			}
			row.Modes = append(row.Modes, m)
		}
		out = append(out, row)
	}
	return out, nil
}

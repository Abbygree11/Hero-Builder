// Package action implements a pure action budget for an individual character.
// It is not a combat scheduler or an authorization layer.
package action

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type Mode string

const (
	Tracked   Mode = "tracked"
	Untracked Mode = "untracked"
)

type Cost string

const (
	Main        Cost = "action"
	Bonus       Cost = "bonus"
	Reaction    Cost = "reaction"
	BeginAttack Cost = "attack_action"
	AttackPart  Cost = "attack_part"
	Move        Cost = "movement"
	Free        Cost = "free"
)

// Allowance is an already resolved, trusted own-turn budget.
// AttacksPerAction is not a sum of all Extra Attack grants.
type Allowance struct {
	AttacksPerAction int
	Movement         int
}

type State struct {
	Profile           ruleset.Ref
	Mode              Mode
	Actor             string
	TurnOwner         string
	Sequence          int64
	MainAvailable     bool
	BonusAvailable    bool
	ReactionAvailable bool
	MovementRemaining int
	AttacksPerAction  int
	AttacksRemaining  int
	Casts             []magic.TurnCast
	WeaponAttacks     []WeaponAttackRecord

	BetweenTurns            bool `json:"BetweenTurns,omitempty"`
	SurgeGranted            bool `json:"SurgeGranted,omitempty"`
	SurgeAvailable          bool `json:"SurgeAvailable,omitempty"`
	AttackActionsStarted    int  `json:"AttackActionsStarted,omitempty"`
	FlurryRemaining         int  `json:"FlurryRemaining,omitempty"`
	SneakAttackUsed         bool `json:"SneakAttackUsed,omitempty"`
	ReactionWeaponAttack    bool `json:"ReactionWeaponAttack,omitempty"`
	WildResurgenceUsed      bool `json:"WildResurgenceUsed,omitempty"`
	FreeMetamagicUsed       bool `json:"FreeMetamagicUsed,omitempty"`
	StunningStrikeUsed      bool `json:"StunningStrikeUsed,omitempty"`
	MonkStepUsed            bool `json:"MonkStepUsed,omitempty"`
	MonkSuperiorDefenseUsed bool `json:"MonkSuperiorDefenseUsed,omitempty"`
	MonkOpenHandReady       bool `json:"MonkOpenHandReady,omitempty"`
	MonkPalmReady           bool `json:"MonkPalmReady,omitempty"`
	MonkMartialAttackUsed   bool `json:"MonkMartialAttackUsed,omitempty"`
}

func validID(s string) bool {
	return s != "" && strings.TrimSpace(s) == s && len(s) <= 256
}

func validProfile(p ruleset.Ref) error {
	if _, err := ruleset.Resolve(p); err != nil {
		return err
	}
	if p.Edition != ruleset.DnD2014 && p.Edition != ruleset.DnD2024 {
		return ruleset.ErrUnavailable
	}
	return nil
}

// NewState starts a separate encounter ledger, or an explicitly untracked
// activity. Only the trusted encounter controller may start/reset the ledger.
func NewState(profile ruleset.Ref, mode Mode, actor string) (State, error) {
	s := State{Profile: profile, Mode: mode, Actor: actor}
	if mode == Tracked {
		s.ReactionAvailable = true
	}
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	return s, nil
}

func (s State) Validate() error {
	if err := validProfile(s.Profile); err != nil {
		return err
	}
	if !validID(s.Actor) || s.Sequence < 0 || s.MovementRemaining < 0 || s.MovementRemaining > 1000000 ||
		s.AttacksPerAction < 0 || s.AttacksPerAction > 100 || s.AttacksRemaining < 0 || s.AttacksRemaining > s.AttacksPerAction || len(s.Casts) > 100 {
		return fmt.Errorf("invalid action state")
	}
	spentMain := 0
	if s.Mode == Tracked && s.TurnOwner == s.Actor && !s.MainAvailable {
		spentMain++
	}
	if s.SurgeGranted && !s.SurgeAvailable {
		spentMain++
	}
	if s.SurgeAvailable && !s.SurgeGranted || s.SurgeGranted && (s.Mode != Tracked || s.TurnOwner != s.Actor || s.Sequence == 0) ||
		s.SurgeGranted && !s.SurgeAvailable && s.MainAvailable || s.AttackActionsStarted < 0 || s.AttackActionsStarted > spentMain ||
		s.AttackActionsStarted == 0 && s.AttacksRemaining != 0 {
		return fmt.Errorf("invalid additional action or attack budget")
	}
	if s.FlurryRemaining < 0 || s.FlurryRemaining > 3 || s.FlurryRemaining > 0 && s.Mode == Tracked && (s.Sequence == 0 || s.TurnOwner != s.Actor || s.BonusAvailable) {
		return fmt.Errorf("invalid flurry budget")
	}
	if s.ReactionWeaponAttack && (s.Mode != Tracked || s.Sequence == 0 || s.ReactionAvailable) {
		return fmt.Errorf("invalid reaction weapon attack")
	}
	if s.SneakAttackUsed && (s.Mode != Tracked || s.Sequence == 0 || len(s.WeaponAttacks) == 0 && !s.ReactionWeaponAttack) {
		return fmt.Errorf("invalid sneak attack usage")
	}
	if s.FreeMetamagicUsed && (s.Profile.Edition != ruleset.DnD2024 || s.Mode != Tracked || s.Sequence == 0 || s.TurnOwner != s.Actor || len(s.Casts) == 0) {
		return fmt.Errorf("invalid free metamagic usage")
	}
	if s.WildResurgenceUsed && (s.Profile.Edition != ruleset.DnD2024 || s.Mode != Tracked || s.Sequence == 0 || s.TurnOwner != s.Actor) {
		return fmt.Errorf("invalid wild resurgence usage")
	}
	if s.StunningStrikeUsed && (s.Profile.Edition != ruleset.DnD2024 || s.Mode != Tracked || s.Sequence == 0 || s.TurnOwner == "") {
		return fmt.Errorf("invalid stunning strike usage")
	}
	if (s.MonkStepUsed || s.MonkSuperiorDefenseUsed) && (s.Profile.Edition != ruleset.DnD2024 || s.Mode != Tracked || s.Sequence == 0 || s.TurnOwner != s.Actor) {
		return fmt.Errorf("invalid monk turn feature usage")
	}
	if s.MonkPalmReady && s.Mode != Tracked || (s.MonkOpenHandReady || s.MonkPalmReady) && s.Mode == Tracked && (s.Sequence == 0 || s.TurnOwner != s.Actor) {
		return fmt.Errorf("invalid Open Hand hit state")
	}
	if s.MonkMartialAttackUsed && (s.Profile.Edition != ruleset.DnD2014 || s.Mode != Tracked || s.TurnOwner != s.Actor || s.AttackActionsStarted == 0) {
		return fmt.Errorf("invalid Martial Arts attack trigger")
	}
	if s.MonkStepUsed && s.BonusAvailable {
		return fmt.Errorf("invalid Step of the Wind usage")
	}
	if s.BetweenTurns && (s.Mode != Tracked || s.Sequence == 0 || s.TurnOwner != "") {
		return fmt.Errorf("invalid personal between-turn state")
	}
	switch s.Mode {
	case Untracked:
		if s.Sequence != 0 || s.TurnOwner != "" || s.MainAvailable || s.BonusAvailable || s.ReactionAvailable ||
			s.MovementRemaining != 0 || s.AttacksPerAction != 0 || s.AttacksRemaining != 0 || len(s.Casts) != 0 {
			return fmt.Errorf("untracked state contains turn budget")
		}
	case Tracked:
		if s.Sequence == 0 {
			if s.TurnOwner != "" || !s.ReactionAvailable || len(s.Casts) != 0 {
				return fmt.Errorf("invalid initial encounter")
			}
		} else if !s.BetweenTurns && !validID(s.TurnOwner) {
			return fmt.Errorf("invalid turn owner")
		}
		if s.TurnOwner != s.Actor {
			if s.MainAvailable || s.BonusAvailable || s.MovementRemaining != 0 || s.AttacksPerAction != 0 || s.AttacksRemaining != 0 {
				return fmt.Errorf("own-turn budget outside own turn")
			}
			for _, c := range s.Casts {
				if c.Timing != magic.Reaction {
					return fmt.Errorf("nonreaction cast outside own turn")
				}
			}
		} else if s.AttacksPerAction < 1 || s.MainAvailable && s.AttacksRemaining > 0 {
			return fmt.Errorf("invalid attack action budget")
		}
		castCosts := map[magic.Timing]int{}
		for _, cast := range s.Casts {
			castCosts[cast.Timing]++
			if cast.Timing != magic.Action && castCosts[cast.Timing] > 1 {
				return fmt.Errorf("duplicate cast budget")
			}
			switch cast.Timing {
			case magic.Action:
				if s.MainAvailable || castCosts[magic.Action]+s.AttackActionsStarted > spentMain || s.Profile.Edition == ruleset.DnD2024 && castCosts[magic.Action] > 1 {
					return fmt.Errorf("cast history conflicts with main budget")
				}
			case magic.Bonus:
				if s.BonusAvailable {
					return fmt.Errorf("cast history conflicts with bonus budget")
				}
			case magic.Reaction:
				if s.ReactionAvailable {
					return fmt.Errorf("cast history conflicts with reaction budget")
				}
			default:
				return fmt.Errorf("unsupported cast timing in ledger")
			}
		}
		if len(s.Casts) > 0 {
			last := len(s.Casts) - 1
			if err := magic.CheckTurnCasting(s.Profile, s.Casts[:last], s.Casts[last]); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unknown tracking mode")
	}
	return validateWeaponHistory(s)
}

// StartTurn advances exactly one actual creature turn. Reaction refreshes
// only at the start of this character's own turn. An unfinished Attack action
// expires with the previous turn.
func StartTurn(s State, sequence int64, owner string, a Allowance) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	if s.Mode != Tracked || s.Sequence == math.MaxInt64 || sequence != s.Sequence+1 || !validID(owner) {
		return State{}, fmt.Errorf("invalid turn transition")
	}
	next := State{Profile: s.Profile, Mode: s.Mode, Actor: s.Actor, TurnOwner: owner, Sequence: sequence, ReactionAvailable: s.ReactionAvailable}
	if owner == s.Actor {
		next.MainAvailable = true
		next.BonusAvailable = true
		next.ReactionAvailable = true
		next.AttacksPerAction = a.AttacksPerAction
		next.MovementRemaining = a.Movement
	} else if a != (Allowance{}) {
		return State{}, fmt.Errorf("unexpected own-turn allowance")
	}
	if err := next.Validate(); err != nil {
		return State{}, err
	}
	return next, nil
}

// EndOwnTurn closes only the actor's current turn. No other creature is
// introduced and no time elapses implicitly. A reaction remains available
// if it has not already been spent; StartTurn refreshes it next own turn.
func EndOwnTurn(s State) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	if s.Mode != Tracked || s.Sequence == 0 || s.TurnOwner != s.Actor {
		return State{}, BlockNoTurn
	}
	next := State{
		Profile: s.Profile, Mode: s.Mode, Actor: s.Actor, Sequence: s.Sequence,
		ReactionAvailable: s.ReactionAvailable, BetweenTurns: true,
	}
	if err := next.Validate(); err != nil {
		return State{}, err
	}
	return next, nil
}

// MainAvailable describes the ordinary action. A granted extra action is
// independent and may be spent after the current Attack action is resolved.
func (s State) CanBeginMain() bool {
	return s.MainAvailable || s.SurgeAvailable && s.AttacksRemaining == 0
}

func GrantActionSurge(s State) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	if s.Mode != Tracked || s.Sequence == 0 || s.TurnOwner != s.Actor || s.SurgeGranted {
		return State{}, BlockIneligible
	}
	s.SurgeGranted, s.SurgeAvailable = true, true
	return s, s.Validate()
}

// Flurry's bonus action and class resource are paid once by the caller.
// The independent strikes never grant an ordinary action or Light extra.
func GrantFlurry(s State, count int) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	if s.Mode == Tracked && (s.TurnOwner != s.Actor || s.BonusAvailable) || s.FlurryRemaining != 0 || count < 2 || count > 3 {
		return State{}, BlockIneligible
	}
	s.FlurryRemaining = count
	return s, s.Validate()
}

func SpendFlurryStrike(s State) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	if s.FlurryRemaining == 0 {
		return State{}, BlockAttack
	}
	s.FlurryRemaining--
	return s, nil
}

// MarkSneakAttack is called only after a confirmed hit. In untracked play
// the once-per-turn boundary is confirmed by the player.
func MarkSneakAttack(s State) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	if s.Mode == Untracked {
		return s, nil
	}
	if s.SneakAttackUsed || s.Sequence == 0 || len(s.WeaponAttacks) == 0 && !s.ReactionWeaponAttack {
		return State{}, BlockIneligible
	}
	s.SneakAttackUsed = true
	return s, s.Validate()
}

type ResourceCost struct {
	PoolID string
	Amount int64
}

// Use describes an authorized resolved action, not an untrusted client DTO.
// Eligibility includes restrictions from conditions, sources and context.
// Distance is already priced movement, not map distance through terrain.
type Use struct {
	Cost              Cost
	Distance          int
	Eligible          bool
	ReactionConfirmed bool
	Resources         []ResourceCost
}

func spendBudget(s State, u Use) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	switch u.Cost {
	case Main, Bonus, Reaction, BeginAttack, AttackPart, Move, Free:
	default:
		return State{}, fmt.Errorf("unsupported action cost")
	}
	if u.Cost != Reaction && u.ReactionConfirmed || (u.Cost == Move) != (u.Distance > 0) || u.Distance < 0 {
		return State{}, fmt.Errorf("invalid action cost parameters")
	}
	if !u.Eligible {
		return State{}, BlockIneligible
	}
	if u.Cost == Reaction && !u.ReactionConfirmed {
		return State{}, BlockReactionTrigger
	}
	next := s
	next.Casts = slices.Clone(s.Casts)
	next.WeaponAttacks = slices.Clone(s.WeaponAttacks)
	if s.Mode == Untracked {
		switch u.Cost {
		case Main, Bonus, Reaction, Free:
			return next, nil
		default:
			return State{}, BlockTracking
		}
	}
	if s.Sequence == 0 {
		return State{}, BlockNoTurn
	}
	own := s.TurnOwner == s.Actor
	switch u.Cost {
	case Main, BeginAttack:
		if !own || !s.CanBeginMain() {
			return State{}, BlockMain
		}
		if s.MainAvailable {
			next.MainAvailable = false
		} else {
			next.SurgeAvailable = false
		}
		if u.Cost == BeginAttack {
			next.AttacksRemaining = s.AttacksPerAction
			next.AttackActionsStarted++
		}
	case Bonus:
		if !own || !s.BonusAvailable {
			return State{}, BlockBonus
		}
		next.BonusAvailable = false
	case Reaction:
		if !s.ReactionAvailable {
			return State{}, BlockReaction
		}
		next.ReactionAvailable = false
	case AttackPart:
		if !own || s.AttacksRemaining == 0 {
			return State{}, BlockAttack
		}
		next.AttacksRemaining--
	case Move:
		if !own || u.Distance > s.MovementRemaining {
			return State{}, BlockMovement
		}
		next.MovementRemaining -= u.Distance
	case Free:
	default:
		return State{}, fmt.Errorf("unsupported action cost")
	}
	return next, nil
}

// Apply validates the complete cost before returning independent state and
// resource balances. Errors return no partial transition.
func Apply(s State, pools []resource.Recoverable, u Use) (State, []resource.Recoverable, error) {
	if err := s.Validate(); err != nil {
		return State{}, nil, err
	}
	out := slices.Clone(pools)
	ids := make(map[string]int, len(out))
	for i, p := range out {
		if err := p.Pool.Validate(); err != nil {
			return State{}, nil, err
		}
		id := p.Pool.Definition.ID
		if _, exists := ids[id]; exists {
			return State{}, nil, fmt.Errorf("duplicate resource pool")
		}
		ids[id] = i
		events := map[resource.Event]bool{}
		for _, rule := range p.Rules {
			if err := rule.Validate(); err != nil || events[rule.Event] {
				return State{}, nil, fmt.Errorf("invalid recovery rules")
			}
			events[rule.Event] = true
		}
		out[i].Rules = slices.Clone(p.Rules)
	}
	seen := map[string]bool{}
	for _, c := range u.Resources {
		i, exists := ids[c.PoolID]
		if !exists || seen[c.PoolID] || c.Amount <= 0 {
			return State{}, nil, fmt.Errorf("invalid resource cost")
		}
		seen[c.PoolID] = true
		// Slots must be spent through the spell operation, which also records
		// the casting restriction. Generic use cannot bypass that ledger.
		kind := out[i].Pool.Definition.Kind
		if kind == resource.SpellSlot || kind == resource.PactSlot {
			return State{}, nil, fmt.Errorf("spell slot requires casting operation")
		}
	}
	next, err := spendBudget(s, u)
	if err != nil {
		return State{}, nil, err
	}
	for _, c := range u.Resources {
		i := ids[c.PoolID]
		if c.Amount > out[i].Pool.State.Remaining {
			return State{}, nil, BlockResource
		}
		out[i].Pool.State, err = out[i].Pool.State.Spend(c.Amount)
		if err != nil {
			return State{}, nil, err
		}
	}
	return next, out, nil
}

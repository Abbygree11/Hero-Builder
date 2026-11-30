package inventory

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
)

type Resolution string

const (
	AttackRoll Resolution = "attack_roll"
	TargetSave Resolution = "target_save"
	Automatic  Resolution = "automatic"
)

type ActionCost string

const (
	Action       ActionCost = "action"
	AttackAction ActionCost = "attack_within_action"
	BonusAction  ActionCost = "bonus_action"
	Reaction     ActionCost = "reaction"
	FreeAction   ActionCost = "free"
)

type ActionOrigin string

const (
	SelfOrigin      ActionOrigin = "self"
	AlternateOrigin ActionOrigin = "alternate"
)

// ActionRange stores distances in feet. Zero Long means no separate long range.
type ActionRange struct {
	Normal int `json:"normal"`
	Long   int `json:"long,omitempty"`
}

// ActionSpec is optional for legacy definitions. It describes, but does not enforce, action availability.
type ActionSpec struct {
	Resolution   Resolution          `json:"resolution"`
	Cost         ActionCost          `json:"cost"`
	Origin       ActionOrigin        `json:"origin"`
	Stat         check.Stat          `json:"stat,omitempty"`
	SaveStat     check.Stat          `json:"saveStat,omitempty"`
	DCBase       int                 `json:"dcBase,omitempty"`
	Range        *ActionRange        `json:"range,omitempty"`
	Requirements *ActionRequirements `json:"requirements,omitempty"`
}

func actionStat(s check.Stat) bool {
	switch s {
	case check.STR, check.DEX, check.CON, check.INT, check.WIS, check.CHA:
		return true
	}
	return false
}
func (s ActionSpec) Validate() error {
	if s.Requirements != nil {
		if err := s.Requirements.Validate(); err != nil {
			return err
		}
	}
	switch s.Cost {
	case Action, AttackAction, BonusAction, Reaction, FreeAction:
	default:
		return fmt.Errorf("invalid action cost")
	}
	if s.Origin != SelfOrigin && s.Origin != AlternateOrigin {
		return fmt.Errorf("invalid action origin")
	}
	if r := s.Range; r != nil && (r.Normal < 0 || r.Normal > 1000000 || r.Long < 0 || r.Long > 1000000 || (r.Long != 0 && r.Long < r.Normal)) {
		return fmt.Errorf("invalid action range")
	}
	switch s.Resolution {
	case AttackRoll:
		if !actionStat(s.Stat) || s.SaveStat != "" || s.DCBase != 0 {
			return fmt.Errorf("invalid attack roll specification")
		}
	case TargetSave:
		if !actionStat(s.SaveStat) || (s.Stat != "" && !actionStat(s.Stat)) || s.DCBase < 1 || s.DCBase > 1000 {
			return fmt.Errorf("invalid save specification")
		}
	case Automatic:
		if s.Stat != "" || s.SaveStat != "" || s.DCBase != 0 {
			return fmt.Errorf("unexpected automatic action parameters")
		}
	default:
		return fmt.Errorf("invalid action resolution")
	}
	return nil
}
func (s *ActionSpec) clone() *ActionSpec {
	if s == nil {
		return nil
	}
	out := *s
	out.Requirements = s.Requirements.clone()
	if s.Range != nil {
		r := *s.Range
		out.Range = &r
	}
	return &out
}

// ActionContext contains already resolved actor facts and applicable bonuses.
// Trained means include PB once; for a computed save DC it means include caster PB.
type ActionContext struct {
	Scores       ability.Scores
	Policy       ability.ScorePolicy
	Proficiency  int
	Trained      bool
	Advantage    bool
	Disadvantage bool
	Bonuses      []check.Bonus
	Extra        []roll.Term
}
type PreparedAction struct {
	ItemID   string
	AttackID string
	Spec     *ActionSpec
	Roll     *roll.Request
	DC       *int64
	Damage   damage.Formula
}

// PrepareAction resolves the expression and constructs a roll request or a target DC.
// It neither rolls dice nor changes resources or determines whether a target is hit.
func (i Instance) PrepareAction(id string, c ActionContext) (PreparedAction, error) {
	if err := i.Validate(); err != nil {
		return PreparedAction{}, err
	}
	if err := c.Scores.Validate(c.Policy); err != nil {
		return PreparedAction{}, err
	}
	if c.Proficiency < 0 || c.Proficiency > 1000 {
		return PreparedAction{}, fmt.Errorf("invalid proficiency")
	}
	var spec *ActionSpec
	for _, a := range i.Details.Attacks {
		if a.ID == id {
			spec = a.Spec
			break
		}
	}
	if spec == nil {
		return PreparedAction{}, fmt.Errorf("action %q has no specification", id)
	}
	f, err := i.Details.ResolveAttackDamage(id, &c.Scores, c.Policy)
	if err != nil {
		return PreparedAction{}, err
	}
	out := PreparedAction{ItemID: i.ID, AttackID: id, Spec: spec.clone(), Damage: f}
	if spec.Resolution != AttackRoll && (c.Advantage || c.Disadvantage || len(c.Extra) > 0) {
		return PreparedAction{}, fmt.Errorf("unexpected actor roll context")
	}
	if spec.Stat == "" && (c.Trained || len(c.Bonuses) > 0) {
		return PreparedAction{}, fmt.Errorf("unexpected actor modifiers")
	}
	if spec.Resolution == Automatic {
		return out, nil
	}
	if spec.Stat == "" {
		dc := int64(spec.DCBase)
		out.DC = &dc
		return out, nil
	}
	rank := check.None
	if c.Trained {
		rank = check.Proficient
	}
	// Reuse the numeric modifier breakdown, not ability-check-specific effects.
	r, err := check.Calculate(c.Scores, c.Policy, c.Proficiency, check.Request{Kind: check.AbilityCheck, Stat: spec.Stat, Rank: rank, Bonuses: c.Bonuses, Advantage: c.Advantage, Disadvantage: c.Disadvantage})
	if err != nil {
		return PreparedAction{}, err
	}
	if spec.Resolution == TargetSave {
		dc := int64(spec.DCBase) + r.Total
		if dc < 1 {
			return PreparedAction{}, fmt.Errorf("invalid resolved save DC")
		}
		out.DC = &dc
		return out, nil
	}
	q, err := roll.FromCheck(r, c.Extra)
	if err != nil {
		return PreparedAction{}, err
	}
	out.Roll = &q
	return out, nil
}

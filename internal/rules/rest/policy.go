package rest

import (
	"fmt"
	"math"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// HitDiceRecovery selects a typed long-rest recovery rule.
type HitDiceRecovery string

const (
	RecoverAll  HitDiceRecovery = "all"
	RecoverHalf HitDiceRecovery = "half_total_min_one"
)

// ShortRestRule describes only the minimum healing and starting HP rule.
// Source identifies the base rule or a trusted versioned override.
type ShortRestRule struct {
	MinimumHealing     int64  `json:"minimumHealing"`
	RequiresPositiveHP bool   `json:"requiresPositiveHp"`
	Source             string `json:"source"`
}

// Policy is the resolved policy of this family of mechanics, not a complete
// edition implementation. Source identifies the hit-dice recovery rule.
type Policy struct {
	Profile         ruleset.Ref     `json:"profile"`
	HitDiceRecovery HitDiceRecovery `json:"hitDiceRecovery"`
	Source          string          `json:"source"`
	ShortRest       ShortRestRule   `json:"shortRest"`
}

func developmentPolicy() Policy {
	return Policy{Profile: ruleset.DevelopmentRef(), HitDiceRecovery: RecoverAll, Source: "base", ShortRest: ShortRestRule{MinimumHealing: 1, RequiresPositiveHP: true, Source: "base"}}
}

// PolicyForProfile resolves the implemented rest rules. Planned profiles
// remain unavailable to the full character engine.
func PolicyForProfile(ref ruleset.Ref) (Policy, error) {
	if _, err := ruleset.Resolve(ref); err != nil {
		return Policy{}, err
	}
	switch ref.Edition {
	case ruleset.Legacy:
		return developmentPolicy(), nil
	case ruleset.DnD2014:
		return Policy{Profile: ref, HitDiceRecovery: RecoverHalf, Source: "base", ShortRest: ShortRestRule{Source: "base"}}, nil
	case ruleset.DnD2024:
		return Policy{Profile: ref, HitDiceRecovery: RecoverAll, Source: "base", ShortRest: ShortRestRule{MinimumHealing: 1, RequiresPositiveHP: true, Source: "base"}}, nil
	default:
		return Policy{}, ruleset.ErrUnavailable
	}
}

func (p Policy) validate() error {
	base, err := PolicyForProfile(p.Profile)
	if err != nil {
		return err
	}
	if p.HitDiceRecovery != RecoverAll && p.HitDiceRecovery != RecoverHalf {
		return fmt.Errorf("unknown hit dice recovery policy")
	}
	if !validSource(p.Source) || !validSource(p.ShortRest.Source) {
		return fmt.Errorf("invalid policy source")
	}
	if p.Source == "base" && p.HitDiceRecovery != base.HitDiceRecovery {
		return fmt.Errorf("hit dice recovery differs from base profile")
	}
	if p.ShortRest.MinimumHealing < 0 {
		return fmt.Errorf("negative short rest minimum healing")
	}
	if p.ShortRest.Source == "base" && p.ShortRest != base.ShortRest {
		return fmt.Errorf("short rest rule differs from base profile")
	}
	return nil
}

func validSource(source string) bool {
	return strings.TrimSpace(source) == source && source != "" && len(source) <= 256
}

// WithShortRestRule replaces this rule independently of long-rest recovery.
// The trusted caller supplies provenance; conflicting overrides are rejected.
func (p Policy) WithShortRestRule(rule ShortRestRule) (Policy, error) {
	if err := p.validate(); err != nil {
		return Policy{}, err
	}
	if rule.Source == "base" || (p.ShortRest.Source != "base" && p.ShortRest != rule) {
		return Policy{}, fmt.Errorf("conflicting short rest override")
	}
	p.ShortRest = rule
	if err := p.validate(); err != nil {
		return Policy{}, err
	}
	return p, nil
}

// WithHitDiceRecovery is a trusted caller's explicit typed override. It
// rejects stacking distinct overrides; future campaign composition decides
// conflicts before invoking this method. No user-authored code is executed.
func (p Policy) WithHitDiceRecovery(mode HitDiceRecovery, source string) (Policy, error) {
	if err := p.validate(); err != nil {
		return Policy{}, err
	}
	if source == "base" || (p.Source != "base" && (p.Source != source || p.HitDiceRecovery != mode)) {
		return Policy{}, fmt.Errorf("conflicting hit dice recovery override")
	}
	p.HitDiceRecovery = mode
	p.Source = source
	if err := p.validate(); err != nil {
		return Policy{}, err
	}
	return p, nil
}

// restoreHitDice is called only after every pool has been validated.
// Partial recovery is explicitly allocated across pools, never per class.
func restoreHitDice(pools []HitDicePool, mode HitDiceRecovery, allocation map[string]int64) error {
	if mode == RecoverAll {
		if len(allocation) != 0 {
			return fmt.Errorf("allocation is not needed for full recovery")
		}
		for i := range pools {
			pools[i].Pool.State.Remaining = pools[i].Pool.State.Capacity
		}
		return nil
	}
	var total, spent int64
	for _, p := range pools {
		s := p.Pool.State
		if s.Capacity > math.MaxInt64-total {
			return fmt.Errorf("hit dice capacity overflow")
		}
		total += s.Capacity
		spent += s.Capacity - s.Remaining
	}
	budget := min(spent, max(int64(1), total/2))
	if len(allocation) == 0 && budget == spent {
		for i := range pools {
			pools[i].Pool.State.Remaining = pools[i].Pool.State.Capacity
		}
		return nil
	}
	if len(allocation) == 0 {
		return fmt.Errorf("explicit hit dice allocation required: %d", budget)
	}
	var used int64
	matched := 0
	for _, p := range pools {
		n, ok := allocation[p.Pool.Definition.ID]
		if !ok {
			continue
		}
		matched++
		s := p.Pool.State
		if n <= 0 || n > s.Capacity-s.Remaining || n > budget-used {
			return fmt.Errorf("invalid hit dice allocation")
		}
		used += n
	}
	if matched != len(allocation) || used != budget {
		return fmt.Errorf("hit dice allocation must restore exactly %d dice from known pools", budget)
	}
	for i := range pools {
		pools[i].Pool.State.Remaining += allocation[pools[i].Pool.Definition.ID]
	}
	return nil
}

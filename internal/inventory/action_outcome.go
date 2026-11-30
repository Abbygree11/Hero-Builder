package inventory

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/critical"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
)

type AttackOutcomeKind string

const (
	AttackUnavailable AttackOutcomeKind = "unavailable"
	AttackUnresolved  AttackOutcomeKind = "unresolved"
	AttackMiss        AttackOutcomeKind = "miss"
	AttackHit         AttackOutcomeKind = "hit"
	AttackCritical    AttackOutcomeKind = "critical"
)

type AttackResolutionContext struct {
	Use          UseContext
	TargetAC     int64
	CriticalBase int
	Effects      []critical.Effect
	Exclusions   []critical.Key
}

type AttackRollInput struct {
	Faces *roll.Faces
	RNG   roll.RNG
}

type AttackOutcome struct {
	Availability Availability
	Kind         AttackOutcomeKind
	Threshold    *critical.Result
	Roll         *roll.Result
	Damage       *damage.RollPlan
}

// ResolveAttack previews one fictional game attack. No resource or HP changes
// are committed. A conflicted threshold never consumes random numbers.
func (i Instance) ResolveAttack(id string, c AttackResolutionContext, input AttackRollInput) (AttackOutcome, error) {
	a, err := i.CheckAction(id, c.Use)
	if err != nil {
		return AttackOutcome{}, err
	}
	out := AttackOutcome{Availability: a, Kind: AttackUnavailable}
	if !a.Available {
		return out, nil
	}
	p := a.Prepared
	if p.Spec.Resolution != AttackRoll || p.Roll == nil {
		return AttackOutcome{}, fmt.Errorf("expected an attack roll action")
	}
	t, err := critical.Resolve(c.CriticalBase, c.Effects, critical.Context{Scope: critical.Scope{ItemID: p.ItemID, ActionID: p.AttackID, OriginID: a.OriginID}, Facts: c.Use.Facts}, c.Exclusions)
	if err != nil {
		return AttackOutcome{}, err
	}
	out.Threshold = &t
	if !t.Complete {
		out.Kind = AttackUnresolved
		return out, nil
	}
	if (input.Faces == nil) == (input.RNG == nil) {
		return AttackOutcome{}, fmt.Errorf("choose exactly one roll input")
	}
	var normal, extra damage.RollPlan
	if len(p.Damage) > 0 {
		normal, err = damage.NewRollPlan(p.Damage, false)
		if err != nil {
			return AttackOutcome{}, err
		}
		extra, err = damage.NewRollPlan(p.Damage, true)
		if err != nil {
			return AttackOutcome{}, err
		}
	}
	var r roll.Result
	if input.Faces != nil {
		r, err = roll.Manual(*p.Roll, *input.Faces)
	} else {
		r, err = roll.Digital(*p.Roll, input.RNG)
	}
	if err != nil {
		return AttackOutcome{}, err
	}
	crit, err := t.IsCritical(r.Natural)
	if err != nil {
		return AttackOutcome{}, err
	}
	out.Roll = &r
	out.Kind = AttackMiss
	switch {
	case r.Natural == 1:
	case crit:
		out.Kind = AttackCritical
		if len(p.Damage) > 0 {
			out.Damage = &extra
		}
	case r.Total >= c.TargetAC:
		out.Kind = AttackHit
		if len(p.Damage) > 0 {
			out.Damage = &normal
		}
	}
	return out, nil
}

package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// TimedMastery links a transient encounter effect to the existing lifecycle
// engine. Source and Target are encounter actor IDs, not catalog IDs.
type TimedMastery struct {
	ID       string
	Source   string
	Target   string
	Property weapon.Mastery
}

// MasteryTimeline is a bounded, trusted calculation context, not a second
// permanent store. Clock tracks the encounter's ordered turn events only.
// Effect activation and consumption are part of the caller's attack command.
type MasteryTimeline struct {
	Profile ruleset.Ref
	Clock   lifecycle.State
	Effects []TimedMastery
}

func (s MasteryTimeline) Validate() error {
	if _, err := ruleset.Resolve(s.Profile); err != nil {
		return err
	}
	switch s.Profile.Edition {
	case ruleset.DnD2014:
		if len(s.Effects) != 0 || len(s.Clock.Active) != 0 {
			return fmt.Errorf("weapon mastery is not available in 2014")
		}
	case ruleset.DnD2024:
	default:
		return ruleset.ErrUnavailable
	}
	if err := s.Clock.Validate(); err != nil {
		return err
	}
	if len(s.Effects) != len(s.Clock.Active) {
		return fmt.Errorf("mastery effects and lifecycle differ")
	}
	type key struct {
		source, target string
		property       weapon.Mastery
	}
	seen := map[key]bool{}
	for i, e := range s.Effects {
		k := key{e.Source, e.Target, e.Property}
		if !lifecycleID(e.ID) || !lifecycleID(e.Source) || !lifecycleID(e.Target) || e.Source == e.Target || seen[k] {
			return fmt.Errorf("invalid or duplicate mastery effect")
		}
		seen[k] = true
		a := s.Clock.Active[i]
		if a.ID != e.ID || a.SourceID != e.Source || len(a.Triggers) != 1 {
			return fmt.Errorf("invalid mastery lifecycle binding")
		}
		t := a.Triggers[0]
		if t.Key != e.Source {
			return fmt.Errorf("mastery expiration actor mismatch")
		}
		switch e.Property {
		case weapon.Sap, weapon.Slow:
			if t.Kind != lifecycle.TurnStart || t.Remaining != 1 {
				return fmt.Errorf("invalid Sap or Slow expiration")
			}
		case weapon.Vex:
			if t.Kind != lifecycle.TurnEnd || t.Remaining < 1 || t.Remaining > 2 {
				return fmt.Errorf("invalid Vex expiration")
			}
		default:
			return fmt.Errorf("unsupported timed mastery")
		}
	}
	return nil
}

func (s MasteryTimeline) clone() MasteryTimeline {
	s.Effects = slices.Clone(s.Effects)
	s.Clock.Active = slices.Clone(s.Clock.Active)
	for i := range s.Clock.Active {
		s.Clock.Active[i].Triggers = slices.Clone(s.Clock.Active[i].Triggers)
	}
	return s
}

// AdvanceMasteryTimeline uses the shared lifecycle event resolver. The
// caller supplies actual turn start/end events in encounter order.
func AdvanceMasteryTimeline(s MasteryTimeline, event lifecycle.Event) (MasteryTimeline, error) {
	if err := s.Validate(); err != nil {
		return MasteryTimeline{}, err
	}
	if event.Kind != lifecycle.TurnStart && event.Kind != lifecycle.TurnEnd {
		return MasteryTimeline{}, fmt.Errorf("mastery clock expects a turn event")
	}
	r, err := lifecycle.Advance(s.Clock, event)
	if err != nil {
		return MasteryTimeline{}, err
	}
	next := MasteryTimeline{Profile: s.Profile, Clock: r.State}
	for _, a := range r.State.Active {
		for _, e := range s.Effects {
			if a.ID == e.ID {
				next.Effects = append(next.Effects, e)
				break
			}
		}
	}
	return next, next.Validate()
}

// applyTimedMastery is called only after a resolved eligible own-turn
// attack. Reapplying a source/target/property refreshes its duration, never
// stacks its magnitude. Distinct sources keep independent expiration.
func applyTimedMastery(s MasteryTimeline, id, source, target string, property weapon.Mastery) (MasteryTimeline, error) {
	if err := s.Validate(); err != nil {
		return MasteryTimeline{}, err
	}
	if s.Profile.Edition != ruleset.DnD2024 || !lifecycleID(id) || !lifecycleID(source) || !lifecycleID(target) || source == target {
		return MasteryTimeline{}, fmt.Errorf("invalid timed mastery context")
	}
	t := lifecycle.Trigger{Kind: lifecycle.TurnStart, Key: source, Remaining: 1}
	switch property {
	case weapon.Sap, weapon.Slow:
	case weapon.Vex:
		// Current turn end and the next own turn end.
		t.Kind, t.Remaining = lifecycle.TurnEnd, 2
	default:
		return MasteryTimeline{}, fmt.Errorf("not a timed mastery")
	}
	next := s.clone()
	for i, e := range next.Effects {
		if e.Source == source && e.Target == target && e.Property == property {
			next.Clock.Active[i].Triggers = []lifecycle.Trigger{t}
			return next, next.Validate()
		}
		if e.ID == id {
			return MasteryTimeline{}, fmt.Errorf("duplicate active mastery ID")
		}
	}
	next.Effects = append(next.Effects, TimedMastery{ID: id, Source: source, Target: target, Property: property})
	next.Clock.Active = append(next.Clock.Active, lifecycle.Effect{ID: id, SourceID: source, Triggers: []lifecycle.Trigger{t}})
	if err := next.Validate(); err != nil {
		return MasteryTimeline{}, err
	}
	return next, nil
}

type MasteryAttackFactors struct {
	Advantage    bool
	Disadvantage bool
}

// MasteryFactors does not consume any effect. Sap affects the next attack
// by its recipient against any target; Vex applies only to its source
// attacking the original recipient.
func MasteryFactors(s MasteryTimeline, attacker, target string) (MasteryAttackFactors, error) {
	if err := s.Validate(); err != nil {
		return MasteryAttackFactors{}, err
	}
	if !lifecycleID(attacker) || !lifecycleID(target) || attacker == target {
		return MasteryAttackFactors{}, fmt.Errorf("invalid attack actor IDs")
	}
	var out MasteryAttackFactors
	for _, e := range s.Effects {
		out.Disadvantage = out.Disadvantage || e.Property == weapon.Sap && e.Target == attacker
		out.Advantage = out.Advantage || e.Property == weapon.Vex && e.Source == attacker && e.Target == target
	}
	return out, nil
}

// ConsumeMasteryAttack consumes all applicable one-use effects after a
// successful attack transition, regardless of hit or canceled advantage.
func ConsumeMasteryAttack(s MasteryTimeline, attacker, target string) (MasteryTimeline, error) {
	if _, err := MasteryFactors(s, attacker, target); err != nil {
		return MasteryTimeline{}, err
	}
	next := s.clone()
	next.Effects = next.Effects[:0]
	next.Clock.Active = next.Clock.Active[:0]
	for i, e := range s.Effects {
		if e.Property == weapon.Sap && e.Target == attacker || e.Property == weapon.Vex && e.Source == attacker && e.Target == target {
			continue
		}
		next.Effects = append(next.Effects, e)
		a := s.Clock.Active[i]
		a.Triggers = slices.Clone(a.Triggers)
		next.Clock.Active = append(next.Clock.Active, a)
	}
	return next, next.Validate()
}

// MasterySpeed derives the effective speed without modifying the base speed.
// Slow never reduces speed by more than ten feet even across sources.
func MasterySpeed(s MasteryTimeline, target string, base int) (int, error) {
	if err := s.Validate(); err != nil {
		return 0, err
	}
	if !lifecycleID(target) || base < 0 || base > 1000000 {
		return 0, fmt.Errorf("invalid speed context")
	}
	for _, e := range s.Effects {
		if e.Target == target && e.Property == weapon.Slow {
			return max(0, base-10), nil
		}
	}
	return base, nil
}

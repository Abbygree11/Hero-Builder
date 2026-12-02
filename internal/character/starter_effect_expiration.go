package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
)

// Independent termination conditions are ORed. A manual-only effect has no
// automatic triggers. Seconds retain the original independent duration field.
type StarterEffectExpiration struct {
	Rounds         int                `json:"rounds"`
	TurnStarts     int                `json:"turnStarts"`
	TurnEnds       int                `json:"turnEnds"`
	ShortRest      bool               `json:"shortRest"`
	LongRest       bool               `json:"longRest"`
	Concentration  bool               `json:"concentration"`
	ConditionEnded string             `json:"conditionEnded,omitempty"`
	Manual         bool               `json:"manual"`
	Save           *StarterEffectSave `json:"save,omitempty"`
}

func cloneStarterExpiration(e *StarterEffectExpiration) *StarterEffectExpiration {
	if e == nil {
		return nil
	}
	out := *e
	if e.Save != nil {
		save := *e.Save
		out.Save = &save
	}
	return &out
}

func validateStarterEffectDefinition(seconds int64, e *StarterEffectExpiration, group string, rows []StarterItemModifier) error {
	if seconds < 0 || seconds > 86400*365 || len(group) > 64 || strings.TrimSpace(group) != group {
		return fmt.Errorf("invalid effect duration or group")
	}
	if len(rows) == 0 {
		if seconds != 0 || e != nil || group != "" {
			return fmt.Errorf("expiration requires modifiers")
		}
		return nil
	}
	if e == nil {
		if seconds == 0 {
			return fmt.Errorf("missing effect duration")
		}
		return nil
	}
	if e.Rounds < 0 || e.Rounds > 10000 || e.TurnStarts < 0 || e.TurnStarts > 10000 || e.TurnEnds < 0 || e.TurnEnds > 10000 ||
		e.ConditionEnded != "" && !validStarterPersonalCondition(e.ConditionEnded) {
		return fmt.Errorf("invalid effect expiration")
	}
	if e.Save != nil && !validStarterEffectSave(*e.Save) {
		return fmt.Errorf("invalid effect saving throw")
	}
	if seconds == 0 && len(starterEffectTriggers("", seconds, e)) == 0 && e.Save == nil && !e.Manual {
		return fmt.Errorf("missing effect termination")
	}
	if e.Manual && (seconds != 0 || len(starterEffectTriggers("", seconds, e)) != 0 || e.Save != nil) {
		return fmt.Errorf("manual-only effect cannot have automatic expiration")
	}
	return nil
}

func starterEffectTriggers(actor string, seconds int64, e *StarterEffectExpiration) []lifecycle.Trigger {
	var out []lifecycle.Trigger
	if seconds > 0 {
		out = append(out, lifecycle.Trigger{Kind: lifecycle.GameSeconds, Remaining: seconds})
	}
	if e == nil {
		return out
	}
	for _, counter := range []struct {
		kind lifecycle.Kind
		key  string
		n    int
	}{{lifecycle.Rounds, "", e.Rounds}, {lifecycle.TurnStart, actor, e.TurnStarts}, {lifecycle.TurnEnd, actor, e.TurnEnds}} {
		if counter.n > 0 {
			out = append(out, lifecycle.Trigger{Kind: counter.kind, Key: counter.key, Remaining: int64(counter.n)})
		}
	}
	if e.ShortRest {
		out = append(out, lifecycle.Trigger{Kind: lifecycle.ShortRest})
	}
	if e.ShortRest || e.LongRest {
		out = append(out, lifecycle.Trigger{Kind: lifecycle.LongRest})
	}
	if e.Concentration {
		out = append(out, lifecycle.Trigger{Kind: lifecycle.ConcentrationLost, Key: starterConcentrationKey})
	}
	if e.ConditionEnded != "" {
		out = append(out, lifecycle.Trigger{Kind: lifecycle.ConditionEnded, Key: e.ConditionEnded})
	}
	return out
}

func validStarterEffectTriggers(s *StarterState, e lifecycle.Effect, def StarterCustomEffect) bool {
	want := starterEffectTriggers(s.Turn.Actor, def.DurationSeconds, def.Expiration)
	if len(want) != len(e.Triggers) {
		return false
	}
	for i, t := range e.Triggers {
		w := want[i]
		if t.Kind != w.Kind || t.Key != w.Key || t.Remaining > w.Remaining {
			return false
		}
	}
	return def.Expiration == nil || def.Expiration.ConditionEnded == "" || slices.Contains(s.PersonalConditions, def.Expiration.ConditionEnded)
}

func starterHasLifecycleTrigger(s *StarterState, kind lifecycle.Kind, key string) bool {
	for _, e := range s.Lifecycle.Active {
		for _, t := range e.Triggers {
			if t.Kind == kind && t.Key == key {
				return true
			}
		}
	}
	return false
}

func startStarterCustomEffect(d Document, itemID string, def StarterCustomAction) error {
	s := d.Starter
	if e := def.Expiration; e != nil {
		if (e.TurnStarts > 0 || e.TurnEnds > 0) && s.Turn.Mode != action.Tracked {
			return fmt.Errorf("turn expiration requires tracking")
		}
		if e.ConditionEnded != "" && !slices.Contains(s.PersonalConditions, e.ConditionEnded) {
			return fmt.Errorf("expiration condition is not active")
		}
		if e.Concentration {
			if err := endStarterConcentration(s); err != nil {
				return err
			}
		}
	}
	id := starterCustomEffectPrefix + itemID + ":" + def.ID
	for _, old := range slices.Clone(s.Lifecycle.Active) {
		if previous, ok := s.CustomEffects[old.ID]; ok && (old.ID == id || def.EffectGroup != "" && previous.Group == def.EffectGroup) {
			if err := advanceStarterEffect(s, lifecycle.ManualEnd, old.ID, 0); err != nil {
				return err
			}
		}
	}
	s.Lifecycle.Active = append(s.Lifecycle.Active, lifecycle.Effect{ID: id, SourceID: id, Triggers: starterEffectTriggers(d.ID, def.DurationSeconds, def.Expiration)})
	if s.CustomEffects == nil {
		s.CustomEffects = make(map[string]StarterCustomEffect)
	}
	s.CustomEffects[id] = StarterCustomEffect{Name: def.Name, DurationSeconds: def.DurationSeconds, Modifiers: cloneStarterItemModifiers(def.Modifiers), Expiration: cloneStarterExpiration(def.Expiration), Group: def.EffectGroup}
	return nil
}

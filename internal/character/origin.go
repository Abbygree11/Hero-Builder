package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type OriginSnapshot struct {
	Snapshot Snapshot
	Origin   origin.Result
}

// CalculateWithOrigin projects origin grants onto original input on every
// calculation. The caller must not provide already materialized origin
// sources or already adjusted base scores. It is not a storage operation.
func CalculateWithOrigin(in Input, state lifecycle.State, bindings []EffectBinding, catalog origin.Catalog, selection origin.Selection) (OriginSnapshot, error) {
	for _, s := range in.Sources {
		if s.Kind == effect.Species || s.Kind == effect.Background || strings.HasPrefix(s.ID, "origin:") {
			return OriginSnapshot{}, fmt.Errorf("origin sources already materialized")
		}
	}
	for _, b := range bindings {
		if strings.HasPrefix(b.SourceID, "origin:") {
			return OriginSnapshot{}, fmt.Errorf("permanent origin sources cannot have lifecycle bindings")
		}
	}
	resolved, err := origin.Resolve(catalog, selection, len(in.History))
	if err != nil {
		return OriginSnapshot{}, err
	}
	// The 2024 background allocation cannot raise an original score above
	// 20. Other later effects keep their own limits and precedence.
	if selection.Profile.Edition == ruleset.DnD2024 {
		base := map[effect.Stat]int{
			effect.STR: in.Base.STR, effect.DEX: in.Base.DEX, effect.CON: in.Base.CON,
			effect.INT: in.Base.INT, effect.WIS: in.Base.WIS, effect.CHA: in.Base.CHA,
		}
		for _, increase := range selection.BackgroundASI {
			if base[increase.Stat] > 20-increase.Amount {
				return OriginSnapshot{}, fmt.Errorf("background increase exceeds score 20: %s", increase.Stat)
			}
		}
	}
	next := in
	next.Sources = append(slices.Clone(in.Sources), resolved.Sources...)
	next.Checks = slices.Clone(in.Checks)
	for _, e := range resolved.Entitlements {
		if e.Grant.Kind == origin.Feature && e.Grant.Target == "gnome-cunning-2024" && selection.Profile.Edition == ruleset.DnD2024 {
			for i := range next.Checks {
				q := &next.Checks[i]
				if q.Kind == check.SavingThrow && (q.Stat == check.INT || q.Stat == check.WIS || q.Stat == check.CHA) {
					q.Advantage = true
				}
			}
		}
		if e.Grant.Kind != origin.Skill {
			continue
		}
		for i := range next.Checks {
			q := &next.Checks[i]
			if q.Kind == check.SkillCheck && string(q.Skill) == e.Grant.Target && (q.Rank == check.None || q.Rank == check.Half) {
				q.Rank = check.Proficient
			}
		}
	}
	// The strict existing engine validates numerical definitions and conflicts,
	// then recalculates all dependent values. Other entitlements remain explicit
	// references until their corresponding rule family is implemented.
	snapshot, err := CalculateWithLifecycle(next, state, bindings)
	if err != nil {
		return OriginSnapshot{}, err
	}
	return OriginSnapshot{Snapshot: snapshot, Origin: resolved}, nil
}

package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const starterSorcerousRestorationPool = "class:sorcerer:sorcerous-restoration"

// Apply only after a normal confirmed short-rest preview. This additional
// recovery depends on two canonical balances and the actual class level.
func applyStarterSorcerousRestoration(p ProgressionPreview, event resource.Event, next *rest.State, view *rest.View) error {
	level := starterClassLevels(p)["sorcerer"]
	if event != resource.ShortRest || p.Progression.Profile.Edition != ruleset.DnD2024 || level < 5 {
		return fmt.Errorf("sorcerous restoration unavailable")
	}
	index := func(id string) int {
		return slices.IndexFunc(next.Resources, func(r resource.Recoverable) bool { return r.Pool.Definition.ID == id })
	}
	pi, di := index(starterSorceryPointPool), index(starterSorcerousRestorationPool)
	if pi < 0 || di < 0 {
		return fmt.Errorf("sorcerous restoration pools missing")
	}
	points, daily := &next.Resources[pi].Pool.State, &next.Resources[di].Pool.State
	amount := min(int64(level/2), points.Capacity-points.Remaining)
	if daily.Remaining < 1 || amount <= 0 {
		return fmt.Errorf("sorcerous restoration unavailable")
	}
	points.Remaining += amount
	daily.Remaining--
	for i := range view.Resources {
		change := &view.Resources[i]
		switch change.ID {
		case starterSorceryPointPool:
			change.Mode = resource.FixedRecovery
			change.After = *points
			change.Requested = amount
			change.Restored = points.Remaining - change.Before.Remaining
		case starterSorcerousRestorationPool:
			change.After = *daily
		}
	}
	return nil
}

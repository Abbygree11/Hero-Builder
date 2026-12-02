package character

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

const (
	starterWildShapePool      = "class:druid:wild-shape"
	starterWildResurgencePool = "class:druid:wild-resurgence"
)

func starterWildResurgenceBlocked(turn action.State) bool {
	return turn.Mode == action.Tracked && (turn.TurnOwner != turn.Actor || turn.Sequence == 0 || turn.WildResurgenceUsed)
}

func starterDruidRecoverySlot(p ProgressionPreview, pools []resource.Recoverable) string {
	for _, slot := range p.Progression.Slots.Pools {
		if slot.Kind == resource.SpellSlot && slot.Level == 1 {
			if state, ok := starterMagicPoolState(pools, slot.ID); ok && state.Remaining < state.Capacity {
				return slot.ID
			}
		}
	}
	return ""
}

// The caller has already selected a nonempty slot from the resolved options.
func starterSpendConversionSlot(s *StarterState, id string) {
	if level := magic.CreatedSlotLevel(id); level > 0 {
		if s.CreatedSpellSlots[level] == 1 {
			delete(s.CreatedSpellSlots, level)
		} else {
			s.CreatedSpellSlots[level]--
		}
	} else {
		s.Remaining[id]--
	}
}

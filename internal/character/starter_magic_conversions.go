package character

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const (
	starterSorceryPointPool    = "class:sorcerer:sorcery-points"
	starterPactRecoveryPool    = "class:warlock:pact-recovery"
	starterBardInspirationPool = "class:bard:bardic-inspiration"
)

func starterMagicPoolState(pools []resource.Recoverable, id string) (resource.State, bool) {
	for _, pool := range pools {
		if pool.Pool.Definition.ID == id {
			return pool.Pool.State, true
		}
	}
	return resource.State{}, false
}

func starterSorcerySourceSlots(p ProgressionPreview, pools []resource.Recoverable) []SheetRestoreSlot {
	points, exists := starterMagicPoolState(pools, starterSorceryPointPool)
	if !exists || points.Remaining >= points.Capacity {
		return nil
	}
	return starterAvailableConversionSlots(p, pools)
}

func starterAvailableConversionSlots(p ProgressionPreview, pools []resource.Recoverable) []SheetRestoreSlot {
	var out []SheetRestoreSlot
	for _, slot := range p.Progression.Slots.Pools {
		current, present := starterMagicPoolState(pools, slot.ID)
		if present && current.Remaining > 0 {
			out = append(out, SheetRestoreSlot{PoolID: slot.ID, Level: slot.Level, Kind: slot.Kind})
		}
	}
	for _, pool := range pools {
		id := pool.Pool.Definition.ID
		if level := magic.CreatedSlotLevel(id); level > 0 && pool.Pool.State.Remaining > 0 {
			out = append(out, SheetRestoreSlot{PoolID: id, Level: level, Kind: resource.SpellSlot})
		}
	}
	return out
}

func starterPactRecovery(p ProgressionPreview, pools []resource.Recoverable, level int) (string, int64) {
	for _, slot := range p.Progression.Slots.Pools {
		if slot.Kind != resource.PactSlot {
			continue
		}
		current, exists := starterMagicPoolState(pools, slot.ID)
		if !exists {
			return "", 0
		}
		limit := current.Capacity
		if level < 20 {
			limit = (limit + 1) / 2
		}
		return slot.ID, min(limit, current.Capacity-current.Remaining)
	}
	return "", 0
}

func starterBardInspirationSlots(p ProgressionPreview, pools []resource.Recoverable, level int) []SheetRestoreSlot {
	if p.Progression.Profile.Edition != ruleset.DnD2024 || level < 5 {
		return nil
	}
	state, ok := starterMagicPoolState(pools, starterBardInspirationPool)
	if !ok || state.Remaining >= state.Capacity {
		return nil
	}
	return starterAvailableConversionSlots(p, pools)
}

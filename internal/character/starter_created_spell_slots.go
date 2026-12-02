package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

type SheetCreatedSlot struct {
	Level int         `json:"level"`
	Count wireDecimal `json:"count"`
}

type SheetSlotCreation struct {
	Level int         `json:"level"`
	Cost  wireDecimal `json:"cost"`
}

func validateStarterCreatedSlots(p ProgressionPreview, created map[int]int64) error {
	level := starterClassLevels(p)["sorcerer"]
	for slot, count := range created {
		if count < 1 || magic.SorcerySlotCost(p.Progression.Profile, level, slot) == 0 {
			return fmt.Errorf("invalid created spell slot")
		}
	}
	return nil
}

// Append runtime-only spell pools. The regular session still owns only the
// progression-derived resources used by rest, equipment, and advancement.
func appendStarterCreatedPools(pools []resource.Recoverable, created map[int]int64) []resource.Recoverable {
	if len(created) == 0 {
		return pools
	}
	out := slices.Clone(pools)
	for level := 1; level <= 5; level++ {
		if count := created[level]; count > 0 {
			out = append(out, magic.CreatedSlotPool(level, count))
		}
	}
	return out
}

func captureStarterCreatedSlots(pools []resource.Recoverable) map[int]int64 {
	var created map[int]int64
	for _, pool := range pools {
		level := magic.CreatedSlotLevel(pool.Pool.Definition.ID)
		if level > 0 && pool.Pool.State.Remaining > 0 {
			if created == nil {
				created = make(map[int]int64)
			}
			created[level] = pool.Pool.State.Remaining
		}
	}
	return created
}

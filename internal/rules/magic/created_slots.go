package magic

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const createdSlotPrefix = "magic:created-slot:"

// SorcerySlotCost returns the Flexible Casting cost for an eligible class level.
func SorcerySlotCost(profile ruleset.Ref, sorcererLevel, slotLevel int) int64 {
	cost := [...]int64{0, 2, 3, 5, 6, 7}
	minimum := [...]int{0, 2, 3, 5, 7, 9}
	if slotLevel < 1 || slotLevel >= len(cost) || int64(sorcererLevel) < cost[slotLevel] ||
		profile.Edition == ruleset.DnD2024 && sorcererLevel < minimum[slotLevel] {
		return 0
	}
	return cost[slotLevel]
}

func CreatedSlotLevel(id string) int {
	raw, ok := strings.CutPrefix(id, createdSlotPrefix)
	if !ok || len(raw) != 1 || raw[0] < '1' || raw[0] > '5' {
		return 0
	}
	return int(raw[0] - '0')
}

// A created slot has no recovery rule. Its pool exists only while a
// trusted character snapshot has at least one such slot left.
func CreatedSlotPool(level int, count int64) resource.Recoverable {
	num := strconv.Itoa(level)
	return resource.Recoverable{Pool: resource.Pool{
		Definition: resource.Definition{ID: createdSlotPrefix + num, SourceID: "font-of-magic", Name: "Created Slot " + num, Kind: resource.SpellSlot},
		State:      resource.State{Capacity: count, Remaining: count},
	}}
}

func layoutWithCreatedSlots(layout Layout, classes []ClassLevel, pools []resource.Recoverable) (Layout, error) {
	sorcerer := 0
	for _, class := range classes {
		if class.ClassID == "sorcerer" {
			sorcerer = class.Level
			break
		}
	}
	for _, pool := range pools {
		id := pool.Pool.Definition.ID
		if !strings.HasPrefix(id, createdSlotPrefix) {
			continue
		}
		level := CreatedSlotLevel(id)
		state := pool.Pool.State
		if SorcerySlotCost(layout.Profile, sorcerer, level) == 0 || state.Capacity == 0 {
			return Layout{}, fmt.Errorf("invalid created slot pool")
		}
		layout.Pools = append(layout.Pools, PoolSpec{ID: id, Kind: resource.SpellSlot, Level: level, Capacity: state.Capacity})
	}
	return layout, nil
}

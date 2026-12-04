package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterSlotRestore struct {
	InstanceID string
	PoolID     string
	ThiefFace  *int
	FastHands  bool
}

type SheetRestoreSlot struct {
	PoolID string        `json:"poolId"`
	Level  int           `json:"level"`
	Kind   resource.Kind `json:"kind"`
}

// Only actual expended slots can be restored. The personal pool model does
// not create above-capacity temporary slots, including the 2014 pearl's
// conversion of an expended higher-level slot to a third-level slot.
func starterPearlSlots(s *StarterState, p ProgressionPreview) []SheetRestoreSlot {
	var out []SheetRestoreSlot
	for _, slot := range p.Progression.Slots.Pools {
		if slot.Level > 3 || (slot.Kind != resource.SpellSlot && slot.Kind != resource.PactSlot) {
			continue
		}
		if n, ok := s.Remaining[slot.ID]; ok && n < slot.Capacity {
			out = append(out, SheetRestoreSlot{PoolID: slot.ID, Level: slot.Level, Kind: slot.Kind})
		}
	}
	return out
}

func restoreStarterItemSlot(next Document, use StarterSlotRestore, sources ...roll.RNG) (Document, error) {
	s := next.Starter
	if !starterCanAct(s) {
		return Document{}, fmt.Errorf("inactive character cannot use pearl")
	}
	at := slices.IndexFunc(s.Items, func(item inventory.Instance) bool { return item.ID == use.InstanceID })
	if at < 0 {
		return Document{}, fmt.Errorf("pearl not owned")
	}
	item := s.Items[at]
	if _, ok := starterChargeRule(next.Profile, item); !ok || item.Origin.ID != "pearl-of-power" || s.ItemCharges[item.ID] != 1 || !slices.Contains(s.AttunedItemIDs, item.ID) {
		return Document{}, fmt.Errorf("pearl unavailable")
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	if !slices.ContainsFunc(starterPearlSlots(s, v.Build.Preview.Starter.Preview), func(slot SheetRestoreSlot) bool { return slot.PoolID == use.PoolID }) {
		return Document{}, fmt.Errorf("no expended eligible spell slot")
	}
	cost, err := starterFastHandsMagicCost(next, item, action.Main, use.FastHands)
	if err != nil {
		return Document{}, err
	}
	if cost == action.Main && next.Profile.Edition == ruleset.DnD2024 && s.Turn.Mode == action.Tracked && !s.Turn.MainAvailable {
		return Document{}, action.BlockMain
	}
	turn, _, err := action.Apply(s.Turn, nil, action.Use{Cost: cost, Eligible: true})
	if err != nil {
		return Document{}, err
	}
	var rng roll.RNG
	if len(sources) > 0 {
		rng = sources[0]
	}
	preserved, err := starterThiefPreserveCharge(next, item, use.ThiefFace, rng)
	if err != nil {
		return Document{}, err
	}
	s.Remaining[use.PoolID]++
	if !preserved {
		s.ItemCharges[item.ID] = 0
	}
	s.Turn = turn
	return validatedStarterCandidate(next)
}

package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

func TestPactRitualRecoveryLimit(t *testing.T) {
	const id = "magic:pact"
	layout := magic.Layout{Pools: []magic.PoolSpec{{ID: id, Kind: resource.PactSlot, Capacity: 3, Level: 5}}}
	p := ProgressionPreview{Progression: progression.Result{Slots: layout}}
	pools := magic.InitialPools(layout)
	pools[0].Pool.State.Remaining = 0
	if gotID, got := starterPactRecovery(p, pools, 11); gotID != id || got != 2 {
		t.Fatal("half of three pact slots rounds up", gotID, got)
	}
	pools[0].Pool.State.Remaining = 2
	if _, got := starterPactRecovery(p, pools, 11); got != 1 {
		t.Fatal("cannot recover more than the expended slots", got)
	}
	pools[0].Pool.State.Remaining = 0
	if _, got := starterPactRecovery(p, pools, 20); got != 3 {
		t.Fatal("level 20 must recover all pact slots", got)
	}
}

func TestSorcerySlotSourcesUseCurrentBalances(t *testing.T) {
	layout := magic.Layout{Pools: []magic.PoolSpec{
		{ID: "magic:slot:1", Kind: resource.SpellSlot, Capacity: 3, Level: 1},
		{ID: "magic:pact", Kind: resource.PactSlot, Capacity: 2, Level: 3},
	}}
	p := ProgressionPreview{Progression: progression.Result{Slots: layout}}
	pools := append(magic.InitialPools(layout), resource.Recoverable{Pool: resource.Pool{
		Definition: resource.Definition{ID: starterSorceryPointPool},
		State:      resource.State{Capacity: 2, Remaining: 1},
	}})
	options := starterSorcerySourceSlots(p, pools)
	if len(options) != 2 || options[0].Kind != resource.SpellSlot || options[1].Kind != resource.PactSlot || options[1].Level != 3 {
		t.Fatal("standard and pact slot sources must keep their actual level", options)
	}
	pools[0].Pool.State.Remaining = 0
	if options = starterSorcerySourceSlots(p, pools); len(options) != 1 || options[0].PoolID != "magic:pact" {
		t.Fatal("an expended slot must not be offered", options)
	}
	pools[2].Pool.State.Remaining = 2
	if options = starterSorcerySourceSlots(p, pools); len(options) != 0 {
		t.Fatal("a full point pool must not offer a conversion", options)
	}
}

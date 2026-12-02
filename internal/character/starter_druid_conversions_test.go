package character

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestWildResurgenceProjection(t *testing.T) {
	const ordinary = "magic:slot:1"
	layout := magic.Layout{Pools: []magic.PoolSpec{
		{ID: ordinary, Kind: resource.SpellSlot, Capacity: 4, Level: 1},
		{ID: "magic:pact", Kind: resource.PactSlot, Capacity: 2, Level: 3},
	}}
	p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: ruleset.DnD2024}, Classes: []magic.ClassLevel{{ClassID: "druid", Level: 5}}, Slots: layout}}
	pools := append(magic.InitialPools(layout),
		resource.Recoverable{Pool: resource.Pool{Definition: resource.Definition{ID: starterWildShapePool}, State: resource.State{Capacity: 2}}},
		resource.Recoverable{Pool: resource.Pool{Definition: resource.Definition{ID: starterWildResurgencePool}, State: resource.State{Capacity: 1, Remaining: 1}}},
		magic.CreatedSlotPool(2, 1))
	find := func(id string) (SheetCatalogAbility, bool) {
		defs := starterCatalogAbilities(p, pools)
		i := slices.IndexFunc(defs, func(a SheetCatalogAbility) bool { return a.ID == id })
		if i < 0 {
			return SheetCatalogAbility{}, false
		}
		return defs[i], true
	}
	const forward = "druid-slot-to-shape"
	const reverse = "druid-shape-to-slot"
	a, ok := find(forward)
	if !ok || a.Action.Cost != action.Free || len(a.SlotOptions) != 3 {
		t.Fatal("empty shape pool must offer available slot sources", a)
	}
	if _, ok := find(reverse); ok {
		t.Fatal("cannot spend an empty shape pool")
	}
	pools[2].Pool.State.Remaining = 1
	if _, ok := find(forward); ok {
		t.Fatal("conversion into a nonempty shape pool")
	}
	if _, ok := find(reverse); ok {
		t.Fatal("ordinary level one slot pool already full")
	}
	pools[0].Pool.State.Remaining--
	a, ok = find(reverse)
	if !ok || a.Action.Cost != action.Free || a.PoolID != starterWildResurgencePool || a.Action.Charges != 1 || starterDruidRecoverySlot(p, pools) != ordinary {
		t.Fatal("missing recovery option", a)
	}
	pools[3].Pool.State.Remaining = 0
	if _, ok := find(reverse); ok {
		t.Fatal("daily conversion reused")
	}
	pools[2].Pool.State.Remaining = 0
	p.Progression.Classes[0].Level = 4
	if _, ok := find(forward); ok {
		t.Fatal("early resurgence")
	}
	p.Progression.Classes[0].Level = 5
	p.Progression.Profile.Edition = ruleset.DnD2014
	if _, ok := find(forward); ok {
		t.Fatal("resurgence leaked into 2014")
	}
}

func TestWildResurgenceTurnGate(t *testing.T) {
	profile := completeStarterDocument(t, ruleset.DnD2024).Profile
	turn, err := action.NewState(profile, action.Tracked, "druid")
	if err != nil || !starterWildResurgenceBlocked(turn) {
		t.Fatal("initial tracked state", err)
	}
	turn, err = action.StartTurn(turn, 1, "druid", action.Allowance{AttacksPerAction: 1})
	if err != nil || starterWildResurgenceBlocked(turn) {
		t.Fatal("own turn", err)
	}
	turn.WildResurgenceUsed = true
	if err := turn.Validate(); err != nil || !starterWildResurgenceBlocked(turn) {
		t.Fatal("repeat in same turn", err)
	}
	turn, err = action.EndOwnTurn(turn)
	if err != nil || !starterWildResurgenceBlocked(turn) {
		t.Fatal("between turns", err)
	}
	turn, err = action.StartTurn(turn, 2, "druid", action.Allowance{AttacksPerAction: 1})
	if err != nil || starterWildResurgenceBlocked(turn) || turn.WildResurgenceUsed {
		t.Fatal("next turn", err)
	}
	untracked, err := action.NewState(profile, action.Untracked, "druid")
	if err != nil || starterWildResurgenceBlocked(untracked) {
		t.Fatal("manual confirmation in untracked play", err)
	}
	untracked.WildResurgenceUsed = true
	if untracked.Validate() == nil {
		t.Fatal("untracked state cannot store turn use")
	}
}

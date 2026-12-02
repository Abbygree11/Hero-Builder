package character

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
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

// Exercise actual creator, advancement, canonical document, casting-resource
// transitions and rest, in addition to the synthetic projection checks.
func testStarterDruidResurgence(t *testing.T, d Document) {
	t.Helper()
	const ordinary = "magic:slot:1"
	forward := StarterCatalogAbilityUse{ID: "druid-slot-to-shape", SlotPoolID: ordinary}
	reverse := StarterCatalogAbilityUse{ID: "druid-shape-to-slot"}
	var err error
	for level := 2; level <= 5; level++ {
		step := BuilderLevel{ClassID: "druid", HPMode: health.Fixed}
		if level == 3 {
			step.SubclassID = "circle-of-the-land"
		}
		if level == 4 {
			step.ASI = []BuilderIncrease{{Stat: effect.CON, Amount: 2}}
		}
		plan, err := ProjectStarterAdvancementPlan(d, step)
		if err != nil {
			t.Fatal("druid level plan", level, err)
		}
		mode := health.ClampCurrent
		policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{}}, NewRemaining: map[string]int64{}}
		for _, pool := range plan.Pools {
			if pool.Before == nil {
				policies.NewRemaining[pool.ID] = int64(pool.After)
			} else {
				policies.Resize.Resources[pool.ID] = resource.PreserveSpent
			}
		}
		var picks *magic.ClassSpellChoices
		if plan.ClassMagic != nil {
			picks = &magic.ClassSpellChoices{ClassID: "druid"}
			for _, c := range plan.ClassMagic.CantripOptions[:int(plan.ClassMagic.CantripCount)] {
				picks.Cantrips = append(picks.Cantrips, c.ID)
			}
			for _, s := range plan.ClassMagic.SpellOptions[:int(plan.ClassMagic.SpellCount)] {
				picks.Spells = append(picks.Spells, s.ID)
			}
		}
		d, err = ApplyStarterAdvancement(d, StarterLevelChange{Level: step, Policies: policies, ClassMagic: picks})
		if err != nil {
			t.Fatal("druid advancement", level, err)
		}
		if level < 5 {
			if _, err := ApplyStarterCatalogAbility(d, forward, nil); err == nil {
				t.Fatal("resurgence before acquisition", level)
			}
		}
	}
	testStarterWildShapeModern(t, d)
	d, err = ApplyStarterResourceCorrection(d, starterWildShapePool, 0)
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 1, d.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: forward.ID, SlotPoolID: "unknown"}, nil); err == nil {
		t.Fatal("unknown slot source")
	}
	before := d.Starter.Remaining[ordinary]
	out, err := ApplyStarterCatalogAbility(d, forward, nil)
	if err != nil || out.Starter.Remaining[ordinary] != before-1 || out.Starter.Remaining[starterWildShapePool] != 1 ||
		!out.Starter.Turn.MainAvailable || !out.Starter.Turn.BonusAvailable || !out.Starter.Turn.WildResurgenceUsed {
		t.Fatal("wild shape conversion", err)
	}
	if d.Starter.Remaining[ordinary] != before || d.Starter.Remaining[starterWildShapePool] != 0 {
		t.Fatal("conversion mutated source document")
	}
	b, err := EncodeDocument(out)
	if err != nil {
		t.Fatal(err)
	}
	out, err = DecodeDocument(b)
	if err != nil || !out.Starter.Turn.WildResurgenceUsed {
		t.Fatal("lost once-per-turn boundary after reload", err)
	}
	out, err = ApplyStarterCatalogAbility(out, reverse, nil)
	if err != nil || out.Starter.Remaining[ordinary] != before || out.Starter.Remaining[starterWildShapePool] != 0 ||
		out.Starter.Remaining[starterWildResurgencePool] != 0 || !out.Starter.Turn.MainAvailable || !out.Starter.Turn.BonusAvailable {
		t.Fatal("reverse conversion", err)
	}
	if _, err := ApplyStarterCatalogAbility(out, forward, nil); err == nil {
		t.Fatal("repeat in same tracked turn after reverse exchange")
	}
	out, err = EndStarterOwnTurn(out)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyStarterCatalogAbility(out, forward, nil); err == nil {
		t.Fatal("conversion outside own turn")
	}
	out, err = StartStarterTurn(out, 2, out.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	out, err = ApplyStarterCatalogAbility(out, forward, nil)
	if err != nil {
		t.Fatal("next turn conversion", err)
	}
	if _, err := ApplyStarterCatalogAbility(out, reverse, nil); err == nil {
		t.Fatal("reverse conversion before long rest")
	}
	out, err = ApplyStarterTracking(out, action.Untracked)
	if err != nil {
		t.Fatal(err)
	}
	short, err := ApplyStarterRest(out, ConfirmedStarterRest{Event: resource.ShortRest}, out.Starter.Lifecycle.Sequence+1, 3600)
	if err != nil || short.Starter.Remaining[starterWildResurgencePool] != 0 {
		t.Fatal("short rest restored daily conversion", err)
	}
	long, err := ApplyStarterRest(short, ConfirmedStarterRest{Event: resource.LongRest}, short.Starter.Lifecycle.Sequence+1, 28800)
	if err != nil || long.Starter.Remaining[starterWildResurgencePool] != 1 {
		t.Fatal("long rest did not restore daily conversion", err)
	}
}

func testStarterWildShapeModern(t *testing.T, d Document) {
	t.Helper()
	learned, err := ApplyStarterWildShape(d, StarterWildShapeUse{Operation: "learn", FormID: "wolf"}, nil)
	if err != nil {
		t.Fatal("learn form", err)
	}
	out, err := ApplyStarterWildShape(learned, StarterWildShapeUse{Operation: "enter", FormID: "wolf"}, nil)
	if err != nil {
		t.Fatal("enter form", err)
	}
	if out.Starter.WildShape.Active != "wolf" || out.Starter.Remaining[starterWildShapePool] != learned.Starter.Remaining[starterWildShapePool]-1 || out.Starter.CurrentHP != learned.Starter.CurrentHP || out.Starter.TemporaryHP < 5 {
		t.Fatal("shape state or resource", out.Starter.WildShape)
	}
	sheet, err := ProjectStarterSheet(out, 1)
	if err != nil || sheet.WildShape == nil || sheet.WildShape.Active == nil || sheet.ArmorClass != 12 {
		t.Fatal("shape sheet", err)
	}
	out, err = ApplyStarterWildShape(out, StarterWildShapeUse{Operation: "revert"}, nil)
	if err != nil || out.Starter.WildShape.Active != "" {
		t.Fatal("reversion", err)
	}
	if len(out.Starter.WildShape.Known) != 1 {
		t.Fatal("known form lost")
	}
	out, err = ApplyStarterWildShape(out, StarterWildShapeUse{Operation: "learn", FormID: "ape"}, nil)
	if err != nil {
		t.Fatal("learn ape", err)
	}
	out, err = ApplyStarterWildShape(out, StarterWildShapeUse{Operation: "enter", FormID: "ape"}, nil)
	if err != nil {
		t.Fatal("enter ape", err)
	}
	out, err = ApplyStarterTracking(out, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	out, err = StartStarterTurn(out, 1, out.ID, 30)
	if err != nil {
		t.Fatal(err)
	}
	use := StarterWildShapeUse{Operation: "use_action", AttackID: "multiattack"}
	used, err := ApplyStarterWildShape(out, use, nil)
	if err != nil || used.Starter.Turn.MainAvailable || !used.Starter.Turn.BonusAvailable || used.Starter.WildShape.Active != "ape" || !out.Starter.Turn.MainAvailable {
		t.Fatal("multiattack action accounting", err)
	}
	if _, err := ApplyStarterWildShape(used, use, nil); err == nil {
		t.Fatal("second multiattack accepted")
	}
	encoded, err := EncodeDocument(used)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeDocument(encoded)
	if err != nil || decoded.Starter.Turn.MainAvailable || decoded.Starter.WildShape.Active != "ape" {
		t.Fatal("multiattack state lost", err)
	}
}

package character

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
)

func lifecycleFixture() (lifecycle.State, []EffectBinding) {
	state := lifecycle.State{Active: []lifecycle.Effect{
		{ID: "dex-effect", SourceID: "feat", Triggers: []lifecycle.Trigger{{Kind: lifecycle.GameSeconds, Remaining: 60}}},
		{ID: "hp-effect", SourceID: "feat", Triggers: []lifecycle.Trigger{{Kind: lifecycle.LongRest}}},
	}}
	bindings := []EffectBinding{
		{InstanceID: "dex-effect", SourceID: "feat", EffectID: "dex"},
		{InstanceID: "hp-effect", SourceID: "feat", EffectID: "hp"},
	}
	return state, bindings
}

func TestLifecycleRecalculation(t *testing.T) {
	in := fixture(t)
	state, bindings := lifecycleFixture()
	before, _ := json.Marshal(in)
	initial, err := CalculateWithLifecycle(in, state, bindings)
	base, baseErr := Calculate(in)
	if err != nil || baseErr != nil || !reflect.DeepEqual(initial, base) {
		t.Fatal("initial snapshot differs", err, baseErr)
	}
	first, err := AdvanceAndCalculate(in, state, bindings, lifecycle.Event{Sequence: 1, Kind: lifecycle.GameSeconds, Amount: 60})
	if err != nil {
		t.Fatal(err)
	}
	a := first.Snapshot
	if len(first.Lifecycle.Ended) != 1 || first.Lifecycle.Ended[0].ID != "dex-effect" ||
		a.Abilities.Scores.DEX != 17 || a.Abilities.Scores.CON != 16 || a.HP.Maximum != 24 ||
		a.AC.AC != 14 || a.Checks[1].Total != 7 || a.Attacks[0].Formula[0].Flat != 6 || a.Capacities["wind"] != 3 {
		t.Fatal("incorrect independent expiration", first)
	}
	second, err := AdvanceAndCalculate(in, first.Lifecycle.State, bindings, lifecycle.Event{Sequence: 2, Kind: lifecycle.LongRest})
	if err != nil || second.Snapshot.HP.Maximum != 20 || second.Snapshot.Abilities.Scores.CON != 16 || len(second.Lifecycle.State.Active) != 0 {
		t.Fatal("incorrect second expiration", second, err)
	}
	again, err := CalculateWithLifecycle(in, second.Lifecycle.State, bindings)
	if err != nil || !reflect.DeepEqual(again, second.Snapshot) {
		t.Fatal("nonrepeatable calculation", err)
	}
	after, _ := json.Marshal(in)
	if string(before) != string(after) || state.Active[0].Triggers[0].Remaining != 60 {
		t.Fatal("input mutated")
	}
}

func TestLifecycleBindingsAndConditions(t *testing.T) {
	in := fixture(t)
	state, bindings := lifecycleFixture()
	state.Active = append(state.Active, lifecycle.Effect{ID: "ring-effect", SourceID: "ring"})
	bindings = append(bindings, EffectBinding{InstanceID: "ring-effect", SourceID: "ring", EffectID: "skill"}, EffectBinding{InstanceID: "ring-effect", SourceID: "ring", EffectID: "ac"})
	in.External["equipped"] = false
	a, err := CalculateWithLifecycle(in, state, bindings)
	if err != nil || a.Checks[0].Total != 10 || a.AC.AC != 15 {
		t.Fatal("condition ignored", a, err)
	}
	in.External["equipped"] = true
	r, err := AdvanceAndCalculate(in, state, bindings, lifecycle.Event{Sequence: 1, Kind: lifecycle.ManualEnd, Key: "ring-effect"})
	if err != nil || r.Snapshot.Checks[0].Total != 10 || r.Snapshot.AC.AC != 14 || r.Snapshot.Capacities["wind"] != 3 || len(r.Lifecycle.Ended) != 1 {
		t.Fatal("multiple contributions not removed independently", r, err)
	}
}

func TestLifecycleRejectsInvalidLinks(t *testing.T) {
	for _, change := range []func(*Input, *lifecycle.State, *[]EffectBinding){
		func(_ *Input, _ *lifecycle.State, b *[]EffectBinding) { *b = (*b)[:1] },
		func(_ *Input, _ *lifecycle.State, b *[]EffectBinding) { (*b)[0].EffectID = "missing" },
		func(_ *Input, _ *lifecycle.State, b *[]EffectBinding) { (*b)[0].SourceID = "ring" },
		func(_ *Input, _ *lifecycle.State, b *[]EffectBinding) { (*b)[0].InstanceID = "" },
		func(_ *Input, _ *lifecycle.State, b *[]EffectBinding) { *b = append(*b, (*b)[0]) },
		func(_ *Input, _ *lifecycle.State, b *[]EffectBinding) {
			*b = append(*b, EffectBinding{InstanceID: "hp-effect", SourceID: "feat", EffectID: "dex"})
		},
		func(_ *Input, s *lifecycle.State, _ *[]EffectBinding) { s.Active[0].SourceID = "ring" },
		func(i *Input, s *lifecycle.State, _ *[]EffectBinding) {
			s.Active = nil
			i.Sources[0].Effects[0].Condition = "unknown"
		},
	} {
		in := fixture(t)
		s, b := lifecycleFixture()
		change(&in, &s, &b)
		if out, err := CalculateWithLifecycle(in, s, b); err == nil || !reflect.DeepEqual(out, Snapshot{}) {
			t.Fatal("invalid links accepted", out, err)
		}
	}
}

func TestLifecycleAtomicCalculationFailure(t *testing.T) {
	in := fixture(t)
	s, b := lifecycleFixture()
	// The remaining contribution becomes invalid when the temporary capacity
	// increase expires. The failed projection must not advance the state.
	in.BaseCapacities["wind"] = 0
	in.Sources[1].Bonuses = append(in.Sources[1].Bonuses, effect.NumericEffect{ID: "penalty", Target: effect.Target{Kind: effect.ResourceCapacity, ID: "wind"}, Fixed: -1})
	s.Active = append(s.Active, lifecycle.Effect{ID: "capacity", SourceID: "ring"})
	b = append(b, EffectBinding{InstanceID: "capacity", SourceID: "ring", EffectID: "pool"})
	if _, err := CalculateWithLifecycle(in, s, b); err != nil {
		t.Fatal(err)
	}
	if out, err := AdvanceAndCalculate(in, s, b, lifecycle.Event{Sequence: 1, Kind: lifecycle.ManualEnd, Key: "capacity"}); err == nil || !reflect.DeepEqual(out, LifecycleCalculation{}) || s.Sequence != 0 || len(s.Active) != 3 {
		t.Fatal("partial result on error", out, err)
	}
}

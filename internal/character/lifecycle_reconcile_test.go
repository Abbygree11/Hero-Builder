package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
)

func transitionFixture(t *testing.T) (Input, lifecycle.State, []EffectBinding, rest.State) {
	t.Helper()
	in := fixture(t)
	s, b := lifecycleFixture()
	s.Active = append(s.Active, lifecycle.Effect{ID: "capacity", SourceID: "ring", Triggers: []lifecycle.Trigger{{Kind: lifecycle.LongRest}}})
	b = append(b, EffectBinding{InstanceID: "capacity", SourceID: "ring", EffectID: "pool"})
	current := session()
	current.HP.Maximum = 24
	current.HP.Current = 22
	current.ConstitutionModifier = 3
	current.Resources[0].Pool.State = resource.State{Capacity: 3, Remaining: 2}
	return in, s, b, current
}

func TestLifecycleReconcilePolicies(t *testing.T) {
	for _, tc := range []struct {
		hp       health.ResizeMode
		pool     resource.ResizeMode
		wantHP   int64
		wantUses int64
	}{
		{health.ClampCurrent, resource.PreserveRemaining, 20, 2},
		{health.PreserveMissing, resource.PreserveSpent, 18, 1},
	} {
		in, s, b, current := transitionFixture(t)
		before := copySession(current)
		event := lifecycle.Event{Sequence: 1, Kind: lifecycle.LongRest}
		policies := ResizePolicies{HP: hpMode(tc.hp), Resources: map[string]resource.ResizeMode{"wind": tc.pool}}
		out, err := AdvanceAndReconcile(in, s, b, current, event, policies)
		if err != nil {
			t.Fatal(err)
		}
		if out.Session.After.HP != (health.State{Maximum: 20, Current: tc.wantHP, Temporary: 3}) ||
			out.Session.After.Resources[0].Pool.State != (resource.State{Capacity: 2, Remaining: tc.wantUses}) ||
			out.Calculation.Snapshot.HP.Maximum != 20 || out.Calculation.Snapshot.Capacities["wind"] != 2 ||
			len(out.Calculation.Lifecycle.Ended) != 2 || out.Calculation.Lifecycle.State.Sequence != 1 {
			t.Fatal("incorrect transition", out)
		}
		if !reflect.DeepEqual(out.Session.Before, before) || !reflect.DeepEqual(current, before) || s.Sequence != 0 || len(s.Active) != 3 {
			t.Fatal("input changed")
		}
		out.Session.After.Resources[0].Rules[0].Event = resource.LongRest
		out.Session.Before.Resources[0].Rules[0].Event = resource.Dawn
		if !reflect.DeepEqual(current, before) {
			t.Fatal("aliased session")
		}
	}
}

func TestLifecycleReconcileNoResize(t *testing.T) {
	in, s, b, current := transitionFixture(t)
	event := lifecycle.Event{Sequence: 1, Kind: lifecycle.GameSeconds, Amount: 60}
	out, err := AdvanceAndReconcile(in, s, b, current, event, ResizePolicies{})
	if err != nil || !reflect.DeepEqual(out.Session.After, current) || out.Calculation.Snapshot.Abilities.Scores.DEX != 17 {
		t.Fatal(out, err)
	}
	if _, err := AdvanceAndReconcile(in, s, b, current, event, ResizePolicies{HP: hpMode(health.ClampCurrent)}); err == nil {
		t.Fatal("accepted unnecessary policy")
	}
	if _, err := AdvanceAndReconcile(in, out.Calculation.Lifecycle.State, b, out.Session.After, event, ResizePolicies{}); err == nil {
		t.Fatal("accepted replay")
	}
}

func TestLifecycleReconcileIncrease(t *testing.T) {
	in, s, b, current := transitionFixture(t)
	// Expiring negative contributions increase both maxima.
	in.Sources[0].Bonuses[0].PerLevel = -2
	in.Sources[1].Bonuses[4].Fixed = -1
	current.HP.Maximum = 16
	current.HP.Current = 9
	current.Resources[0].Pool.State = resource.State{Capacity: 1, Remaining: 0}
	event := lifecycle.Event{Sequence: 1, Kind: lifecycle.LongRest}
	out, err := AdvanceAndReconcile(in, s, b, current, event, ResizePolicies{HP: hpMode(health.ClampCurrent), Resources: map[string]resource.ResizeMode{"wind": resource.PreserveRemaining}})
	if err != nil || out.Session.After.HP != (health.State{Maximum: 20, Current: 9, Temporary: 3}) || out.Session.After.Resources[0].Pool.State != (resource.State{Capacity: 2, Remaining: 0}) {
		t.Fatal("unexpected healing or recovery", out, err)
	}
}

func TestLifecycleReconcileRejects(t *testing.T) {
	for _, change := range []func(*Input, *rest.State, *ResizePolicies){
		func(_ *Input, _ *rest.State, p *ResizePolicies) { p.HP = nil },
		func(_ *Input, _ *rest.State, p *ResizePolicies) { p.Resources = nil },
		func(_ *Input, _ *rest.State, p *ResizePolicies) { p.Resources["other"] = resource.PreserveRemaining },
		func(_ *Input, s *rest.State, _ *ResizePolicies) { s.HP.Maximum++ },
		func(_ *Input, s *rest.State, _ *ResizePolicies) { s.ConstitutionModifier-- },
		func(_ *Input, s *rest.State, _ *ResizePolicies) { s.Resources[0].Pool.State.Capacity++ },
		func(i *Input, _ *rest.State, _ *ResizePolicies) {
			i.Sources[1].Bonuses = append(i.Sources[1].Bonuses, effect.NumericEffect{ID: "invalid", Target: effect.Target{Kind: effect.ResourceCapacity, ID: "missing"}, Fixed: 1})
		},
	} {
		in, s, b, current := transitionFixture(t)
		policies := ResizePolicies{HP: hpMode(health.ClampCurrent), Resources: map[string]resource.ResizeMode{"wind": resource.PreserveRemaining}}
		change(&in, &current, &policies)
		before := copySession(current)
		out, err := AdvanceAndReconcile(in, s, b, current, lifecycle.Event{Sequence: 1, Kind: lifecycle.LongRest}, policies)
		if err == nil || !reflect.DeepEqual(out, LifecycleTransition{}) || !reflect.DeepEqual(current, before) || s.Sequence != 0 {
			t.Fatal("invalid transition accepted or input changed", out, err)
		}
	}
}

package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
)

func session() rest.State {
	return rest.State{HP: health.State{Maximum: 18, Current: 10, Temporary: 3}, ConstitutionModifier: 2, Resources: []resource.Recoverable{{Pool: resource.Pool{Definition: resource.Definition{ID: "wind", SourceID: "fighter", Name: "Wind", Kind: resource.ClassFeature}, State: resource.State{Capacity: 2, Remaining: 1}}, Rules: []resource.RecoveryRule{{Event: resource.ShortRest, Mode: resource.FullRecovery}}}}}
}
func hpMode(v health.ResizeMode) *health.ResizeMode { return &v }
func TestReconcilePolicies(t *testing.T) {
	in := fixture(t)
	current := session()
	for _, tc := range []struct {
		hp               health.ResizeMode
		pool             resource.ResizeMode
		wantHP, wantUses int64
	}{
		{health.ClampCurrent, resource.PreserveRemaining, 10, 1}, {health.PreserveMissing, resource.PreserveSpent, 16, 2},
	} {
		modes := ResizePolicies{HP: hpMode(tc.hp), Resources: map[string]resource.ResizeMode{"wind": tc.pool}}
		p, e := PreviewReconcile(current, in, modes)
		if e != nil {
			t.Fatal(e)
		}
		got, e := p.Confirm(current, in)
		if e != nil {
			t.Fatal(e)
		}
		if got.HP != (health.State{Maximum: 24, Current: tc.wantHP, Temporary: 3}) || got.ConstitutionModifier != 3 || got.Resources[0].Pool.State != (resource.State{Capacity: 3, Remaining: tc.wantUses}) {
			t.Fatalf("%+v", got)
		}
		if !reflect.DeepEqual(current, session()) {
			t.Fatal("mutated current")
		}
		// The next preview does not grant more uses or HP on an unchanged maximum.
		again, e := PreviewReconcile(got, in, ResizePolicies{})
		if e != nil || !reflect.DeepEqual(again.View.After, got) {
			t.Fatal(again, e)
		}
		got.Resources[0].Rules[0].Event = resource.LongRest
		if p.View.After.Resources[0].Rules[0].Event != resource.ShortRest {
			t.Fatal("aliased result")
		}
	}
}
func TestReconcileDecreaseAndHitDice(t *testing.T) {
	in := fixture(t)
	in.Sources = nil
	in.BaseCapacities["hd"] = 1
	s := session()
	s.HP = health.State{Maximum: 24, Current: 22, Temporary: 5}
	s.Resources[0].Pool.State = resource.State{Capacity: 3, Remaining: 3}
	s.HitDice = []rest.HitDicePool{{Pool: resource.Pool{Definition: resource.Definition{ID: "hd", SourceID: "fighter", Name: "Hit dice", Kind: resource.HitDie}, State: resource.State{Capacity: 2, Remaining: 1}}, Sides: 10}}
	p, e := PreviewReconcile(s, in, ResizePolicies{HP: hpMode(health.ClampCurrent), Resources: map[string]resource.ResizeMode{"wind": resource.PreserveRemaining, "hd": resource.PreserveSpent}})
	if e != nil {
		t.Fatal(e)
	}
	got, e := p.Confirm(s, in)
	if e != nil || got.HP != (health.State{Maximum: 18, Current: 18, Temporary: 5}) || got.HitDice[0].Pool.State != (resource.State{Capacity: 1, Remaining: 0}) || got.Resources[0].Pool.State != (resource.State{Capacity: 2, Remaining: 2}) {
		t.Fatal(got, e)
	}
}
func TestReconcileRejects(t *testing.T) {
	modes := func() ResizePolicies {
		return ResizePolicies{HP: hpMode(health.ClampCurrent), Resources: map[string]resource.ResizeMode{"wind": resource.PreserveRemaining}}
	}
	for _, change := range []func(*rest.State, *Input, *ResizePolicies){
		func(s *rest.State, i *Input, m *ResizePolicies) { m.HP = nil }, func(s *rest.State, i *Input, m *ResizePolicies) { m.Resources = nil }, func(s *rest.State, i *Input, m *ResizePolicies) { m.Resources["other"] = 0 }, func(s *rest.State, i *Input, m *ResizePolicies) { m.HP = hpMode(99) }, func(s *rest.State, i *Input, m *ResizePolicies) { m.Resources["wind"] = 99 }, func(s *rest.State, i *Input, m *ResizePolicies) { s.HP.Current = 99 }, func(s *rest.State, i *Input, m *ResizePolicies) { s.Resources = append(s.Resources, s.Resources[0]) }, func(s *rest.State, i *Input, m *ResizePolicies) { s.Resources[0].Pool.Definition.ID = "other" }, func(s *rest.State, i *Input, m *ResizePolicies) { i.BaseCapacities["other"] = 1 }, func(s *rest.State, i *Input, m *ResizePolicies) { i.External = nil }, func(s *rest.State, i *Input, m *ResizePolicies) {
			s.Resources[0].Rules = append(s.Resources[0].Rules, s.Resources[0].Rules[0])
		}, func(s *rest.State, i *Input, m *ResizePolicies) {
			s.Resources[0].Pool.Definition.Kind = resource.HitDie
		}, func(s *rest.State, i *Input, m *ResizePolicies) { s.Resources[0].Pool.State.Capacity = 3 }, func(s *rest.State, i *Input, m *ResizePolicies) { s.HP.Maximum = 24 },
	} {
		s, i, m := session(), fixture(t), modes()
		change(&s, &i, &m)
		p, e := PreviewReconcile(s, i, m)
		if e == nil || !reflect.DeepEqual(p, ResizePlan{}) {
			t.Fatalf("accepted %+v", p)
		}
	}
	s, i, m := session(), fixture(t), modes()
	p, e := PreviewReconcile(s, i, m)
	if e != nil {
		t.Fatal(e)
	}
	// Private policy and state snapshots must not alias public/input data.
	*m.HP = health.PreserveMissing
	m.Resources["wind"] = resource.PreserveSpent
	got, e := p.Confirm(s, i)
	if e != nil || got.HP.Current != 10 || got.Resources[0].Pool.State.Remaining != 1 {
		t.Fatal(got, e)
	}
	s.HP.Current--
	if _, e = p.Confirm(s, i); e == nil {
		t.Fatal("stale HP")
	}
	s = session()
	i.HPAdjustment = 1
	if _, e = p.Confirm(s, i); e == nil {
		t.Fatal("stale maximum")
	}
	i = fixture(t)
	p.View.After.Resources[0].Rules[0].Event = resource.LongRest
	if _, e = p.Confirm(s, i); e == nil {
		t.Fatal("tampered view")
	}
	if _, e = (ResizePlan{}).Confirm(s, i); e == nil {
		t.Fatal("zero plan")
	}
}

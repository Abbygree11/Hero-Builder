package resource

import (
	"encoding/json"
	"math"
	"testing"
)

func TestDefinition(t *testing.T) {
	for _, k := range []Kind{SpellSlot, PactSlot, ClassFeature, HitDie, ItemCharge, Custom} {
		d := Definition{ID: "pool.1", SourceID: "source.1", Name: "Ресурс", Kind: k}
		if err := d.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range []Definition{{}, {ID: " pool", SourceID: "s", Name: "n", Kind: Custom}, {ID: "pool", SourceID: "", Name: "n", Kind: Custom}, {ID: "pool", SourceID: "s", Name: " ", Kind: Custom}, {ID: "pool", SourceID: "s", Name: "n", Kind: "unknown"}} {
		if d.Validate() == nil {
			t.Errorf("invalid definition accepted: %+v", d)
		}
	}
}

func TestOperations(t *testing.T) {
	s := State{Capacity: 7, Remaining: 4}
	for _, tc := range []struct {
		amount int64
		want   State
	}{{0, s}, {1, State{7, 3}}, {4, State{7, 0}}} {
		if got, e := s.Spend(tc.amount); e != nil || got != tc.want {
			t.Errorf("spend %d: %+v %v", tc.amount, got, e)
		}
	}
	for _, tc := range []struct {
		amount int64
		want   State
	}{{0, s}, {2, State{7, 6}}, {4, State{7, 7}}, {math.MaxInt64, State{7, 7}}} {
		if got, e := s.Restore(tc.amount); e != nil || got != tc.want {
			t.Errorf("restore %d: %+v %v", tc.amount, got, e)
		}
	}
	for _, n := range []int64{0, 6, 7} {
		if got, e := s.SetRemaining(n); e != nil || got != (State{7, n}) {
			t.Errorf("set: %+v %v", got, e)
		}
	}
	if s != (State{7, 4}) {
		t.Fatal("mutated original")
	}
}

func TestResize(t *testing.T) {
	s := State{7, 4}
	for _, tc := range []struct {
		capacity int64
		mode     ResizeMode
		want     State
	}{{10, PreserveRemaining, State{10, 4}}, {2, PreserveRemaining, State{2, 2}}, {10, PreserveSpent, State{10, 7}}, {2, PreserveSpent, State{2, 0}}, {0, PreserveSpent, State{}}, {0, PreserveRemaining, State{}}, {math.MaxInt64, PreserveSpent, State{math.MaxInt64, math.MaxInt64 - 3}}} {
		if got, e := s.Resize(tc.capacity, tc.mode); e != nil || got != tc.want {
			t.Errorf("resize %+v: %+v %v", tc, got, e)
		}
	}
}

func TestInvalidOperations(t *testing.T) {
	for _, s := range []State{{-1, 0}, {2, -1}, {2, 3}} {
		if s.Validate() == nil {
			t.Error("invalid state accepted")
		}
		if got, e := s.Spend(0); e == nil || got != (State{}) {
			t.Error("spend invalid state")
		}
		if got, e := s.Restore(0); e == nil || got != (State{}) {
			t.Error("restore invalid state")
		}
		if got, e := s.SetRemaining(0); e == nil || got != (State{}) {
			t.Error("set invalid state")
		}
		if got, e := s.Resize(0, PreserveSpent); e == nil || got != (State{}) {
			t.Error("resize invalid state")
		}
	}
	s := State{7, 4}
	for _, n := range []int64{-1, 5, math.MaxInt64} {
		if got, e := s.Spend(n); e == nil || got != (State{}) {
			t.Error("invalid spend")
		}
	}
	if got, e := s.Restore(-1); e == nil || got != (State{}) {
		t.Error("negative restore")
	}
	for _, n := range []int64{-1, 8} {
		if got, e := s.SetRemaining(n); e == nil || got != (State{}) {
			t.Error("invalid set")
		}
	}
	if got, e := s.Resize(-1, PreserveRemaining); e == nil || got != (State{}) {
		t.Error("negative capacity")
	}
	if got, e := s.Resize(8, ResizeMode(99)); e == nil || got != (State{}) {
		t.Error("invalid resize mode")
	}
}

func TestIndependentPoolsAndJSON(t *testing.T) {
	a := Pool{Definition: Definition{ID: "spell.1", SourceID: "spellcasting", Name: "Ячейки первого круга", Kind: SpellSlot}, State: State{4, 4}}
	b := Pool{Definition: Definition{ID: "pact.1", SourceID: "warlock", Name: "Магия договора", Kind: PactSlot}, State: State{2, 2}}
	for _, p := range []Pool{a, b} {
		if e := p.Validate(); e != nil {
			t.Fatal(e)
		}
	}
	next, e := a.State.Spend(1)
	if e != nil {
		t.Fatal(e)
	}
	a.State = next
	if b.State.Remaining != 2 {
		t.Fatal("pact changed")
	}
	data, e := json.Marshal(a)
	if e != nil {
		t.Fatal(e)
	}
	var decoded Pool
	if e = json.Unmarshal(data, &decoded); e != nil || decoded != a || decoded.Validate() != nil {
		t.Fatalf("round trip %+v %v", decoded, e)
	}
	if (Pool{Definition: a.Definition, State: State{4, 5}}).Validate() == nil {
		t.Fatal("bad state accepted")
	}
	if (Pool{State: State{0, 0}}).Validate() == nil {
		t.Fatal("bad definition accepted")
	}
}

func TestStateInvariants(t *testing.T) {
	for cap := int64(0); cap <= 20; cap++ {
		for rem := int64(0); rem <= cap; rem++ {
			s := State{cap, rem}
			for n := int64(0); n <= 30; n++ {
				r, e := s.Restore(n)
				if e != nil || r.Validate() != nil || r.Remaining != min(cap, rem+n) || r.Capacity != cap {
					t.Fatalf("restore invariant %+v %d", s, n)
				}
				r, e = s.Spend(n)
				if n > rem {
					if e == nil || r != (State{}) {
						t.Fatal("overspend")
					}
				} else if e != nil || r.Validate() != nil || r.Remaining != rem-n || r.Capacity != cap {
					t.Fatalf("spend invariant %+v %d", s, n)
				}
				r, e = s.Resize(n, PreserveSpent)
				if e != nil || r.Validate() != nil || r.Remaining != max(int64(0), n-(cap-rem)) || r.Capacity != n {
					t.Fatal("resize invariant")
				}
			}
		}
	}
}

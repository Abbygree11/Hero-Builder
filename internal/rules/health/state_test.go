package health

import (
	"encoding/json"
	"math"
	"testing"
)

func TestDamage(t *testing.T) {
	for _, tc := range []struct {
		state  State
		amount int64
		want   DamageResult
	}{
		{State{69, 38, 6}, 10, DamageResult{State{69, 34, 0}, 6, 4, 0}},
		{State{69, 38, 6}, 4, DamageResult{State{69, 38, 2}, 4, 0, 0}},
		{State{69, 38, 6}, 50, DamageResult{State{69, 0, 0}, 6, 38, 6}},
		{State{10, 0, 3}, 5, DamageResult{State{10, 0, 0}, 3, 0, 2}},
		{State{10, 10, 20}, 0, DamageResult{State{10, 10, 20}, 0, 0, 0}},
		{State{10, 10, 0}, math.MaxInt64, DamageResult{State{10, 0, 0}, 0, 10, math.MaxInt64 - 10}},
	} {
		got, err := tc.state.Damage(tc.amount)
		if err != nil || got != tc.want {
			t.Errorf("Damage(%+v,%d) = %+v, %v; want %+v", tc.state, tc.amount, got, err, tc.want)
		}
	}
}

func TestHeal(t *testing.T) {
	for _, tc := range []struct {
		state  State
		amount int64
		want   State
	}{
		{State{69, 38, 6}, 5, State{69, 43, 6}}, {State{69, 38, 6}, 100, State{69, 69, 6}},
		{State{10, 0, 3}, 2, State{10, 2, 3}}, {State{10, 10, 0}, 0, State{10, 10, 0}},
		{State{math.MaxInt64, math.MaxInt64 - 1, 0}, math.MaxInt64, State{math.MaxInt64, math.MaxInt64, 0}},
	} {
		got, err := tc.state.Heal(tc.amount)
		if err != nil || got != tc.want {
			t.Errorf("Heal: %+v %v; want %+v", got, err, tc.want)
		}
	}
}

func TestTemporaryChoice(t *testing.T) {
	s := State{10, 0, 6}
	for _, tc := range []struct {
		amount int64
		choice TemporaryChoice
		want   int64
	}{
		{9, KeepTemporary, 6}, {9, ReplaceTemporary, 9}, {2, ReplaceTemporary, 2}, {0, ReplaceTemporary, 0}, {20, ReplaceTemporary, 20},
	} {
		got, err := s.GrantTemporary(tc.amount, tc.choice)
		if err != nil || got != (State{10, 0, tc.want}) {
			t.Errorf("temporary: %+v %v", got, err)
		}
	}
}

func TestResize(t *testing.T) {
	for _, tc := range []struct {
		state   State
		maximum int64
		mode    ResizeMode
		want    State
	}{
		{State{69, 38, 6}, 80, ClampCurrent, State{80, 38, 6}},
		{State{69, 38, 6}, 30, ClampCurrent, State{30, 30, 6}},
		{State{69, 38, 6}, 80, PreserveMissing, State{80, 49, 6}},
		{State{69, 38, 6}, 30, PreserveMissing, State{30, 0, 6}},
		{State{10, 0, 3}, 20, ClampCurrent, State{20, 0, 3}},
		{State{1, 1, 0}, math.MaxInt64, PreserveMissing, State{math.MaxInt64, math.MaxInt64, 0}},
	} {
		got, err := tc.state.Resize(tc.maximum, tc.mode)
		if err != nil || got != tc.want {
			t.Errorf("Resize: %+v %v; want %+v", got, err, tc.want)
		}
	}
}

func TestInvalidStateAndOperations(t *testing.T) {
	for _, s := range []State{{0, 0, 0}, {-1, 0, 0}, {10, -1, 0}, {10, 11, 0}, {10, 0, -1}} {
		if s.Validate() == nil {
			t.Errorf("accepted %+v", s)
		}
		if got, e := s.Damage(1); e == nil || got != (DamageResult{}) {
			t.Errorf("damage invalid %+v %v", got, e)
		}
		if got, e := s.Heal(1); e == nil || got != (State{}) {
			t.Errorf("heal invalid %+v %v", got, e)
		}
		if got, e := s.GrantTemporary(1, ReplaceTemporary); e == nil || got != (State{}) {
			t.Errorf("temp invalid %+v %v", got, e)
		}
		if got, e := s.Resize(20, ClampCurrent); e == nil || got != (State{}) {
			t.Errorf("resize invalid %+v %v", got, e)
		}
	}
	s := State{10, 5, 2}
	if got, e := s.Damage(-1); e == nil || got != (DamageResult{}) {
		t.Error("negative damage accepted")
	}
	if got, e := s.Heal(-1); e == nil || got != (State{}) {
		t.Error("negative heal accepted")
	}
	if got, e := s.GrantTemporary(-1, KeepTemporary); e == nil || got != (State{}) {
		t.Error("negative temp accepted")
	}
	if got, e := s.GrantTemporary(1, TemporaryChoice(99)); e == nil || got != (State{}) {
		t.Error("unknown temp choice accepted")
	}
	if got, e := s.Resize(0, ClampCurrent); e == nil || got != (State{}) {
		t.Error("zero maximum accepted")
	}
	if got, e := s.Resize(20, ResizeMode(99)); e == nil || got != (State{}) {
		t.Error("unknown resize mode accepted")
	}
}

func TestStateRoundTrip(t *testing.T) {
	s := State{69, 38, 6}
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var got State
	if err = json.Unmarshal(data, &got); err != nil || got != s || got.Validate() != nil {
		t.Fatalf("roundtrip: %+v %v", got, err)
	}
}

func TestStateInvariants(t *testing.T) {
	for maximum := int64(1); maximum <= 12; maximum++ {
		for current := int64(0); current <= maximum; current++ {
			for temporary := int64(0); temporary <= 12; temporary++ {
				s := State{maximum, current, temporary}
				for amount := int64(0); amount <= 30; amount++ {
					d, e := s.Damage(amount)
					if e != nil || d.State.Validate() != nil || d.TemporaryLost+d.CurrentLost+d.Excess != amount || d.State.Current != current-d.CurrentLost || d.State.Temporary != temporary-d.TemporaryLost || d.State.Maximum != maximum {
						t.Fatalf("damage invariant: %+v %d %+v %v", s, amount, d, e)
					}
					h, e := s.Heal(amount)
					if e != nil || h.Validate() != nil || h.Current != min(maximum, current+amount) || h.Temporary != temporary || h.Maximum != maximum {
						t.Fatalf("heal invariant: %+v %d %+v %v", s, amount, h, e)
					}
				}
			}
		}
	}
}

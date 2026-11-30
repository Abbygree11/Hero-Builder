package lifecycle

import (
	"math"
	"reflect"
	"testing"
)

func fixture() State {
	return State{Active: []Effect{
		{ID: "spell-a", SourceID: "spell", Triggers: []Trigger{{Kind: GameSeconds, Remaining: 600}, {Kind: ConcentrationLost, Key: "cast-a"}}},
		{ID: "spell-b", SourceID: "spell", Triggers: []Trigger{{Kind: GameSeconds, Remaining: 1200}, {Kind: ConcentrationLost, Key: "cast-b"}}},
		{ID: "turn", SourceID: "feature", Triggers: []Trigger{{Kind: TurnEnd, Key: "actor-a", Remaining: 2}}},
		{ID: "permanent", SourceID: "feature"},
		{ID: "round", SourceID: "feature", Triggers: []Trigger{{Kind: Rounds, Remaining: 3}}},
		{ID: "rest", SourceID: "item", Triggers: []Trigger{{Kind: LongRest}}},
		{ID: "condition", SourceID: "item", Triggers: []Trigger{{Kind: ConditionEnded, Key: "condition-a"}}},
	}}
}

func advance(t *testing.T, s State, kind Kind, key string, amount int64) Result {
	t.Helper()
	r, err := Advance(s, Event{Sequence: s.Sequence + 1, Kind: kind, Key: key, Amount: amount})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestIndependentExpiration(t *testing.T) {
	s := fixture()
	r := advance(t, s, GameSeconds, "", 599)
	if len(r.Ended) != 0 || r.State.Active[0].Triggers[0].Remaining != 1 || s.Active[0].Triggers[0].Remaining != 600 {
		t.Fatal(r)
	}
	r = advance(t, r.State, ConcentrationLost, "cast-a", 0)
	if !reflect.DeepEqual(r.Ended, []Ended{{ID: "spell-a", SourceID: "spell", Reason: ConcentrationLost, Key: "cast-a"}}) || r.State.Active[0].ID != "spell-b" {
		t.Fatal(r)
	}
	r = advance(t, r.State, GameSeconds, "", 601)
	if len(r.Ended) != 1 || r.Ended[0].ID != "spell-b" {
		t.Fatal(r)
	}
	r = advance(t, r.State, ManualEnd, "permanent", 0)
	if len(r.Ended) != 1 || r.Ended[0].ID != "permanent" {
		t.Fatal(r)
	}
}

func TestScopedEvents(t *testing.T) {
	s := fixture()
	r := advance(t, s, TurnEnd, "actor-b", 1)
	if len(r.Ended) != 0 || r.State.Active[2].Triggers[0].Remaining != 2 {
		t.Fatal(r)
	}
	r = advance(t, r.State, TurnStart, "actor-a", 1)
	r = advance(t, r.State, TurnEnd, "actor-a", 1)
	if len(r.Ended) != 0 || r.State.Active[2].Triggers[0].Remaining != 1 {
		t.Fatal(r)
	}
	r = advance(t, r.State, TurnEnd, "actor-a", 1)
	if len(r.Ended) != 1 || r.Ended[0].ID != "turn" {
		t.Fatal(r)
	}
	r = advance(t, r.State, ShortRest, "", 0)
	if len(r.Ended) != 0 {
		t.Fatal(r)
	}
	r = advance(t, r.State, LongRest, "", 0)
	if len(r.Ended) != 1 || r.Ended[0].ID != "rest" {
		t.Fatal(r)
	}
	r = advance(t, r.State, Rounds, "", 3)
	if len(r.Ended) != 1 || r.Ended[0].ID != "round" {
		t.Fatal(r)
	}
	r = advance(t, r.State, ConditionEnded, "condition-a", 0)
	if len(r.Ended) != 1 || r.Ended[0].ID != "condition" {
		t.Fatal(r)
	}
}

func TestSharedConcentrationAndTimeBoundary(t *testing.T) {
	s := fixture()
	s.Active[1].Triggers[1].Key = "cast-a"
	r := advance(t, s, ConcentrationLost, "cast-a", 0)
	if len(r.Ended) != 2 || r.Ended[0].ID != "spell-a" || r.Ended[1].ID != "spell-b" {
		t.Fatal(r)
	}
	r = advance(t, s, GameSeconds, "", math.MaxInt64)
	if len(r.Ended) != 2 || r.State.Sequence != 1 {
		t.Fatal(r)
	}
}

func TestInvalidEventsAndState(t *testing.T) {
	s := fixture()
	for _, e := range []Event{
		{Sequence: 0, Kind: GameSeconds, Amount: 1},
		{Sequence: 2, Kind: GameSeconds, Amount: 1},
		{Sequence: 1, Kind: GameSeconds, Amount: 0},
		{Sequence: 1, Kind: Rounds, Amount: -1},
		{Sequence: 1, Kind: TurnEnd, Key: "actor-a", Amount: 2},
		{Sequence: 1, Kind: ConcentrationLost},
		{Sequence: 1, Kind: LongRest, Amount: 1},
		{Sequence: 1, Kind: ManualEnd, Key: "missing"},
		{Sequence: 1, Kind: "unknown"},
	} {
		if r, err := Advance(s, e); err == nil || !reflect.DeepEqual(r, Result{}) {
			t.Fatal("invalid event accepted", e, r)
		}
	}
	for _, change := range []func(*State){
		func(s *State) { s.Sequence = -1 },
		func(s *State) { s.Sequence = math.MaxInt64 },
		func(s *State) { s.Active[1].ID = s.Active[0].ID },
		func(s *State) { s.Active[0].SourceID = "" },
		func(s *State) { s.Active[0].Triggers[0].Remaining = 0 },
		func(s *State) { s.Active[0].Triggers[1].Remaining = 1 },
		func(s *State) { s.Active[0].Triggers = append(s.Active[0].Triggers, s.Active[0].Triggers[0]) },
		func(s *State) { s.Active[0].Triggers[0].Kind = ManualEnd },
	} {
		bad := fixture()
		change(&bad)
		if r, err := Advance(bad, Event{Sequence: 1, Kind: GameSeconds, Amount: 1}); err == nil || !reflect.DeepEqual(r, Result{}) {
			t.Fatal("invalid state accepted", bad)
		}
	}
	r := advance(t, s, GameSeconds, "", 1)
	if _, err := Advance(r.State, Event{Sequence: 1, Kind: GameSeconds, Amount: 1}); err == nil {
		t.Fatal("replayed event accepted")
	}
	r.State.Active[0].Triggers[0].Remaining = 999
	if s.Active[0].Triggers[0].Remaining != 600 {
		t.Fatal("aliased triggers")
	}
}

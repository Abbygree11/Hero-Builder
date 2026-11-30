package critical

import (
	"encoding/json"
	"reflect"
	"testing"
)

func e(id string, op Operation, value int) Effect {
	return Effect{Key: Key{SourceID: "source", EffectID: id}, Name: id, Operation: op, Value: value}
}
func TestComposition(t *testing.T) {
	effects := []Effect{e("set", Set, 19), e("minus1", Reduce, 1), e("minus2", Reduce, 2)}
	a, err := Resolve(20, effects, Context{}, nil)
	if err != nil || !a.Complete || a.Threshold != 16 {
		t.Fatal(a, err)
	}
	effects[0], effects[2] = effects[2], effects[0]
	b, err := Resolve(20, effects, Context{}, nil)
	if err != nil || !reflect.DeepEqual(a, b) {
		t.Fatal(b, err)
	}
	r, err := Resolve(20, []Effect{e("a", Expand, 19), e("b", Expand, 18)}, Context{}, nil)
	if err != nil || !r.Complete || r.Threshold != 18 {
		t.Fatal(r, err)
	}
	for _, n := range []int{1, 15, 16, 20} {
		yes, err := a.IsCritical(n)
		if err != nil || yes != (n >= 16) {
			t.Fatal(n, yes, err)
		}
	}
}
func TestConflictAndSelection(t *testing.T) {
	a, b, c := e("a", Reduce, 1), e("b", Reduce, 2), e("independent", Reduce, 3)
	a.Group, b.Group = "exclusive", "exclusive"
	effects := []Effect{a, b, c}
	r, err := Resolve(20, effects, Context{}, nil)
	if err != nil || r.Complete || r.Threshold != 17 || len(r.Conflicts) != 1 || len(r.Conflicts[0].Keys) != 2 {
		t.Fatal(r, err)
	}
	if _, err = r.IsCritical(20); err == nil {
		t.Fatal("accepted provisional result")
	}
	r, err = Resolve(20, effects, Context{}, []Key{a.Key})
	if err != nil || !r.Complete || r.Threshold != 15 {
		t.Fatal(r, err)
	}
	a.Group, b.Group = "", ""
	a.Operation, b.Operation = Set, Set
	a.Value, b.Value = 19, 18
	r, err = Resolve(20, []Effect{a, b, c}, Context{}, nil)
	if err != nil || r.Complete || r.Threshold != 17 || r.Conflicts[0].Rule != "different_sets" {
		t.Fatal(r, err)
	}
	b.Value = 19
	r, err = Resolve(20, []Effect{a, b, c}, Context{}, nil)
	if err != nil || !r.Complete || r.Threshold != 16 {
		t.Fatal(r, err)
	}
}
func TestContext(t *testing.T) {
	a := e("a", Reduce, 2)
	a.Condition = "active"
	a.Scope = Scope{ItemID: "item", ActionID: "attack", OriginID: "echo"}
	c := Context{Scope: a.Scope, Facts: map[string]bool{"active": true}}
	r, err := Resolve(20, []Effect{a}, c, nil)
	if err != nil || !r.Complete || r.Threshold != 18 {
		t.Fatal(r, err)
	}
	c.Scope.OriginID = "self"
	r, err = Resolve(20, []Effect{a}, c, nil)
	if err != nil || !r.Complete || r.Threshold != 20 || r.Contributions[0].Status != Inactive {
		t.Fatal(r, err)
	}
	c.Facts = nil
	if _, err = Resolve(20, []Effect{a}, c, nil); err == nil {
		t.Fatal("unknown condition")
	}
	data, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var b Effect
	if err = json.Unmarshal(data, &b); err != nil || !reflect.DeepEqual(a, b) {
		t.Fatal(b, err)
	}
}
func TestInvalidAndBounds(t *testing.T) {
	a := e("a", Reduce, 19)
	r, err := Resolve(20, []Effect{a}, Context{}, nil)
	if err != nil || r.Complete || r.Threshold != 1 || r.Conflicts[0].Rule != "out_of_bounds" {
		t.Fatal(r, err)
	}
	r, err = Resolve(2, nil, Context{}, nil)
	if err != nil || !r.Complete || r.Threshold != 2 {
		t.Fatal(r, err)
	}
	for _, n := range []int{0, 21} {
		if _, err = r.IsCritical(n); err == nil {
			t.Fatal(n)
		}
	}
	for _, tc := range []struct {
		base    int
		effects []Effect
		exclude []Key
	}{
		{1, nil, nil}, {21, nil, nil}, {20, []Effect{a, a}, nil}, {20, []Effect{e("a", Set, 1)}, nil}, {20, []Effect{e("a", Reduce, 0)}, nil}, {20, []Effect{e("a", "bad", 2)}, nil}, {20, nil, []Key{a.Key}}, {20, []Effect{a}, []Key{a.Key, a.Key}},
	} {
		r, err := Resolve(tc.base, tc.effects, Context{}, tc.exclude)
		if err == nil || !reflect.DeepEqual(r, Result{}) {
			t.Fatal(r, err)
		}
	}
}

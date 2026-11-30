package effect

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
)

func TestAbilityOperations(t *testing.T) {
	for _, tc := range []struct {
		op                  Operation
		amount, start, want int
	}{
		{Add, 2, 10, 12}, {Set, 19, 20, 19}, {Minimum, 19, 10, 19}, {Minimum, 19, 20, 20}, {Maximum, 15, 20, 15}, {Maximum, 15, 10, 10},
	} {
		base := initial()
		base.STR = tc.start
		s := []Source{{ID: "s", Name: "S", Kind: Item, Effects: []AbilityEffect{{ID: "a", Stat: STR, Operation: tc.op, Amount: tc.amount}}}}
		r, e := ResolveAbilities(base, ability.Standard, s, nil)
		if e != nil || r.Scores.STR != tc.want || r.Changes[0].Operation != tc.op || base.STR != tc.start {
			t.Fatalf("%+v %v", r, e)
		}
	}
}
func TestOperationOrder(t *testing.T) {
	base := initial()
	s := Source{ID: "s", Name: "S", Kind: Item, Effects: []AbilityEffect{{ID: "a", Stat: STR, Operation: Minimum, Amount: 19}, {ID: "b", Stat: STR, Operation: Minimum, Amount: 21}}}
	r, e := ResolveAbilities(base, ability.Standard, []Source{s}, nil)
	if e != nil || r.Scores.STR != 21 {
		t.Fatal(r, e)
	}
	s.Effects[1].Operation = Maximum
	if _, e = ResolveAbilities(base, ability.Standard, []Source{s}, nil); e == nil {
		t.Fatal("ambiguous mixed bounds")
	}
	s.Effects[1].Priority = 1
	s.Effects[1].Amount = 18
	r, e = ResolveAbilities(base, ability.Standard, []Source{s}, nil)
	if e != nil || r.Scores.STR != 18 {
		t.Fatal(r, e)
	}
	s.Effects[0], s.Effects[1] = s.Effects[1], s.Effects[0]
	again, e := ResolveAbilities(base, ability.Standard, []Source{s}, nil)
	if e != nil || !reflect.DeepEqual(r, again) {
		t.Fatal(again, e)
	}
	s.Effects = []AbilityEffect{{ID: "a", Stat: STR, Operation: Set, Amount: 19}, {ID: "b", Stat: STR, Operation: Set, Amount: 20}}
	if _, e = ResolveAbilities(base, ability.Standard, []Source{s}, nil); e == nil {
		t.Fatal("conflicting sets")
	}
	s.Effects[1].Amount = 19
	if _, e = ResolveAbilities(base, ability.Standard, []Source{s}, nil); e != nil {
		t.Fatal(e)
	}
}
func TestConditionsAndExclusiveGroups(t *testing.T) {
	target := Target{Kind: ArmorClass}
	s := []Source{{ID: "a", Name: "A", Kind: Item, Effects: []AbilityEffect{{ID: "str", Stat: STR, Operation: Minimum, Amount: 19, Group: "belt", When: &FactCondition{All: []string{"equipped", "attuned"}, Any: []string{"day", "night"}, None: []string{"suppressed"}}}}, Bonuses: []NumericEffect{{ID: "ac", Target: target, Fixed: 2, Group: "same", When: &FactCondition{All: []string{"equipped", "attuned"}}}}}, {ID: "b", Name: "B", Kind: Item, Effects: []AbilityEffect{{ID: "str", Stat: STR, Operation: Minimum, Amount: 21, Group: "belt", Condition: "other"}}, Bonuses: []NumericEffect{{ID: "ac", Target: target, Fixed: 3, Group: "same", Condition: "other"}, {ID: "hp", Target: Target{Kind: MaximumHP}, Fixed: 5, Group: "same"}}}}
	data, e := json.Marshal(s)
	if e != nil {
		t.Fatal(e)
	}
	var decoded []Source
	if e = json.Unmarshal(data, &decoded); e != nil || !reflect.DeepEqual(s, decoded) {
		t.Fatal(e)
	}
	facts := map[string]bool{"equipped": true, "attuned": true, "day": true}
	for _, tc := range []struct {
		facts map[string]bool
		str   int
		ac    int64
	}{{nil, 10, 0}, {facts, 19, 2}, {map[string]bool{"equipped": true, "attuned": true, "night": true, "suppressed": true}, 10, 2}, {map[string]bool{"equipped": true, "attuned": true}, 10, 2}, {map[string]bool{"other": true}, 21, 3}} {
		a, e := ResolveAbilities(initial(), ability.Standard, decoded, tc.facts)
		if e != nil || a.Scores.STR != tc.str {
			t.Fatal(a, e)
		}
		n, e := ResolveNumeric(5, decoded, tc.facts)
		if e != nil || n.Total(target) != tc.ac || n.Total(Target{Kind: MaximumHP}) != 5 {
			t.Fatal(n, e)
		}
	}
	facts["other"] = true
	if a, e := ResolveAbilities(initial(), ability.Standard, s, facts); e == nil || !reflect.DeepEqual(a, Result{}) {
		t.Fatal(a, e)
	}
	if n, e := ResolveNumeric(5, s, facts); e == nil || !reflect.DeepEqual(n, NumericResult{}) {
		t.Fatal(n, e)
	}
}
func TestInvalidOperationsAndConditions(t *testing.T) {
	for _, a := range []AbilityEffect{{ID: "a", Stat: STR, Operation: "bad", Amount: 1}, {ID: "a", Stat: STR, Operation: Set, Amount: 0}, {ID: "a", Stat: STR, Operation: Maximum, Amount: MaxScore + 1}, {ID: "a", Stat: STR, Operation: Minimum, Amount: 19, Cap: capAt(20)}, {ID: "a", Stat: STR, Amount: 1, Group: " bad"}, {ID: "a", Stat: STR, Amount: 1, When: &FactCondition{}}, {ID: "a", Stat: STR, Amount: 1, When: &FactCondition{All: []string{"x"}, None: []string{"x"}}}, {ID: "a", Stat: STR, Amount: 1, When: &FactCondition{Any: []string{" bad"}}}} {
		if _, e := ResolveAbilities(initial(), ability.Standard, []Source{{ID: "s", Name: "S", Kind: Item, Effects: []AbilityEffect{a}}}, nil); e == nil {
			t.Fatalf("accepted %+v", a)
		}
	}
}

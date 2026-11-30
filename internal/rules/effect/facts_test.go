package effect

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
)

func TestDerivedFactsAndEffects(t *testing.T) {
	nodes := []DerivedFact{{ID: "bonus", When: FactCondition{All: []string{"active"}, None: []string{"suppressed"}}}, {ID: "active", When: FactCondition{All: []string{"equipped", "attuned"}}}}
	external := map[string]bool{"equipped": true, "attuned": true, "suppressed": false}
	sources := []Source{{ID: "ring", Name: "Ring", Kind: Item, Effects: []AbilityEffect{{ID: "dex", Stat: DEX, Amount: 2, Condition: "bonus"}}, Bonuses: []NumericEffect{{ID: "ac", Target: Target{Kind: ArmorClass}, Fixed: 1, When: &FactCondition{All: []string{"bonus"}}}}}}
	for _, equipped := range []bool{true, false} {
		external["equipped"] = equipped
		r, e := ResolveFacts(external, nodes, sources)
		if e != nil || r.Values["bonus"] != equipped || len(r.Order) != 2 || r.Order[0] != "active" || r.Order[1] != "bonus" {
			t.Fatalf("%+v %v", r, e)
		}
		a, e := ResolveAbilities(initial(), ability.Standard, sources, r.Values)
		want := 17
		if equipped {
			want = 19
		}
		if e != nil || a.Scores.DEX != want {
			t.Fatal(a, e)
		}
		n, e := ResolveNumeric(5, sources, r.Values)
		var ac int64
		if equipped {
			ac = 1
		}
		if e != nil || n.Total(Target{Kind: ArmorClass}) != ac {
			t.Fatal(n, e)
		}
		if len(external) != 3 {
			t.Fatal("mutated input")
		}
		r.Values["equipped"] = !equipped
		if external["equipped"] != equipped {
			t.Fatal("alias")
		}
	}
}

func TestFactGraphDeterminism(t *testing.T) {
	nodes := []DerivedFact{{ID: "z", When: FactCondition{Any: []string{"b", "a"}}}, {ID: "b", When: FactCondition{All: []string{"x"}}}, {ID: "a", When: FactCondition{None: []string{"x"}}}}
	external := map[string]bool{"x": false}
	data, e := json.Marshal(nodes)
	if e != nil {
		t.Fatal(e)
	}
	var decoded []DerivedFact
	if e = json.Unmarshal(data, &decoded); e != nil || !reflect.DeepEqual(nodes, decoded) {
		t.Fatal(e)
	}
	a, e := ResolveFacts(external, nodes, nil)
	if e != nil || !a.Values["z"] || a.Values["b"] || !a.Values["a"] {
		t.Fatal(a, e)
	}
	decoded[0], decoded[2] = decoded[2], decoded[0]
	decoded[2].When.Any = []string{"a", "b"}
	b, e := ResolveFacts(external, decoded, nil)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal(b, e)
	}
	if !reflect.DeepEqual(a.Order, []string{"a", "b", "z"}) {
		t.Fatal(a.Order)
	}
}

func TestFactGraphErrors(t *testing.T) {
	for _, tc := range []struct {
		nodes []DerivedFact
		want  string
	}{
		{[]DerivedFact{{ID: "a", When: FactCondition{None: []string{"missing"}}}}, "unknown fact"},
		{[]DerivedFact{{ID: "a", When: FactCondition{Any: []string{"x", "missing"}}}}, "unknown fact"},
		{[]DerivedFact{{ID: "a", When: FactCondition{All: []string{"a"}}}}, "a -> a"},
		{[]DerivedFact{{ID: "a", When: FactCondition{Any: []string{"x", "b"}}}, {ID: "b", When: FactCondition{None: []string{"a"}}}}, "a -> b -> a"},
		{[]DerivedFact{{ID: "x", When: FactCondition{All: []string{"x"}}}}, "duplicate"},
		{[]DerivedFact{{ID: "a", When: FactCondition{All: []string{"x"}}}, {ID: "a", When: FactCondition{All: []string{"x"}}}}, "duplicate"},
		{[]DerivedFact{{ID: "a"}}, "invalid condition"},
		{[]DerivedFact{{ID: " a", When: FactCondition{All: []string{"x"}}}}, "invalid"},
	} {
		r, e := ResolveFacts(map[string]bool{"x": true}, tc.nodes, nil)
		if e == nil || !strings.Contains(e.Error(), tc.want) || !reflect.DeepEqual(r, FactResult{}) {
			t.Errorf("%+v %v want %q", r, e, tc.want)
		}
	}
	for _, s := range []Source{
		{ID: "s", Name: "S", Kind: Feat, Effects: []AbilityEffect{{ID: "a", Stat: DEX, Amount: 1, Condition: "missing"}}},
		{ID: "s", Name: "S", Kind: Feat, Bonuses: []NumericEffect{{ID: "a", Target: Target{Kind: MaximumHP}, Fixed: 1, Condition: "x", When: &FactCondition{None: []string{"missing"}}}}},
	} {
		r, e := ResolveFacts(map[string]bool{"x": false}, nil, []Source{s})
		if e == nil || !strings.Contains(e.Error(), "unknown fact") || !reflect.DeepEqual(r, FactResult{}) {
			t.Fatal(r, e)
		}
	}
	if _, e := ResolveFacts(map[string]bool{" ": true}, nil, nil); e == nil {
		t.Fatal("invalid external")
	}
	if _, e := ResolveFacts(nil, make([]DerivedFact, MaxFacts+1), nil); e == nil {
		t.Fatal("limit")
	}
	if _, e := ResolveFacts(nil, nil, []Source{{}}); e == nil {
		t.Fatal("invalid source")
	}
}

package damage

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
)

func TestDynamicFormula(t *testing.T) {
	f := Formula{{Type: Force, Dice: &dice.Pool{Count: 2, Sides: 8}, Flat: 5, Ability: &AbilityTerm{Stat: DEX, Coefficient: 2}}, {Type: Fire, Dice: &dice.Pool{Count: 2, Sides: 4}}}
	scores := ability.Scores{STR: 10, DEX: 18, CON: 14, INT: 16, WIS: 12, CHA: 10}
	if err := f.Validate(); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Summarize(); err == nil {
		t.Fatal("unresolved expression summarized")
	}
	for _, tc := range []struct {
		dex, flat int
		mean      int64
	}{{18, 13, 54}, {20, 15, 58}, {8, 3, 34}} {
		scores.DEX = tc.dex
		resolved, err := f.Resolve(&scores, ability.Standard)
		if err != nil {
			t.Fatal(err)
		}
		s, err := resolved.Summarize()
		if err != nil || resolved[0].Flat != tc.flat || resolved[0].Ability != nil || s.Total.MeanTwice != tc.mean || s.ByType[Fire].MeanTwice != 10 {
			t.Fatalf("%+v %+v %v", resolved, s, err)
		}
		resolved[0].Dice.Count = 99
		if f[0].Dice.Count != 2 || f[0].Flat != 5 || f[0].Ability.Coefficient != 2 {
			t.Fatal("mutated expression")
		}
	}
	data, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Formula
	if err = json.Unmarshal(data, &decoded); err != nil || !reflect.DeepEqual(f, decoded) {
		t.Fatalf("roundtrip: %+v %v", decoded, err)
	}
}

func TestEveryAbilityAndSignedTerms(t *testing.T) {
	scores := ability.Scores{STR: 8, DEX: 12, CON: 14, INT: 16, WIS: 18, CHA: 20}
	f := Formula{}
	for _, stat := range []Stat{STR, DEX, CON, INT, WIS, CHA} {
		f = append(f, Component{Type: Force, Ability: &AbilityTerm{Stat: stat, Coefficient: -2}})
	}
	r, err := f.Resolve(&scores, ability.Standard)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []int{2, -2, -4, -6, -8, -10} {
		if r[i].Flat != want {
			t.Fatalf("row %d: %+v", i, r[i])
		}
	}
	s, err := r.Summarize()
	if err != nil || s.Total.Min != -28 {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestExpressionErrorsAndLimits(t *testing.T) {
	for _, term := range []AbilityTerm{{Stat: "bad", Coefficient: 1}, {Stat: DEX, Coefficient: 0}, {Stat: DEX, Coefficient: 1001}, {Stat: DEX, Coefficient: -1001}} {
		f := Formula{{Type: Force, Ability: &term}}
		if f.Validate() == nil {
			t.Fatalf("accepted %+v", term)
		}
	}
	f := Formula{{Type: Fire, Flat: 3}, {Type: Force, Ability: &AbilityTerm{Stat: DEX, Coefficient: 1000}}}
	for _, tc := range []struct {
		s *ability.Scores
		p ability.ScorePolicy
	}{{nil, ability.Standard}, {&ability.Scores{}, ability.Standard}, {&ability.Scores{STR: 10, DEX: 31, CON: 10, INT: 10, WIS: 10, CHA: 10}, ability.Standard}, {&ability.Scores{STR: 10, DEX: math.MaxInt, CON: 10, INT: 10, WIS: 10, CHA: 10}, ability.Homebrew}, {&ability.Scores{STR: 10, DEX: 2012, CON: 10, INT: 10, WIS: 10, CHA: 10}, ability.Homebrew}} {
		if got, err := f.Resolve(tc.s, tc.p); err == nil || got != nil {
			t.Fatalf("accepted %+v %v", got, err)
		}
	}
	s := ability.Scores{STR: 10, DEX: 2010, CON: 10, INT: 10, WIS: 10, CHA: 10}
	r, e := f.Resolve(&s, ability.Homebrew)
	if e != nil || r[1].Flat != MaxFlat {
		t.Fatalf("boundary %+v %v", r, e)
	}
	f[1].Flat = 1
	if r, e = f.Resolve(&s, ability.Homebrew); e == nil || r != nil {
		t.Fatal("flat overflow")
	}
	static := Formula{{Type: Force, Flat: 5}}
	if r, e = static.Resolve(nil, ability.Standard); e != nil || !reflect.DeepEqual(r, static) {
		t.Fatalf("static %+v %v", r, e)
	}
	if r, e = (Formula{}).Resolve(nil, ability.Standard); e == nil || r != nil {
		t.Fatal("empty formula")
	}
}

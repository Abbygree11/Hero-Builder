package damage

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
)

func TestComposite(t *testing.T) {
	f := Formula{{Type: Force, Dice: &dice.Pool{Count: 2, Sides: 8}, Flat: 5}, {Type: Fire, Dice: &dice.Pool{Count: 2, Sides: 4}}}
	got, err := f.Summarize()
	if err != nil {
		t.Fatal(err)
	}
	want := Summary{Total: dice.Bounds{Min: 9, Max: 29, MeanTwice: 38}, ByType: map[Type]dice.Bounds{Force: {Min: 7, Max: 21, MeanTwice: 28}, Fire: {Min: 2, Max: 8, MeanTwice: 10}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v; want %+v", got, want)
	}
	data, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Formula
	if err = json.Unmarshal(data, &decoded); err != nil || !reflect.DeepEqual(f, decoded) {
		t.Fatalf("roundtrip %+v %v", decoded, err)
	}
}
func TestSameTypeAndFlat(t *testing.T) {
	f := Formula{{Type: Force, Dice: &dice.Pool{Count: 1, Sides: 6}}, {Type: Force, Flat: -2}, {Type: Cold, Flat: 3}}
	s, err := f.Summarize()
	if err != nil {
		t.Fatal(err)
	}
	if s.Total != (dice.Bounds{Min: 2, Max: 7, MeanTwice: 9}) || s.ByType[Force] != (dice.Bounds{Min: -1, Max: 4, MeanTwice: 3}) {
		t.Fatalf("got %+v", s)
	}
}
func TestInvalidFormula(t *testing.T) {
	for _, f := range []Formula{nil, {}, {{Type: "unknown", Flat: 1}}, {{Type: Force, Dice: &dice.Pool{Count: 0, Sides: 8}}}, {{Type: Force, Flat: 1000001}}, {{Type: Force, Flat: -1000001}}, make(Formula, 101), {{Type: Force, Flat: 3}, {Type: Fire, Dice: &dice.Pool{Count: 1, Sides: 1}}}} {
		s, err := f.Summarize()
		if err == nil || !reflect.DeepEqual(s, Summary{}) {
			t.Errorf("invalid input returned %+v, %v", s, err)
		}
	}
}
func TestStandardTypes(t *testing.T) {
	for _, typ := range []Type{Acid, Bludgeoning, Cold, Fire, Force, Lightning, Necrotic, Piercing, Poison, Psychic, Radiant, Slashing, Thunder} {
		if _, err := (Formula{{Type: typ, Flat: 1}}).Summarize(); err != nil {
			t.Errorf("%s: %v", typ, err)
		}
	}
}

package damage

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
)

func TestTypedCriticalRoll(t *testing.T) {
	f := Formula{{Type: Force, Dice: &dice.Pool{Count: 2, Sides: 8}, Flat: 8}, {Type: Fire, Dice: &dice.Pool{Count: 1, Sides: 4}, Flat: -1}, {Type: Force, Flat: 2}}
	p, e := NewRollPlan(f, true)
	if e != nil {
		t.Fatal(e)
	}
	faces := roll.Faces{Terms: map[string][]int{"damage:0": {2, 3}, "damage:0:critical": {4, 5}, "damage:1": {2}, "damage:1:critical": {3}}}
	r, e := p.Manual(faces)
	if e != nil || r.ByType[Force] != 24 || r.ByType[Fire] != 4 || r.Total != 28 {
		t.Fatal(r, e)
	}
	sequence := []int{2, 3, 4, 5, 2, 3}
	j := 0
	d, e := p.Digital(func(int) (int, error) { v := sequence[j]; j++; return v, nil })
	if e != nil || j != len(sequence) {
		t.Fatal(d, e)
	}
	d.Roll.Source = roll.ManualSource
	if !reflect.DeepEqual(r, d) {
		t.Fatal(r, d)
	}
	q := p.Request()
	q.Terms[0].Dice.Sides = 2
	q.Terms[0].Flat = 0
	f[0].Dice.Sides = 2
	again, e := p.Manual(faces)
	if e != nil || !reflect.DeepEqual(r, again) {
		t.Fatal(again, e)
	}
}
func TestNormalDamageAndInvalidRoll(t *testing.T) {
	f := Formula{{Type: Force, Dice: &dice.Pool{Count: 1, Sides: 4}, Flat: -5}}
	p, e := NewRollPlan(f, false)
	if e != nil {
		t.Fatal(e)
	}
	r, e := p.Manual(roll.Faces{Terms: map[string][]int{"damage:0": {2}}})
	if e != nil || r.Total != -3 || r.ByType[Force] != -3 {
		t.Fatal(r, e)
	}
	for _, bad := range []roll.Faces{{}, {Terms: map[string][]int{"damage:0": {5}}}, {D20: []int{20}, Terms: map[string][]int{"damage:0": {2}}}} {
		if r, e := p.Manual(bad); e == nil || !reflect.DeepEqual(r, Rolled{}) {
			t.Fatal(r, e)
		}
	}
	if _, e := (RollPlan{}).Manual(roll.Faces{}); e == nil {
		t.Fatal("zero plan")
	}
	for _, bad := range []Formula{nil, {{Type: Force, Ability: &AbilityTerm{Stat: DEX, Coefficient: 1}}}, {{Type: "bad", Flat: 1}}} {
		if _, e := NewRollPlan(bad, true); e == nil {
			t.Fatal("invalid formula")
		}
	}
}

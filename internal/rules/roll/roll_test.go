package roll

import (
	"encoding/json"
	"errors"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"reflect"
	"testing"
)

func fixture() Request {
	return Request{D20: true, Advantage: true, Terms: []Term{{ID: "base", Name: "Base", Flat: 7}, {ID: "bless", Name: "Bless", Dice: &dice.Pool{Count: 1, Sides: 4}}, {ID: "penalty", Name: "Penalty", Dice: &dice.Pool{Count: 2, Sides: 6}, Subtract: true}}}
}
func TestEquivalent(t *testing.T) {
	q := fixture()
	f := Faces{D20: []int{7, 18}, Terms: map[string][]int{"bless": {3}, "penalty": {2, 4}}}
	a, e := Manual(q, f)
	if e != nil || a.Natural != 18 || a.Selected != 1 || a.Total != 22 {
		t.Fatal(a, e)
	}
	seq := []int{7, 18, 3, 2, 4}
	sides := []int{20, 20, 4, 6, 6}
	i := 0
	b, e := Digital(q, func(s int) (int, error) {
		if i >= len(seq) || s != sides[i] {
			t.Fatal("unexpected call", s)
		}
		v := seq[i]
		i++
		return v, nil
	})
	if e != nil || i != 5 || b.Source != DigitalSource {
		t.Fatal(b, e)
	}
	b.Source = ManualSource
	if !reflect.DeepEqual(a, b) {
		t.Fatal(a, b)
	}
	f.D20[1] = 1
	f.Terms["bless"][0] = 1
	q.Terms[1].Dice.Sides = 10
	if a.D20[1] != 18 || a.Terms[1].Faces[0] != 3 || a.Terms[1].Sides != 4 {
		t.Fatal("aliased input")
	}
	data, e := json.Marshal(a)
	if e != nil {
		t.Fatal(e)
	}
	var decoded Result
	if e = json.Unmarshal(data, &decoded); e != nil || !reflect.DeepEqual(a, decoded) {
		t.Fatal(decoded, e)
	}
}
func TestD20Modes(t *testing.T) {
	for _, tc := range []struct {
		adv, dis       bool
		faces          []int
		natural, index int
	}{{false, false, []int{1}, 1, 0}, {true, false, []int{18, 7}, 18, 0}, {false, true, []int{18, 7}, 7, 1}, {true, true, []int{20}, 20, 0}, {true, false, []int{8, 8}, 8, 0}} {
		r, e := Manual(Request{D20: true, Advantage: tc.adv, Disadvantage: tc.dis}, Faces{D20: tc.faces})
		if e != nil || r.Natural != tc.natural || r.Selected != tc.index || r.Total != int64(tc.natural) {
			t.Fatal(r, e)
		}
	}
}
func TestGenericAndCheck(t *testing.T) {
	r, e := Manual(Request{Terms: []Term{{ID: "dice", Name: "Dice", Dice: &dice.Pool{Count: 2, Sides: 8}, Flat: 5}}}, Faces{Terms: map[string][]int{"dice": {3, 8}}})
	if e != nil || r.Total != 16 || r.Natural != 0 || r.Selected != -1 {
		t.Fatal(r, e)
	}
	c := check.Result{Total: 13, Advantage: true, Contributions: []check.Contribution{{ID: "ability", Name: "INT", Value: 3}, {ID: "proficiency", Name: "PB", Value: 8}, {ID: "manual", Name: "Manual", Value: 2}}}
	q, e := FromCheck(c, []Term{{ID: "bonus", Name: "Bonus", Dice: &dice.Pool{Count: 1, Sides: 4}}})
	if e != nil {
		t.Fatal(e)
	}
	r, e = Manual(q, Faces{D20: []int{1, 12}, Terms: map[string][]int{"bonus": {4}}})
	if e != nil || r.Total != 29 || r.Natural != 12 {
		t.Fatal(r, e)
	}
	c.Total++
	if _, e = FromCheck(c, nil); e == nil {
		t.Fatal("inconsistent check")
	}
}
func TestInvalid(t *testing.T) {
	for _, q := range []Request{{}, {Advantage: true}, {D20: true, Terms: []Term{{ID: "", Name: "x"}}}, {D20: true, Terms: []Term{{ID: "a", Name: "a"}, {ID: "a", Name: "a"}}}, {Terms: []Term{{ID: "a", Name: "a", Dice: &dice.Pool{Count: 1, Sides: 1}}}}, {Terms: []Term{{ID: "a", Name: "a", Subtract: true}}}, {Terms: []Term{{ID: "a", Name: "a", Flat: 1000001}}}} {
		called := false
		r, e := Digital(q, func(int) (int, error) { called = true; return 1, nil })
		if e == nil || called || !reflect.DeepEqual(r, Result{}) {
			t.Fatal(q, r, e)
		}
	}
	for _, f := range []Faces{{}, {D20: []int{21, 1}}, {D20: []int{1, 2}, Terms: map[string][]int{"bless": {5}, "penalty": {1, 2}}}, {D20: []int{1, 2}, Terms: map[string][]int{"bless": {1}, "penalty": {1, 2}, "extra": {1}}}, {D20: []int{1, 2}, Terms: map[string][]int{"bless": {1}, "penalty": {1}}}} {
		r, e := Manual(fixture(), f)
		if e == nil || !reflect.DeepEqual(r, Result{}) {
			t.Fatal(r, e)
		}
	}
	for _, rng := range []RNG{nil, func(int) (int, error) { return 0, errors.New("failed") }, func(s int) (int, error) { return s + 1, nil }} {
		r, e := Digital(fixture(), rng)
		if e == nil || !reflect.DeepEqual(r, Result{}) {
			t.Fatal(r, e)
		}
	}
}
func TestRandomFace(t *testing.T) {
	for _, s := range []int{2, 20, 1000} {
		for i := 0; i < 10; i++ {
			v, e := RandomFace(s)
			if e != nil || v < 1 || v > s {
				t.Fatal(v, e)
			}
		}
	}
	if _, e := RandomFace(1); e == nil {
		t.Fatal("invalid sides")
	}
}

func TestMinimumD20PreservesRawFaces(t *testing.T) {
	q := Request{D20: true, Disadvantage: true, MinimumD20: 10, Terms: []Term{{ID: "bonus", Name: "Bonus", Flat: 5}}}
	f := Faces{D20: []int{18, 3}}
	r, err := Manual(q, f)
	if err != nil || r.Natural != 3 || r.Selected != 1 || r.EffectiveD20 != 10 || r.Total != 15 {
		t.Fatal(r, err)
	}
	replayed, err := Replay(q, RecordedFaces(r), ManualSource)
	if err != nil || !reflect.DeepEqual(r, replayed) {
		t.Fatal("minimum replay", replayed, err)
	}
	r, err = Manual(q, Faces{D20: []int{18, 14}})
	if err != nil || r.Natural != 14 || r.EffectiveD20 != 0 || r.Total != 19 {
		t.Fatal("unaffected face", r, err)
	}
	q.MinimumD20 = 21
	if _, err := Manual(q, f); err == nil {
		t.Fatal("invalid floor accepted")
	}
}

func TestMinimumTotalAfterAllModifiers(t *testing.T) {
	q := Request{D20: true, MinimumD20: 10, MinimumTotal: 20, Terms: []Term{{ID: "penalty", Name: "Penalty", Flat: -3}}}
	f := Faces{D20: []int{2}}
	r, err := Manual(q, f)
	if err != nil || r.Natural != 2 || r.EffectiveD20 != 10 || r.Total != 20 || r.MinimumTotalAdjustment != 13 {
		t.Fatal(r, err)
	}
	digital, err := Digital(q, func(int) (int, error) { return 2, nil })
	if err != nil || digital.Total != r.Total || digital.MinimumTotalAdjustment != r.MinimumTotalAdjustment {
		t.Fatal(digital, err)
	}
	replayed, err := Replay(q, RecordedFaces(r), ManualSource)
	if err != nil || !reflect.DeepEqual(r, replayed) {
		t.Fatal(replayed, err)
	}
	q.Terms[0].Flat = 5
	r, err = Manual(q, Faces{D20: []int{19}})
	if err != nil || r.Total != 24 || r.MinimumTotalAdjustment != 0 {
		t.Fatal(r, err)
	}
	q.D20 = false
	if _, err := Manual(q, Faces{}); err == nil {
		t.Fatal("minimum without d20 accepted")
	}
}

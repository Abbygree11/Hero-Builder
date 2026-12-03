package armor

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"testing"
)

func scores(dex int) ability.Scores {
	return ability.Scores{STR: 10, DEX: dex, CON: 14, INT: 16, WIS: 12, CHA: 10}
}
func ptr(v int) *int { return &v }
func TestFormulas(t *testing.T) {
	for _, tc := range []struct {
		f    Formula
		dex  int
		want int64
	}{
		{Unarmored(), 18, 14}, {Formula{Base: 12, Terms: []Term{{Stat: DEX}}}, 18, 16}, {Formula{Base: 14, Terms: []Term{{Stat: DEX, Cap: ptr(2)}}}, 18, 16}, {Formula{Base: 14, Terms: []Term{{Stat: DEX, Cap: ptr(2)}}}, 8, 13}, {Formula{Base: 18}, 8, 18}, {Formula{Base: 10, Terms: []Term{{Stat: DEX}, {Stat: CON}}}, 18, 16},
	} {
		got, e := tc.f.Evaluate(scores(tc.dex), ability.Standard)
		if e != nil || got != tc.want {
			t.Fatalf("%+v %v", got, e)
		}
	}
}
func TestSelection(t *testing.T) {
	bases := []Base{{ID: "normal", Formula: Unarmored(), Requirement: NoArmor}, {ID: "alternative", Formula: Formula{Base: 10, Terms: []Term{{Stat: DEX}, {Stat: CON}}}, Requirement: NoArmor, NoShield: true}}
	bonuses := []Bonus{{ID: "manual", Value: 1, Requirement: AnyArmor}, {ID: "song", Value: 3, Requirement: NoArmor, NoShield: true}}
	r, e := Calculate(scores(18), ability.Standard, Context{}, bases, "alternative", bonuses)
	if e != nil || r.AC != 20 || len(r.Bonuses) != 2 {
		t.Fatalf("%+v %v", r, e)
	}
	c := Context{ShieldBonus: ptr(2), ShieldTrained: true}
	r, e = Calculate(scores(18), ability.Standard, c, bases, "normal", bonuses)
	if e != nil || r.AC != 17 {
		t.Fatalf("%+v %v", r, e)
	}
	c.ShieldTrained = false
	r, e = Calculate(scores(18), ability.Standard, c, bases, "normal", bonuses)
	if e != nil || r.AC != 15 {
		t.Fatalf("untrained %+v %v", r, e)
	}
	if _, e = Calculate(scores(18), ability.Standard, c, bases, "alternative", bonuses); e == nil {
		t.Fatal("shield incompatible")
	}
}
func TestInvalid(t *testing.T) {
	for _, f := range []Formula{{Base: -1}, {Base: 1001}, {Terms: []Term{{Stat: "bad"}}}, {Terms: []Term{{Stat: DEX}, {Stat: DEX}}}, {Terms: []Term{{Stat: DEX, Cap: ptr(1001)}}}} {
		if f.Validate() == nil {
			t.Fatal("invalid formula")
		}
	}
	b := Base{ID: "normal", Formula: Unarmored(), Requirement: NoArmor}
	for _, tc := range []struct {
		c       Context
		b       []Base
		id      string
		bonuses []Bonus
	}{{Context{WearingArmor: true}, []Base{b}, "normal", nil}, {Context{}, []Base{b, b}, "normal", nil}, {Context{}, []Base{b}, "missing", nil}, {Context{ShieldBonus: ptr(-1)}, []Base{b}, "normal", nil}, {Context{}, []Base{b}, "normal", []Bonus{{ID: "normal", Requirement: AnyArmor}}}, {Context{}, []Base{b}, "normal", []Bonus{{ID: "bad", Requirement: "bad"}}}} {
		if _, e := Calculate(scores(18), ability.Standard, tc.c, tc.b, tc.id, tc.bonuses); e == nil {
			t.Fatal("invalid selection")
		}
	}
}

func TestCappedBonus(t *testing.T) {
	for _, tc := range []struct {
		base int64
		want int64
	}{
		{12, 17},
		{19, 21},
		{21, 21},
		{25, 25},
	} {
		before := Result{Base: Contribution{ID: "base", Value: tc.base}, AC: tc.base}
		after, err := before.WithCappedBonus("test", 5, 21)
		if err != nil || after.AC != tc.want || after.Bonuses[0].Value != tc.want-tc.base || before.AC != tc.base || len(before.Bonuses) != 0 {
			t.Fatal(tc, after, err)
		}
		if _, err := after.WithCappedBonus("test", 5, 21); err == nil {
			t.Fatal("duplicate capped bonus accepted")
		}
	}
}

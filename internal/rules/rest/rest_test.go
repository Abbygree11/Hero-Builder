package rest

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

func pool(id string, kind resource.Kind, capacity, remaining int64) resource.Pool {
	return resource.Pool{Definition: resource.Definition{ID: id, SourceID: id, Name: id, Kind: kind}, State: resource.State{Capacity: capacity, Remaining: remaining}}
}
func fixture() State {
	return State{HP: health.State{Maximum: 69, Current: 38, Temporary: 6}, ConstitutionModifier: 2,
		HitDice: []HitDicePool{{Pool: pool("fighter", resource.HitDie, 5, 3), Sides: 10}, {Pool: pool("wizard", resource.HitDie, 3, 1), Sides: 6}},
		Resources: []resource.Recoverable{
			{Pool: pool("wind", resource.ClassFeature, 3, 0), Rules: []resource.RecoveryRule{{Event: resource.ShortRest, Mode: resource.FixedRecovery, Amount: 1}, {Event: resource.LongRest, Mode: resource.FullRecovery}}},
			{Pool: pool("spell", resource.SpellSlot, 4, 1), Rules: []resource.RecoveryRule{{Event: resource.LongRest, Mode: resource.FullRecovery}}},
			{Pool: pool("ring", resource.ItemCharge, 7, 2), Rules: []resource.RecoveryRule{{Event: resource.Dawn, Mode: resource.RolledRecovery, Dice: dice.Pool{Count: 1, Sides: 4}}}},
		}}
}
func TestShortRest(t *testing.T) {
	s := fixture()
	before, _ := json.Marshal(s)
	p, e := Preview(s, resource.ShortRest, []HitDieRoll{{PoolID: "fighter", Face: 7}, {PoolID: "wizard", Face: 3}}, nil)
	if e != nil {
		t.Fatal(e)
	}
	if p.View.AfterHP.Current != 52 || p.View.AfterHP.Temporary != 6 || len(p.View.Rolls) != 2 || p.View.Rolls[0].Healed != 9 || p.View.Rolls[1].Healed != 5 {
		t.Fatalf("preview %+v", p.View)
	}
	next, e := p.Confirm(s)
	if e != nil {
		t.Fatal(e)
	}
	if next.HitDice[0].Pool.State.Remaining != 2 || next.HitDice[1].Pool.State.Remaining != 0 || next.Resources[0].Pool.State.Remaining != 1 || next.Resources[1].Pool.State.Remaining != 1 || next.Resources[2].Pool.State.Remaining != 2 {
		t.Fatalf("result %+v", next)
	}
	after, _ := json.Marshal(s)
	if string(before) != string(after) {
		t.Fatal("input mutated")
	}
	if _, e = p.Confirm(next); e == nil {
		t.Fatal("accepted stale plan")
	}
}
func TestLongRest(t *testing.T) {
	s := fixture()
	p, e := Preview(s, resource.LongRest, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	next, e := p.Confirm(s)
	if e != nil {
		t.Fatal(e)
	}
	if next.HP != (health.State{Maximum: 69, Current: 69}) || next.HitDice[0].Pool.State.Remaining != 5 || next.HitDice[1].Pool.State.Remaining != 3 || next.Resources[0].Pool.State.Remaining != 3 || next.Resources[1].Pool.State.Remaining != 4 || next.Resources[2].Pool.State.Remaining != 2 {
		t.Fatalf("result %+v", next)
	}
	if p.View.HitDice[0].Restored != 2 || p.View.HitDice[1].Restored != 2 {
		t.Fatal("wrong breakdown")
	}
}
func TestMinimumAndCap(t *testing.T) {
	s := fixture()
	s.HP.Current = 67
	s.ConstitutionModifier = -5
	p, e := Preview(s, resource.ShortRest, []HitDieRoll{{"fighter", 1}, {"fighter", 10}, {"fighter", 1}}, nil)
	if e != nil {
		t.Fatal(e)
	}
	if p.View.AfterHP.Current != 69 || p.View.Rolls[0].Potential != 1 || p.View.Rolls[1].Potential != 5 || p.View.Rolls[1].Healed != 1 || p.View.Rolls[2].Healed != 0 || p.View.HitDice[0].Spent != 3 {
		t.Fatalf("%+v", p.View)
	}
}
func TestInvalidRest(t *testing.T) {
	for _, tc := range []struct {
		event resource.Event
		rolls []HitDieRoll
	}{{resource.Dawn, nil}, {resource.LongRest, []HitDieRoll{{"fighter", 1}}}, {resource.ShortRest, []HitDieRoll{{"missing", 1}}}, {resource.ShortRest, []HitDieRoll{{"fighter", 0}}}, {resource.ShortRest, []HitDieRoll{{"wizard", 7}}}, {resource.ShortRest, []HitDieRoll{{"wizard", 1}, {"wizard", 2}}}} {
		if p, e := Preview(fixture(), tc.event, tc.rolls, nil); e == nil || !reflect.DeepEqual(p, Plan{}) {
			t.Errorf("accepted %+v", tc)
		}
	}
	for _, change := range []func(*State){func(s *State) { s.HP.Current = 0 }, func(s *State) { s.HP.Current = 70 }, func(s *State) { s.ConstitutionModifier = 1000001 }, func(s *State) { s.HitDice[0].Sides = 1 }, func(s *State) { s.HitDice[0].Pool.State.Remaining = 6 }, func(s *State) { s.HitDice[0].Pool.Definition.Kind = resource.Custom }, func(s *State) { s.HitDice[1].Pool.Definition.ID = "fighter" }, func(s *State) { s.Resources[0].Pool.Definition.ID = "fighter" }, func(s *State) { s.Resources[0].Pool.Definition.Kind = resource.HitDie }, func(s *State) { s.Resources[0].Rules[0].Mode = "bad" }} {
		s := fixture()
		change(&s)
		if p, e := Preview(s, resource.ShortRest, nil, nil); e == nil || !reflect.DeepEqual(p, Plan{}) {
			t.Errorf("accepted %+v", s)
		}
	}
}
func TestSnapshots(t *testing.T) {
	s := fixture()
	p, e := Preview(s, resource.ShortRest, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	s.HP.Current++
	if _, e = p.Confirm(s); e == nil {
		t.Fatal("stale HP")
	}
	s.HP.Current--
	s.ConstitutionModifier++
	if _, e = p.Confirm(s); e == nil {
		t.Fatal("stale CON")
	}
	s.ConstitutionModifier--
	s.Resources[0].Rules[0].Amount++
	if _, e = p.Confirm(s); e == nil {
		t.Fatal("stale rule")
	}
	s.Resources[0].Rules[0].Amount--
	next, e := p.Confirm(s)
	if e != nil {
		t.Fatal(e)
	}
	next.Resources[0].Rules[0].Amount = 99
	next.HitDice[0].Sides = 99
	again, e := p.Confirm(s)
	if e != nil || again.Resources[0].Rules[0].Amount != 1 || again.HitDice[0].Sides != 10 {
		t.Fatal("alias")
	}
	p.View.Resources[0].After.Remaining = 99
	if _, e = p.Confirm(s); e == nil {
		t.Fatal("tampered")
	}
	if _, e = (Plan{}).Confirm(State{}); e == nil {
		t.Fatal("zero plan")
	}
}
func TestRecoveryInput(t *testing.T) {
	s := fixture()
	s.Resources[2].Rules[0].Event = resource.ShortRest
	p, e := Preview(s, resource.ShortRest, nil, map[string]resource.RecoveryInput{"ring": {Faces: []int{3}}})
	if e != nil {
		t.Fatal(e)
	}
	next, e := p.Confirm(s)
	if e != nil || next.Resources[2].Pool.State.Remaining != 5 {
		t.Fatalf("%+v %v", next, e)
	}
	if _, e = Preview(s, resource.ShortRest, nil, nil); e == nil {
		t.Fatal("missing input")
	}
}

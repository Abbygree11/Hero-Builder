package resource

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
)

func recoverable(id string, kind Kind, cap, rem int64, rules ...RecoveryRule) Recoverable {
	return Recoverable{Pool: Pool{Definition: Definition{ID: id, SourceID: "source." + id, Name: id, Kind: kind}, State: State{Capacity: cap, Remaining: rem}}, Rules: rules}
}
func num(v int64) *int64 { return &v }

func TestRecoveryEvents(t *testing.T) {
	pools := []Recoverable{
		recoverable("wind", ClassFeature, 3, 0, RecoveryRule{Event: ShortRest, Mode: FixedRecovery, Amount: 1}, RecoveryRule{Event: LongRest, Mode: FullRecovery}),
		recoverable("spell", SpellSlot, 4, 1, RecoveryRule{Event: LongRest, Mode: FullRecovery}),
		recoverable("pact", PactSlot, 2, 0, RecoveryRule{Event: ShortRest, Mode: FullRecovery}, RecoveryRule{Event: LongRest, Mode: FullRecovery}),
		recoverable("ring", ItemCharge, 7, 2, RecoveryRule{Event: Dawn, Mode: RolledRecovery, Dice: dice.Pool{Count: 1, Sides: 4}}),
		recoverable("other", Custom, 5, 1, RecoveryRule{Event: "custom:ritual", Mode: ChoiceRecovery, Amount: 3}),
		recoverable("turn", Custom, 1, 0, RecoveryRule{Event: TurnStart, Mode: FullRecovery}),
	}
	original, _ := json.Marshal(pools)
	for _, tc := range []struct {
		event  Event
		inputs map[string]RecoveryInput
		want   []int64
	}{
		{ShortRest, nil, []int64{1, 1, 2, 2, 1, 0}},
		{LongRest, nil, []int64{3, 4, 2, 2, 1, 0}},
		{Dawn, map[string]RecoveryInput{"ring": {Faces: []int{4}}}, []int64{0, 1, 0, 6, 1, 0}},
		{"custom:ritual", map[string]RecoveryInput{"other": {Choice: num(2)}}, []int64{0, 1, 0, 2, 3, 0}},
		{TurnStart, nil, []int64{0, 1, 0, 2, 1, 1}},
	} {
		plan, e := PreviewRecovery(pools, tc.event, tc.inputs)
		if e != nil {
			t.Fatal(e)
		}
		for i, c := range plan.Changes {
			if c.After.Remaining != tc.want[i] || c.Before != pools[i].Pool.State || c.Restored != c.After.Remaining-c.Before.Remaining || c.ID != pools[i].Pool.Definition.ID {
				t.Fatalf("%s: %+v", tc.event, c)
			}
		}
		if len(plan.Changes) != len(pools) || plan.Event != tc.event {
			t.Fatal("incomplete preview")
		}
		after, _ := json.Marshal(pools)
		if string(after) != string(original) {
			t.Fatal("mutated original")
		}
		again, e := PreviewRecovery(pools, tc.event, tc.inputs)
		if e != nil || !reflect.DeepEqual(plan, again) {
			t.Fatal("not deterministic")
		}
	}
}
func TestRecoveryInputsAndCaps(t *testing.T) {
	rolled := RecoveryRule{Event: Dawn, Mode: RolledRecovery, Dice: dice.Pool{Count: 2, Sides: 4}, Bonus: 1}
	p := recoverable("r", ItemCharge, 7, 6, rolled)
	plan, e := PreviewRecovery([]Recoverable{p}, Dawn, map[string]RecoveryInput{"r": {Faces: []int{3, 4}}})
	if e != nil || plan.Changes[0].Restored != 1 || plan.Changes[0].Requested != 8 {
		t.Fatalf("%+v %v", plan, e)
	}
	p.Pool.State.Remaining = 7
	plan, e = PreviewRecovery([]Recoverable{p}, Dawn, nil)
	if e != nil || plan.Changes[0].Restored != 0 {
		t.Fatalf("full: %+v %v", plan, e)
	}
	p.Pool.State.Remaining = 6
	p.Rules[0].Bonus = -100
	plan, e = PreviewRecovery([]Recoverable{p}, Dawn, map[string]RecoveryInput{"r": {Faces: []int{1, 1}}})
	if e != nil || plan.Changes[0].Requested != 0 {
		t.Fatalf("negative: %+v %v", plan, e)
	}
	p = recoverable("r", Custom, math.MaxInt64, math.MaxInt64-1, RecoveryRule{Event: Dawn, Mode: FixedRecovery, Amount: math.MaxInt64})
	plan, e = PreviewRecovery([]Recoverable{p}, Dawn, nil)
	if e != nil || plan.Changes[0].After.Remaining != math.MaxInt64 {
		t.Fatalf("overflow: %+v %v", plan, e)
	}
}
func TestRecoveryRejectsInvalid(t *testing.T) {
	p := recoverable("r", Custom, 7, 2, RecoveryRule{Event: Dawn, Mode: RolledRecovery, Dice: dice.Pool{Count: 1, Sides: 4}})
	for _, input := range []map[string]RecoveryInput{nil, {"r": {Faces: []int{0}}}, {"r": {Faces: []int{5}}}, {"r": {Faces: []int{1, 2}}}, {"r": {Faces: []int{1}, Choice: num(1)}}, {"r": {Faces: []int{1}}, "unknown": {Choice: num(1)}}} {
		got, e := PreviewRecovery([]Recoverable{p}, Dawn, input)
		if e == nil || !reflect.DeepEqual(got, RecoveryPlan{}) {
			t.Errorf("invalid inputs accepted %+v %v", got, e)
		}
	}
	for _, r := range []RecoveryRule{{Event: "bad", Mode: FullRecovery}, {Event: "custom:", Mode: FullRecovery}, {Event: Dawn, Mode: "bad"}, {Event: Dawn, Mode: FullRecovery, Amount: 1}, {Event: Dawn, Mode: FixedRecovery, Amount: -1}, {Event: Dawn, Mode: ChoiceRecovery, Amount: -1}, {Event: Dawn, Mode: RolledRecovery, Dice: dice.Pool{Count: 0, Sides: 4}}, {Event: Dawn, Mode: RolledRecovery, Dice: dice.Pool{Count: 1, Sides: 4}, Bonus: 1000001}, {Event: Dawn, Mode: FixedRecovery, Amount: 1, Dice: dice.Pool{Count: 1, Sides: 4}}} {
		bad := recoverable("bad", Custom, 1, 0, r)
		got, e := PreviewRecovery([]Recoverable{p, bad}, ShortRest, nil)
		if e == nil || !reflect.DeepEqual(got, RecoveryPlan{}) {
			t.Errorf("invalid rule accepted %+v %v", got, e)
		}
	}
	for _, pools := range [][]Recoverable{{p, p}, {recoverable("x", Custom, 1, 0, RecoveryRule{Event: Dawn, Mode: FullRecovery}, RecoveryRule{Event: Dawn, Mode: FixedRecovery, Amount: 1})}, {recoverable("x", Custom, 1, 2)}} {
		if _, e := PreviewRecovery(pools, Dawn, nil); e == nil {
			t.Error("invalid pools accepted")
		}
	}
	if _, e := PreviewRecovery(nil, "unknown", nil); e == nil {
		t.Error("invalid event accepted")
	}
	q := recoverable("q", Custom, 5, 1, RecoveryRule{Event: Dawn, Mode: ChoiceRecovery, Amount: 2})
	for _, i := range []RecoveryInput{{}, {Choice: num(-1)}, {Choice: num(3)}, {Choice: num(1), Faces: []int{1}}} {
		if _, e := PreviewRecovery([]Recoverable{q}, Dawn, map[string]RecoveryInput{"q": i}); e == nil {
			t.Error("invalid choice accepted")
		}
	}
}
func TestConfirmRecovery(t *testing.T) {
	p := []Recoverable{recoverable("x", Custom, 7, 2, RecoveryRule{Event: ShortRest, Mode: FixedRecovery, Amount: 1})}
	plan, e := PreviewRecovery(p, ShortRest, nil)
	if e != nil {
		t.Fatal(e)
	}
	next, e := plan.Confirm(p)
	if e != nil || next[0].Pool.State.Remaining != 3 || p[0].Pool.State.Remaining != 2 {
		t.Fatalf("confirm %+v %v", next, e)
	}
	if _, e = plan.Confirm(next); e == nil {
		t.Fatal("stale preview applied")
	}
	next[0].Rules[0].Amount = 9
	if p[0].Rules[0].Amount != 1 {
		t.Fatal("rules aliased")
	}
	p[0].Rules[0].Amount = 2
	if _, e = plan.Confirm(p); e == nil {
		t.Fatal("changed rule accepted")
	}
	p[0].Rules[0].Amount = 1
	plan.Changes[0].After.Remaining = 7
	if _, e = plan.Confirm(p); e == nil {
		t.Fatal("tampered preview accepted")
	}
}

func TestRecoverySnapshotsInputs(t *testing.T) {
	p := []Recoverable{recoverable("r", ItemCharge, 7, 1, RecoveryRule{Event: Dawn, Mode: RolledRecovery, Dice: dice.Pool{Count: 1, Sides: 4}}), recoverable("c", Custom, 4, 0, RecoveryRule{Event: Dawn, Mode: ChoiceRecovery, Amount: 2})}
	inputs := map[string]RecoveryInput{"r": {Faces: []int{2}}, "c": {Choice: num(1)}}
	plan, e := PreviewRecovery(p, Dawn, inputs)
	if e != nil {
		t.Fatal(e)
	}
	inputs["r"].Faces[0] = 4
	*inputs["c"].Choice = 2
	next, e := plan.Confirm(p)
	if e != nil || next[0].Pool.State.Remaining != 3 || next[1].Pool.State.Remaining != 1 {
		t.Fatalf("snapshot %+v %v", next, e)
	}
	plan.Event = LongRest
	if _, e = plan.Confirm(p); e == nil {
		t.Fatal("changed event accepted")
	}
}
func TestRecoveryUnexpectedInputs(t *testing.T) {
	p := recoverable("r", Custom, 1, 1, RecoveryRule{Event: Dawn, Mode: FullRecovery})
	if _, e := PreviewRecovery([]Recoverable{p}, Dawn, map[string]RecoveryInput{"r": {Choice: num(0)}}); e == nil {
		t.Fatal("full pool input accepted")
	}
	p.Pool.State.Remaining = 0
	if _, e := PreviewRecovery([]Recoverable{p}, Dawn, map[string]RecoveryInput{"r": {Choice: num(0)}}); e == nil {
		t.Fatal("full rule input accepted")
	}
	for i := 0; i < 20; i++ {
		_, e := PreviewRecovery(nil, Dawn, map[string]RecoveryInput{"z": {}, "a": {}})
		if e == nil || e.Error() != "unexpected input for a" {
			t.Fatalf("unstable error: %v", e)
		}
	}
}

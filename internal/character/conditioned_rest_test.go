package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestConditionedRestByEdition(t *testing.T) {
	d := documentFixture(t)
	a := activationFixture()
	active, err := ActivateEffect(d, a, ResizePolicies{})
	if err != nil {
		t.Fatal(err)
	}
	life, err := health.BeginLifeState(active.Session.HP, health.ActiveLife)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		edition ruleset.EditionID
		ate     bool
		drank   bool
		want    int
	}{
		{ruleset.DnD2014, true, true, 1},
		{ruleset.DnD2014, true, false, 2},
		{ruleset.DnD2024, false, false, 1},
	} {
		p := exhaustionPolicy(t, tc.edition)
		r, err := CompleteConditionedRest(active.Config, active.Lifecycle.State, active.Lifecycle.Bindings, active.Session, life, p, 2, 35, CompletedRest{Sequence: 2, Event: resource.LongRest}, tc.ate, tc.drank)
		if err != nil {
			t.Fatal(tc, err)
		}
		if r.Conditions.Exhaustion.Level != tc.want || r.Conditions.Snapshot.AC.AC != 15 || r.Session.HP.Current != 24 || r.Session.HP.Temporary != 0 ||
			r.Life.HP != r.Session.HP || r.Life.Status != health.ActiveLife || r.Lifecycle.State.Sequence != 2 || len(r.Lifecycle.Ended) != 1 {
			t.Fatal(tc, r)
		}
	}
	if active.Session.HP.Current != 10 || active.Lifecycle.State.Sequence != 1 {
		t.Fatal("mutated inputs")
	}
}

func TestConditionedRestRejectsAmbiguousTransitions(t *testing.T) {
	d := documentFixture(t)
	p := exhaustionPolicy(t, ruleset.DnD2014)
	d.Session.HP.Maximum = 12
	d.Session.HP.Current = 10
	life, err := health.BeginLifeState(d.Session.HP, health.ActiveLife)
	if err != nil {
		t.Fatal(err)
	}
	event := CompletedRest{Sequence: 1, Event: resource.LongRest}
	if out, err := CompleteConditionedRest(d.Config, d.Lifecycle.State, d.Lifecycle.Bindings, d.Session, life, p, 4, 35, event, true, true); err == nil || !reflect.DeepEqual(out, ConditionedRestResult{}) {
		t.Fatal("ambiguous maximum change accepted", out, err)
	}
	out, err := CompleteConditionedRest(d.Config, d.Lifecycle.State, d.Lifecycle.Bindings, d.Session, life, p, 4, 35, event, false, false)
	if err != nil || out.Session.HP.Current != 12 || out.Conditions.Exhaustion.Level != 4 {
		t.Fatal(out, err)
	}
	d.Session.HP.Maximum = 24
	life.HP = d.Session.HP
	s, b := lifecycleFixture()
	if out, err := CompleteConditionedRest(d.Config, s, b, d.Session, life, p, 2, 35, event, true, true); err == nil || !reflect.DeepEqual(out, ConditionedRestResult{}) {
		t.Fatal("expiration changes maximum", out, err)
	}
	life.HP.Current = 0
	life.Status = health.TerminalLife
	if out, err := CompleteConditionedRest(d.Config, lifecycle.State{}, nil, d.Session, life, p, 2, 35, event, true, true); err == nil || !reflect.DeepEqual(out, ConditionedRestResult{}) {
		t.Fatal("terminal or mismatched life accepted", out, err)
	}
}

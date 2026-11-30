package rest

import (
	"math"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func editionPolicy(t *testing.T, edition ruleset.EditionID) Policy {
	t.Helper()
	p, err := PolicyForProfile(ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestEditionHitDiceRecovery(t *testing.T) {
	s := fixture()
	s.HitDice[0].Pool.State.Remaining = 1
	before := cloneState(s)
	old := editionPolicy(t, ruleset.DnD2014)
	modern := editionPolicy(t, ruleset.DnD2024)
	p, err := PreviewWithPolicy(s, old, resource.LongRest, nil, nil, map[string]int64{"fighter": 3, "wizard": 1})
	if err != nil {
		t.Fatal(err)
	}
	next, err := p.ConfirmWithPolicy(s, old)
	if err != nil || next.HitDice[0].Pool.State.Remaining != 4 || next.HitDice[1].Pool.State.Remaining != 2 || p.View.HitDice[0].Restored != 3 || p.View.HitDice[1].Restored != 1 {
		t.Fatal("2014 recovery", next, err)
	}
	if _, err := p.ConfirmWithPolicy(s, modern); err == nil {
		t.Fatal("accepted changed policy")
	}
	p, err = PreviewWithPolicy(s, modern, resource.LongRest, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	next, err = p.ConfirmWithPolicy(s, modern)
	if err != nil || next.HitDice[0].Pool.State.Remaining != 5 || next.HitDice[1].Pool.State.Remaining != 3 || next.HP.Current != next.HP.Maximum {
		t.Fatal("2024 recovery", next, err)
	}
	if !reflect.DeepEqual(s, before) {
		t.Fatal("mutated input")
	}
}

func TestHalfRecoveryBoundaries(t *testing.T) {
	policy := editionPolicy(t, ruleset.DnD2014)
	for _, tc := range []struct {
		capacity  int64
		remaining int64
		restored  int64
	}{
		{0, 0, 0}, {1, 0, 1}, {5, 0, 2}, {5, 4, 1}, {5, 5, 0},
	} {
		s := fixture()
		s.HitDice = []HitDicePool{{Pool: pool("fighter", resource.HitDie, tc.capacity, tc.remaining), Sides: 10}}
		var a map[string]int64
		if tc.restored < tc.capacity-tc.remaining {
			a = map[string]int64{"fighter": tc.restored}
		}
		p, err := PreviewWithPolicy(s, policy, resource.LongRest, nil, nil, a)
		if err != nil || p.View.HitDice[0].Restored != tc.restored {
			t.Fatal(tc, p.View, err)
		}
	}
	s := fixture()
	s.HitDice[0].Pool.State.Capacity = math.MaxInt64
	if p, err := PreviewWithPolicy(s, policy, resource.LongRest, nil, nil, nil); err == nil || !reflect.DeepEqual(p, Plan{}) {
		t.Fatal("overflow accepted")
	}
}

func TestInvalidRecoveryAllocation(t *testing.T) {
	s := fixture()
	s.HitDice[0].Pool.State.Remaining = 1
	old := editionPolicy(t, ruleset.DnD2014)
	for _, a := range []map[string]int64{
		nil, {"fighter": 3}, {"fighter": 4, "wizard": 1}, {"fighter": 5}, {"fighter": -1},
		{"fighter": 4, "missing": 1}, {"fighter": 4, "wizard": 0},
	} {
		if p, err := PreviewWithPolicy(s, old, resource.LongRest, nil, nil, a); err == nil || !reflect.DeepEqual(p, Plan{}) {
			t.Fatal("invalid allocation accepted", a)
		}
	}
	for _, event := range []resource.Event{resource.ShortRest, resource.LongRest} {
		if _, err := PreviewWithPolicy(s, editionPolicy(t, ruleset.DnD2024), event, nil, nil, map[string]int64{"fighter": 1}); err == nil {
			t.Fatal("unexpected allocation accepted")
		}
	}
}

func TestRecoveryOverride(t *testing.T) {
	base := editionPolicy(t, ruleset.DnD2014)
	policy, err := base.WithHitDiceRecovery(RecoverAll, "campaign:example:v1")
	if err != nil {
		t.Fatal(err)
	}
	if base.HitDiceRecovery != RecoverHalf || policy.Profile != base.Profile || policy.Source != "campaign:example:v1" {
		t.Fatal("wrong override identity")
	}
	s := fixture()
	p, err := PreviewWithPolicy(s, policy, resource.LongRest, nil, nil, nil)
	if err != nil || p.View.Policy != policy || p.View.HitDice[0].Restored != 2 {
		t.Fatal(p.View, err)
	}
	if _, err := p.ConfirmWithPolicy(s, base); err == nil {
		t.Fatal("accepted stale policy")
	}
	p.View.Policy.Source = "other"
	if _, err := p.ConfirmWithPolicy(s, policy); err == nil {
		t.Fatal("accepted modified preview")
	}
	for _, source := range []string{"", "base", "campaign:other:v1"} {
		if _, err := policy.WithHitDiceRecovery(RecoverHalf, source); err == nil {
			t.Fatal("accepted conflicting override", source)
		}
	}
	if _, err := base.WithHitDiceRecovery("unknown", "campaign:example:v1"); err == nil {
		t.Fatal("accepted unknown mode")
	}
	base.HitDiceRecovery = RecoverAll
	if _, err := PreviewWithPolicy(s, base, resource.LongRest, nil, nil, nil); err == nil {
		t.Fatal("incorrect base policy accepted")
	}
	if _, err := PolicyForProfile(ruleset.Ref{}); err == nil {
		t.Fatal("unknown profile accepted")
	}
}

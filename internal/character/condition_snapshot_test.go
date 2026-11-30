package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/exhaustion"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func exhaustionPolicy(t *testing.T, edition ruleset.EditionID) exhaustion.Policy {
	t.Helper()
	p, err := exhaustion.PolicyForProfile(ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestConditionSnapshotByEdition(t *testing.T) {
	in := fixture(t)
	s, b := lifecycleFixture()
	old := exhaustionPolicy(t, ruleset.DnD2014)
	modern := exhaustionPolicy(t, ruleset.DnD2024)
	base, err := CalculateWithLifecycle(in, s, b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := CalculateWithExhaustion(in, s, b, old, 4, 35)
	if err != nil || a.MaximumHP != 12 || a.Speed != 17 || !a.Snapshot.Checks[0].Disadvantage || !a.Snapshot.Checks[1].Disadvantage || *a.Snapshot.Checks[0].Passive != 18 || a.CheckRollTotals[0] != 13 || !a.Exhaustion.Impact.AttackDisadvantage {
		t.Fatal(a, err)
	}
	m, err := CalculateWithExhaustion(in, s, b, modern, 4, 35)
	if err != nil || m.MaximumHP != 24 || m.Speed != 15 || m.CheckRollTotals[0] != 5 || m.CheckRollTotals[1] != 0 || !reflect.DeepEqual(m.Snapshot, base) {
		t.Fatal(m, err)
	}
	in.Checks[0].Advantage = true
	a, err = CalculateWithExhaustion(in, s, b, old, 1, 35)
	if err != nil || a.Snapshot.Checks[0].Advantage || a.Snapshot.Checks[0].Disadvantage || *a.Snapshot.Checks[0].Passive != 23 || a.Snapshot.Checks[1].Disadvantage {
		t.Fatal(a, err)
	}
	if in.Checks[0].Disadvantage {
		t.Fatal("mutated input")
	}
}

func TestConditionSnapshotExpiredEffect(t *testing.T) {
	in := fixture(t)
	s, b := lifecycleFixture()
	next, err := lifecycle.Advance(s, lifecycle.Event{Sequence: 1, Kind: lifecycle.LongRest})
	if err != nil {
		t.Fatal(err)
	}
	a, err := CalculateWithExhaustion(in, next.State, b, exhaustionPolicy(t, ruleset.DnD2014), 4, 35)
	if err != nil || a.MaximumHP != 10 || a.Snapshot.HP.Maximum != 20 {
		t.Fatal(a, err)
	}
	for _, level := range []int{-1, 7} {
		if out, err := CalculateWithExhaustion(in, s, b, exhaustionPolicy(t, ruleset.DnD2014), level, 35); err == nil || !reflect.DeepEqual(out, ConditionSnapshot{}) {
			t.Fatal("invalid level", out, err)
		}
	}
}

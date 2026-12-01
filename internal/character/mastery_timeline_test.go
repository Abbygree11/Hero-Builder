package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func masteryTimelineFixture(edition ruleset.EditionID) MasteryTimeline {
	return MasteryTimeline{Profile: ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}}
}

func TestMasteryTimelineExpiryRefreshAndSpeed(t *testing.T) {
	s := masteryTimelineFixture(ruleset.DnD2024)
	add := func(id, source, target string, property weapon.Mastery) {
		t.Helper()
		var err error
		s, err = applyTimedMastery(s, id, source, target, property)
		if err != nil {
			t.Fatal(err)
		}
	}
	add("slow-a", "a", "b", weapon.Slow)
	add("slow-b", "c", "b", weapon.Slow)
	add("vex", "a", "b", weapon.Vex)
	add("sap", "a", "b", weapon.Sap)
	if speed, err := MasterySpeed(s, "b", 30); err != nil || speed != 20 {
		t.Fatal(speed, err)
	}
	if speed, err := MasterySpeed(s, "b", 5); err != nil || speed != 0 {
		t.Fatal(speed, err)
	}
	event := func(kind lifecycle.Kind, who string) {
		t.Helper()
		var err error
		s, err = AdvanceMasteryTimeline(s, lifecycle.Event{Kind: kind, Key: who, Amount: 1, Sequence: s.Clock.Sequence + 1})
		if err != nil {
			t.Fatal(err)
		}
	}
	event(lifecycle.TurnEnd, "a")
	event(lifecycle.TurnStart, "b")
	if len(s.Effects) != 4 {
		t.Fatal(s)
	}
	event(lifecycle.TurnStart, "a")
	if len(s.Effects) != 2 {
		t.Fatal(s)
	}
	if f, err := MasteryFactors(s, "a", "b"); err != nil || !f.Advantage {
		t.Fatal(f, err)
	}
	add("vex-refresh", "a", "b", weapon.Vex)
	if len(s.Effects) != 2 {
		t.Fatal("refresh stacked", s)
	}
	event(lifecycle.TurnEnd, "a")
	event(lifecycle.TurnStart, "c")
	if speed, err := MasterySpeed(s, "b", 30); err != nil || speed != 30 {
		t.Fatal(speed, err)
	}
	event(lifecycle.TurnStart, "a")
	event(lifecycle.TurnEnd, "a")
	if len(s.Effects) != 0 || len(s.Clock.Active) != 0 {
		t.Fatal(s)
	}
}

func TestMasteryTimelineFactorsConsumeAndValidate(t *testing.T) {
	s := masteryTimelineFixture(ruleset.DnD2024)
	for _, e := range []TimedMastery{
		{ID: "vex", Source: "a", Target: "b", Property: weapon.Vex},
		{ID: "sap", Source: "b", Target: "a", Property: weapon.Sap},
		{ID: "sap2", Source: "c", Target: "a", Property: weapon.Sap},
		{ID: "slow", Source: "b", Target: "a", Property: weapon.Slow},
	} {
		var err error
		s, err = applyTimedMastery(s, e.ID, e.Source, e.Target, e.Property)
		if err != nil {
			t.Fatal(err)
		}
	}
	before := s.clone()
	f, err := MasteryFactors(s, "a", "b")
	if err != nil || !f.Advantage || !f.Disadvantage {
		t.Fatal(f, err)
	}
	f, err = MasteryFactors(s, "a", "c")
	if err != nil || f.Advantage || !f.Disadvantage {
		t.Fatal(f, err)
	}
	next, err := ConsumeMasteryAttack(s, "a", "b")
	if err != nil || len(next.Effects) != 1 || next.Effects[0].Property != weapon.Slow || !reflect.DeepEqual(s, before) {
		t.Fatal(next, err)
	}
	next.Clock.Active[0].Triggers[0].Remaining = 2
	if err := next.Validate(); err == nil || !reflect.DeepEqual(s, before) {
		t.Fatal("invalid duration or aliased state")
	}
	if _, err := AdvanceMasteryTimeline(s, lifecycle.Event{Sequence: 2, Kind: lifecycle.TurnEnd, Key: "a", Amount: 1}); err == nil {
		t.Fatal("out-of-order event accepted")
	}
	if _, err := applyTimedMastery(masteryTimelineFixture(ruleset.DnD2014), "x", "a", "b", weapon.Sap); err == nil {
		t.Fatal("2014 mastery accepted")
	}
}

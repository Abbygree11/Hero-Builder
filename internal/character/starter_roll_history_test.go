package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterRollHistoryWindow(t *testing.T) {
	var state StarterState
	q := roll.Request{D20: true}
	f := roll.Faces{D20: []int{8}}
	result, err := roll.Manual(q, f)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < StarterRollHistoryLimit+3; i++ {
		if err := appendStarterRoll(&state, StarterRollEntry{Free: &StarterFreeRoll{Request: q, Faces: f, Result: result}}); err != nil {
			t.Fatal(err)
		}
	}
	if len(state.RollHistory) != StarterRollHistoryLimit || state.RollHistory[0].Sequence != 4 || state.RollHistory[len(state.RollHistory)-1].Sequence != StarterRollHistoryLimit+3 {
		t.Fatal(state.RollHistory)
	}
	profile := completeStarterDocument(t, ruleset.DnD2024).Profile
	if err := validateStarterRollHistory(profile, "hero", state.RollHistory); err != nil {
		t.Fatal(err)
	}
	state.RollHistory[1].Sequence++
	if err := validateStarterRollHistory(profile, "hero", state.RollHistory); err == nil {
		t.Fatal("invalid sequence accepted")
	}
}

func TestStarterFreeRollEvidence(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		q := roll.Request{D20: true, Advantage: true, Terms: []roll.Term{{ID: "manual-bonus", Name: "Bonus", Flat: 3}}}
		faces := roll.Faces{D20: []int{2, 12}}
		next, err := ApplyStarterFreeRoll(d, q, &faces, nil)
		if err != nil || len(next.Starter.RollHistory) != 1 || next.Starter.RollHistory[0].Free.Result.Total != 15 || next.Starter.RollHistory[0].Free.Result.Source != roll.ManualSource {
			t.Fatal(next, err)
		}
		faces.D20[1] = 20
		q.Terms[0].Flat = 99
		if next.Starter.RollHistory[0].Free.Faces.D20[1] != 12 || next.Starter.RollHistory[0].Free.Request.Terms[0].Flat != 3 {
			t.Fatal("aliased evidence")
		}
		baseline := *next.Starter
		baseline.RollHistory = nil
		if !reflect.DeepEqual(&baseline, d.Starter) {
			t.Fatal("free roll changed unrelated state")
		}
		next.Starter.RollHistory[0].Free.Result.Total++
		if _, err := EncodeDocument(next); err == nil {
			t.Fatal("invalid historical total accepted")
		}
	}
}

func TestFreeRollRejectsTotalMinimum(t *testing.T) {
	d, err := InitializeStarterDocument(completeStarterDocument(t, ruleset.DnD2024))
	if err != nil {
		t.Fatal(err)
	}
	f := roll.Faces{D20: []int{1}}
	if _, err := ApplyStarterFreeRoll(d, roll.Request{D20: true, MinimumTotal: 20}, &f, nil); err == nil {
		t.Fatal("caller supplied class minimum")
	}
}

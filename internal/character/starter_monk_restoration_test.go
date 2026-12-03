package character

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestMonkSelfRestorationGates(t *testing.T) {
	p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: ruleset.DnD2024}, Classes: []magic.ClassLevel{{ClassID: "monk", Level: 10}}}}
	s := &StarterState{Conditions: Conditions{Status: health.ActiveLife}, PersonalConditions: []string{"charmed", "poisoned", "prone"}}
	if err := starterMonkSelfRestoration(p, s, "charmed"); err != nil || !slices.Equal(s.PersonalConditions, []string{"poisoned", "prone"}) {
		t.Fatal(s.PersonalConditions, err)
	}
	for _, id := range []string{"charmed", "prone", "unknown"} {
		if err := starterMonkSelfRestoration(p, s, id); err == nil {
			t.Fatal("invalid removal", id)
		}
	}
	p.Progression.Classes[0].Level = 9
	if err := starterMonkSelfRestoration(p, s, "poisoned"); err == nil {
		t.Fatal("early removal")
	}
	p.Progression.Classes[0].Level = 10
	p.Progression.Profile.Edition = ruleset.DnD2014
	if err := starterMonkSelfRestoration(p, s, "poisoned"); err == nil {
		t.Fatal("legacy removal")
	}
}

func TestEndTurnRejectsUnacquiredSelfRestoration(t *testing.T) {
	d, err := InitializeStarterDocument(completeStarterDocument(t, ruleset.DnD2024))
	if err != nil {
		t.Fatal(err)
	}
	d, err = SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "poisoned", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 1, d.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := EndStarterOwnTurnWithRestoration(d, "poisoned"); err == nil {
		t.Fatal("unacquired self-restoration")
	}
	next, err := EndStarterOwnTurn(d)
	if err != nil || !slices.Contains(next.Starter.PersonalConditions, "poisoned") {
		t.Fatal("normal end turn", err)
	}
}

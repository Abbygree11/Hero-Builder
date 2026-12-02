package shape

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestTransformationState(t *testing.T) {
	old := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2014, Version: ruleset.InitialVersion}
	modern := old
	modern.Edition = ruleset.DnD2024
	s, temporary, err := (State{}).Enter(old, 3, "wolf")
	if err != nil || temporary != 0 || s.LegacyHP != 11 || s.Seconds != 3600 {
		t.Fatalf("legacy entry: %+v %d %v", s, temporary, err)
	}
	s, excess, err := s.LegacyDamage(8)
	if err != nil || excess != 0 || s.LegacyHP != 3 {
		t.Fatalf("legacy damage: %+v %d %v", s, excess, err)
	}
	s, excess, err = s.LegacyDamage(7)
	if err != nil || excess != 4 || s.Active != "" {
		t.Fatalf("legacy overflow: %+v %d %v", s, excess, err)
	}
	if _, _, err := (State{}).Enter(modern, 2, "wolf"); err == nil {
		t.Fatal("unknown modern form allowed")
	}
	s, err = (State{}).Learn(modern, 2, "wolf", "")
	if err != nil {
		t.Fatal(err)
	}
	s, temporary, err = s.Enter(modern, 2, "wolf")
	if err != nil || temporary != 2 || s.LegacyHP != 0 {
		t.Fatalf("modern entry: %+v %d %v", s, temporary, err)
	}
	scores, err := s.EffectiveScores(modern, [6]int{8, 8, 8, 16, 18, 12})
	if err != nil || scores != [6]int{14, 15, 12, 16, 18, 12} {
		t.Fatalf("effective scores: %v %v", scores, err)
	}
	s, err = s.Advance(3600)
	if err != nil || s.Active != "" || len(s.Known) != 1 {
		t.Fatalf("expiration: %+v %v", s, err)
	}
	if _, err := s.Learn(modern, 2, "cat", "wolf"); err == nil {
		t.Fatal("replacement without rest allowed")
	}
	s.ReplaceAllowed = true
	s, err = s.Learn(modern, 2, "cat", "wolf")
	if err != nil || s.ReplaceAllowed || len(s.Known) != 1 || s.Known[0] != "cat" {
		t.Fatalf("replacement: %+v %v", s, err)
	}
}

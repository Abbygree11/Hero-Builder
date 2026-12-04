package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestRelentlessRageEligibilityAndEdition(t *testing.T) {
	s := &StarterState{CustomEffects: map[string]StarterCustomEffect{starterRageEffectID: {}}}
	before := health.LifeState{Status: health.ActiveLife}
	before.HP.Current = 5
	after := health.LifeState{Status: health.UnstableLife}
	if !starterRelentlessRageEligible(11, s, before, after) || starterRelentlessRageEligible(10, s, before, after) {
		t.Fatal("wrong level gate")
	}
	after.Status = health.TerminalLife
	if starterRelentlessRageEligible(11, s, before, after) {
		t.Fatal("instant death cannot be prevented")
	}
	after.Status = health.UnstableLife
	s.CustomEffects = nil
	if starterRelentlessRageEligible(11, s, before, after) {
		t.Fatal("requires active rage")
	}
	if starterRelentlessRageHP(ruleset.Ref{Edition: ruleset.DnD2014}, 11, 100) != 1 ||
		starterRelentlessRageHP(ruleset.Ref{Edition: ruleset.DnD2024}, 11, 100) != 22 ||
		starterRelentlessRageHP(ruleset.Ref{Edition: ruleset.DnD2024}, 11, 20) != 20 {
		t.Fatal("wrong replacement HP")
	}
	if starterRelentlessRageDC(s) != 10 || !validRelentlessRageDC(15) || validRelentlessRageDC(14) {
		t.Fatal("invalid DC")
	}
	s.RelentlessRageDC = 20
	if starterRelentlessRageDC(s) != 20 {
		t.Fatal("lost accumulated DC")
	}
}

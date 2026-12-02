package magic

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestQuickenedTurnRestriction(t *testing.T) {
	profile := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2024, Version: ruleset.InitialVersion}
	q, err := WithQuickenedTiming(TurnCast{Timing: Action}, true)
	if err != nil || q.Timing != Bonus || !q.Quickened {
		t.Fatal(q, err)
	}
	leveled := TurnCast{Timing: Action, BaseLevel: 1}
	if CheckTurnCasting(profile, []TurnCast{q}, leveled) == nil || CheckTurnCasting(profile, []TurnCast{leveled}, q) == nil {
		t.Fatal("quickened spell accepted with another leveled spell")
	}
	if err := CheckTurnCasting(profile, []TurnCast{q}, TurnCast{Timing: Action}); err != nil {
		t.Fatal("cantrip blocked", err)
	}
	if _, err := WithQuickenedTiming(TurnCast{Timing: Reaction}, true); err == nil {
		t.Fatal("reaction quickened")
	}
}

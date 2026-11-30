package magic

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestTurnRestrictions(t *testing.T) {
	old := profile(ruleset.DnD2014)
	modern := profile(ruleset.DnD2024)
	leveled := TurnCast{Timing: Action, BaseLevel: 1, UsesSlot: true}
	cantrip := TurnCast{Timing: Action}
	bonus := TurnCast{Timing: Bonus, BaseLevel: 1, UsesSlot: true}
	free := TurnCast{Timing: Action, BaseLevel: 1}
	reaction := TurnCast{Timing: Reaction, BaseLevel: 1, UsesSlot: true}
	for _, tc := range []struct {
		previous TurnCast
		next     TurnCast
		old      bool
		modern   bool
	}{
		{leveled, bonus, false, false},
		{bonus, leveled, false, false},
		{cantrip, bonus, true, true},
		{bonus, cantrip, true, true},
		{leveled, reaction, true, false},
		{bonus, free, false, true},
		{free, bonus, false, true},
		{leveled, TurnCast{Timing: Bonus}, false, true},
		{TurnCast{Timing: Bonus}, reaction, false, true},
	} {
		if (CheckTurnCasting(old, []TurnCast{tc.previous}, tc.next) == nil) != tc.old ||
			(CheckTurnCasting(modern, []TurnCast{tc.previous}, tc.next) == nil) != tc.modern {
			t.Fatal(tc)
		}
	}
	if CheckTurnCasting(modern, nil, TurnCast{Timing: Action, UsesSlot: true}) == nil {
		t.Fatal("cantrip spent slot")
	}
	if CheckTurnCasting(old, nil, TurnCast{Timing: "unknown"}) == nil {
		t.Fatal("unknown timing")
	}
}

func TestSpendOnTurnAtomic(t *testing.T) {
	p := profile(ruleset.DnD2024)
	classes := wizardWarlock()
	l, err := ResolveSlots(p, classes, "")
	if err != nil {
		t.Fatal(err)
	}
	pools := InitialPools(l)
	grant := Grant{ID: "test", SpellID: "example", ClassID: "wizard", Profile: p, BaseLevel: 1}
	next, _, first, err := SpendCastOnTurn(p, classes, "", grant, pools, "magic:pact", Action, nil)
	if err != nil || !first.UsesSlot || next[8].Pool.State.Remaining != 1 {
		t.Fatal(next, first, err)
	}
	history := []TurnCast{first}
	if out, _, _, err := SpendCastOnTurn(p, classes, "", grant, next, "magic:slot:1", Bonus, history); err == nil || out != nil {
		t.Fatal("second slot use accepted")
	}
	if next[0].Pool.State.Remaining != 4 || pools[8].Pool.State.Remaining != 2 || !reflect.DeepEqual(history, []TurnCast{first}) {
		t.Fatal("mutated inputs")
	}
	grant.BaseLevel = 0
	out, _, event, err := SpendCastOnTurn(p, classes, "", grant, next, "", Bonus, history)
	if err != nil || event.UsesSlot || !reflect.DeepEqual(out, next) {
		t.Fatal(out, event, err)
	}
}

package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestPersistedStarterRestAndClock(t *testing.T) {
	d, err := InitializeStarterDocument(completeStarterDocument(t, ruleset.DnD2024))
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterManualHP(d, d.Starter.CurrentHP-4)
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterSecondWind(d, 1, true)
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterStonecunning(d, true)
	if err != nil {
		t.Fatal(err)
	}
	before, err := EncodeDocument(d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyStarterRest(d, ConfirmedStarterRest{Event: resource.ShortRest}, 1, 3599); err == nil {
		t.Fatal("short duration accepted")
	}
	if _, err := ApplyStarterRest(d, ConfirmedStarterRest{Event: resource.ShortRest}, 2, 3600); err == nil {
		t.Fatal("out of order clock accepted")
	}
	r, err := ApplyStarterRest(d, ConfirmedStarterRest{Event: resource.ShortRest}, 1, 3600)
	if err != nil || r.Starter.Lifecycle.Sequence != 2 || len(r.Starter.Lifecycle.Active) != 0 || r.Starter.Remaining[StonecunningPoolID] != 1 || r.Starter.Remaining[progression.SecondWindPoolID] != 2 {
		t.Fatal(r, err)
	}
	after, err := EncodeDocument(d)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("source mutated", err)
	}
	long, err := ApplyStarterRest(r, ConfirmedStarterRest{Event: resource.LongRest}, 3, 28800)
	if err != nil || long.Starter.Remaining[StonecunningPoolID] != 2 || long.Starter.Lifecycle.Sequence != 4 || !reflect.DeepEqual(d.Starter.Items, long.Starter.Items) || d.Starter.CoinsCP != long.Starter.CoinsCP {
		t.Fatal(long, err)
	}
}

func TestPersistedStarterTurnAndStonecunning(t *testing.T) {
	d, err := InitializeStarterDocument(completeStarterDocument(t, ruleset.DnD2024))
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyStarterTracking(d, action.Tracked); err == nil {
		t.Fatal("tracking reset accepted")
	}
	d, err = StartStarterTurn(d, 1, d.ID, 30)
	if err != nil || d.Starter.Turn.AttacksPerAction != 1 {
		t.Fatal(d, err)
	}
	r, err := ApplyStarterStonecunning(d, true)
	if err != nil || r.Starter.Turn.BonusAvailable || r.Starter.Remaining[StonecunningPoolID] != 1 {
		t.Fatal(r, err)
	}
	if _, err := ApplyStarterStonecunning(r, true); err == nil {
		t.Fatal("duplicate bonus action accepted")
	}
	if _, err := StartStarterTurn(r, 1, r.ID, 30); err == nil {
		t.Fatal("stale turn accepted")
	}
	if _, err := ApplyStarterRest(r, ConfirmedStarterRest{Event: resource.LongRest}, 1, 28800); err == nil {
		t.Fatal("combat rest accepted")
	}
	r, err = AdvanceStarterTime(r, 1, 599)
	if err != nil || len(r.Starter.Lifecycle.Active) != 1 {
		t.Fatal(r, err)
	}
	r, err = AdvanceStarterTime(r, 2, 1)
	if err != nil || len(r.Starter.Lifecycle.Active) != 0 {
		t.Fatal(r, err)
	}
	r, err = StartStarterTurn(r, 2, "enemy", 0)
	if err != nil || r.Starter.Turn.MainAvailable || r.Starter.Turn.BonusAvailable {
		t.Fatal(r, err)
	}
	r, err = StartStarterTurn(r, 3, r.ID, 30)
	if err != nil || !r.Starter.Turn.BonusAvailable || r.Starter.Remaining[StonecunningPoolID] != 1 {
		t.Fatal(r, err)
	}
}

func TestPersistedPersonalManualBudget(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ApplyStarterManualSpend(d, StarterManualSpend{Cost: action.Main, Confirmed: true}); err == nil {
			t.Fatal("untracked manual spend")
		}
		d, err = ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 25)
		if err != nil {
			t.Fatal(err)
		}
		original := d
		for _, c := range []StarterManualSpend{{Cost: action.Main}, {Cost: action.Move, Distance: 26, Confirmed: true}, {Cost: action.Free, Confirmed: true}, {Cost: action.Bonus, Distance: 1, Confirmed: true}} {
			if _, err := ApplyStarterManualSpend(d, c); err == nil {
				t.Fatal("invalid manual spend", c)
			}
		}
		spend := func(c StarterManualSpend) {
			t.Helper()
			c.Confirmed = true
			d, err = ApplyStarterManualSpend(d, c)
			if err != nil {
				t.Fatal(err)
			}
		}
		spend(StarterManualSpend{Cost: action.AttackPart})
		if d.Starter.Turn.MainAvailable || d.Starter.Turn.AttacksRemaining != 0 || len(d.Starter.Turn.WeaponAttacks) != 0 {
			t.Fatal(d.Starter.Turn)
		}
		spend(StarterManualSpend{Cost: action.Bonus})
		spend(StarterManualSpend{Cost: action.Move, Distance: 10})
		if d.Starter.Turn.BonusAvailable || d.Starter.Turn.MovementRemaining != 15 {
			t.Fatal(d.Starter.Turn)
		}
		d, err = EndStarterOwnTurn(d)
		if err != nil || !d.Starter.Turn.BetweenTurns || !d.Starter.Turn.ReactionAvailable {
			t.Fatal(d, err)
		}
		spend(StarterManualSpend{Cost: action.Reaction})
		if d.Starter.Turn.ReactionAvailable || !reflect.DeepEqual(d.Starter.Remaining, original.Starter.Remaining) || !reflect.DeepEqual(d.Starter.Items, original.Starter.Items) || d.Starter.CurrentHP != original.Starter.CurrentHP || !original.Starter.Turn.MainAvailable {
			t.Fatal("manual spend changed unrelated state", d)
		}
		b, err := EncodeDocument(d)
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := DecodeDocument(b)
		if err != nil || !reflect.DeepEqual(loaded, d) {
			t.Fatal(loaded, err)
		}
		d, err = StartStarterTurn(loaded, 2, loaded.ID, 25)
		if err != nil || !d.Starter.Turn.ReactionAvailable || d.Starter.Turn.BetweenTurns {
			t.Fatal(d, err)
		}
	}
}

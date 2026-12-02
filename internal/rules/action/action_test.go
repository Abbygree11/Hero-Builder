package action

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func profile(edition ruleset.EditionID) ruleset.Ref {
	return ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
}

func ownTurn(t *testing.T, edition ruleset.EditionID) State {
	t.Helper()
	s, err := NewState(profile(edition), Tracked, "hero")
	if err != nil {
		t.Fatal(err)
	}
	s, err = StartTurn(s, 1, "hero", Allowance{AttacksPerAction: 2, Movement: 30})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAttackBudgetAndMovement(t *testing.T) {
	s := ownTurn(t, ruleset.DnD2024)
	original := s
	next, _, err := Apply(s, nil, Use{Cost: BeginAttack, Eligible: true})
	if err != nil || next.MainAvailable || next.AttacksRemaining != 2 {
		t.Fatal(next, err)
	}
	for i := 0; i < 2; i++ {
		next, _, err = Apply(next, nil, Use{Cost: AttackPart, Eligible: true})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, u := range []Use{{Cost: AttackPart, Eligible: true}, {Cost: Main, Eligible: true}, {Cost: Move, Eligible: true, Distance: 31}} {
		if out, pools, err := Apply(next, nil, u); err == nil || !reflect.DeepEqual(out, State{}) || pools != nil {
			t.Fatal("invalid budget accepted", out, err)
		}
	}
	next, _, err = Apply(next, nil, Use{Cost: Move, Eligible: true, Distance: 15})
	if err != nil || next.MovementRemaining != 15 {
		t.Fatal(next, err)
	}
	next, _, err = Apply(next, nil, Use{Cost: Bonus, Eligible: true})
	if err != nil || next.BonusAvailable || !next.ReactionAvailable || !reflect.DeepEqual(s, original) {
		t.Fatal(next, err)
	}
}

func TestReactionAndTurnTransitions(t *testing.T) {
	s := ownTurn(t, ruleset.DnD2014)
	if _, _, err := Apply(s, nil, Use{Cost: Reaction, Eligible: true}); err == nil {
		t.Fatal("unconfirmed reaction accepted")
	}
	next, _, err := Apply(s, nil, Use{Cost: Reaction, Eligible: true, ReactionConfirmed: true})
	if err != nil || next.ReactionAvailable {
		t.Fatal(next, err)
	}
	for i, actor := range []string{"ally", "other"} {
		next, err = StartTurn(next, int64(i+2), actor, Allowance{})
		if err != nil || next.ReactionAvailable || next.MainAvailable || next.BonusAvailable {
			t.Fatal(next, err)
		}
		if _, _, err := Apply(next, nil, Use{Cost: Main, Eligible: true}); err == nil {
			t.Fatal("main action outside own turn")
		}
	}
	if _, err := StartTurn(next, 5, "hero", Allowance{AttacksPerAction: 1}); err == nil {
		t.Fatal("turn gap accepted")
	}
	next, err = StartTurn(next, 4, "hero", Allowance{AttacksPerAction: 1, Movement: 25})
	if err != nil || !next.ReactionAvailable || !next.MainAvailable || next.MovementRemaining != 25 || next.AttacksRemaining != 0 {
		t.Fatal(next, err)
	}
}

func testPool(id string, remaining int64) resource.Recoverable {
	return resource.Recoverable{Pool: resource.Pool{
		Definition: resource.Definition{ID: id, SourceID: "feature", Name: id, Kind: resource.ClassFeature},
		State:      resource.State{Capacity: 2, Remaining: remaining},
	}, Rules: []resource.RecoveryRule{{Event: resource.LongRest, Mode: resource.FullRecovery}}}
}

func TestAtomicResourceCosts(t *testing.T) {
	s := ownTurn(t, ruleset.DnD2024)
	pools := []resource.Recoverable{testPool("a", 2), testPool("b", 0)}
	u := Use{Cost: Bonus, Eligible: true, Resources: []ResourceCost{{PoolID: "a", Amount: 1}, {PoolID: "b", Amount: 1}}}
	if out, balances, err := Apply(s, pools, u); err == nil || !reflect.DeepEqual(out, State{}) || balances != nil {
		t.Fatal("partial transition returned", out, err)
	}
	if pools[0].Pool.State.Remaining != 2 || !s.BonusAvailable {
		t.Fatal("input mutated")
	}
	u.Resources = u.Resources[:1]
	next, out, err := Apply(s, pools, u)
	if err != nil || next.BonusAvailable || out[0].Pool.State.Remaining != 1 {
		t.Fatal(next, out, err)
	}
	out[0].Rules[0].Event = resource.ShortRest
	if pools[0].Rules[0].Event != resource.LongRest {
		t.Fatal("aliased resource metadata")
	}
	pools[0].Pool.Definition.Kind = resource.SpellSlot
	if _, _, err := Apply(s, pools, u); err == nil {
		t.Fatal("generic action bypassed spell ledger")
	}
}

func TestSpellAndTurnBudget(t *testing.T) {
	s := ownTurn(t, ruleset.DnD2024)
	classes := []magic.ClassLevel{{ClassID: "wizard", Level: 5}, {ClassID: "warlock", Level: 5}}
	layout, err := magic.ResolveSlots(s.Profile, classes, "")
	if err != nil {
		t.Fatal(err)
	}
	pools := magic.InitialPools(layout)
	selection := magic.SpellSelection{Profile: s.Profile, CatalogID: "srd-spells", Version: "v1", Access: []magic.SpellAccess{
		{ID: "hands", SpellID: "burning-hands", Source: magic.ClassSource, SourceID: "wizard"},
		{ID: "shield", SpellID: "shield", Source: magic.ClassSource, SourceID: "wizard"},
	}}
	mods := map[check.Stat]int{check.INT: 4}
	next, out, option, err := Cast(s, selection, classes, "", pools, mods, "hands", "magic:pact", true, false)
	if err != nil || next.MainAvailable || len(next.Casts) != 1 || option.Level != 3 || out[len(out)-1].Pool.State.Remaining != 1 {
		t.Fatal(next, out, option, err)
	}
	if st, balances, _, err := Cast(next, selection, classes, "", out, mods, "shield", "magic:slot:1", true, true); err == nil || !reflect.DeepEqual(st, State{}) || balances != nil {
		t.Fatal("second slot accepted")
	}
	if out[0].Pool.State.Remaining != 4 || !next.ReactionAvailable {
		t.Fatal("failed cast consumed budget")
	}
	other, err := StartTurn(next, 2, "ally", Allowance{})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := Cast(other, selection, classes, "", out, mods, "hands", "magic:slot:1", true, false); err == nil {
		t.Fatal("cast outside own turn")
	}
	other, after, _, err := Cast(other, selection, classes, "", out, mods, "shield", "magic:slot:1", true, true)
	if err != nil || other.ReactionAvailable || len(other.Casts) != 1 || after[0].Pool.State.Remaining != 3 {
		t.Fatal(other, after, err)
	}
}

func TestUntrackedMode(t *testing.T) {
	s, err := NewState(profile(ruleset.DnD2024), Untracked, "hero")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		next, _, err := Apply(s, nil, Use{Cost: Main, Eligible: true})
		if err != nil || !reflect.DeepEqual(next, s) {
			t.Fatal(next, err)
		}
	}
	if _, _, err := Apply(s, nil, Use{Cost: Main}); err == nil {
		t.Fatal("ignored eligibility")
	}
	if _, err := StartTurn(s, 1, "hero", Allowance{AttacksPerAction: 1}); err == nil {
		t.Fatal("untracked state accepted turn")
	}
}

func TestPersonalEndOwnTurn(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s := ownTurn(t, edition)
		started, _, err := Apply(s, nil, Use{Cost: BeginAttack, Eligible: true})
		if err != nil {
			t.Fatal(err)
		}
		end, err := EndOwnTurn(started)
		if err != nil || !end.BetweenTurns || end.TurnOwner != "" || end.Sequence != 1 || end.MainAvailable || end.BonusAvailable || end.AttacksRemaining != 0 || end.AttacksPerAction != 0 || end.MovementRemaining != 0 || !end.ReactionAvailable {
			t.Fatal(end, err)
		}
		if _, err := EndOwnTurn(end); err == nil {
			t.Fatal("duplicate end accepted")
		}
		for _, cost := range []Cost{Main, Bonus, AttackPart, BeginAttack} {
			if _, _, err := Apply(end, nil, Use{Cost: cost, Eligible: true}); err == nil {
				t.Fatal("own-turn cost outside turn", cost)
			}
		}
		if _, _, err := Apply(end, nil, Use{Cost: Reaction, Eligible: true}); err == nil {
			t.Fatal("unconfirmed reaction accepted")
		}
		reacted, _, err := Apply(end, nil, Use{Cost: Reaction, Eligible: true, ReactionConfirmed: true})
		if err != nil || reacted.ReactionAvailable || !reacted.BetweenTurns {
			t.Fatal(reacted, err)
		}
		if _, _, err := Apply(reacted, nil, Use{Cost: Reaction, Eligible: true, ReactionConfirmed: true}); err == nil {
			t.Fatal("duplicate reaction accepted")
		}
		next, err := StartTurn(reacted, 2, "hero", Allowance{AttacksPerAction: 2, Movement: 30})
		if err != nil || next.BetweenTurns || !next.MainAvailable || !next.BonusAvailable || !next.ReactionAvailable {
			t.Fatal(next, err)
		}
		spent, _, err := Apply(next, nil, Use{Cost: Reaction, Eligible: true, ReactionConfirmed: true})
		if err != nil {
			t.Fatal(err)
		}
		closed, err := EndOwnTurn(spent)
		if err != nil || closed.ReactionAvailable {
			t.Fatal(closed, err)
		}
		if started.AttacksRemaining != 2 || !s.MainAvailable {
			t.Fatal("input state modified")
		}
		invalid := end
		invalid.TurnOwner = "other"
		if err := invalid.Validate(); err == nil {
			t.Fatal("contradictory between-turn state accepted")
		}
	}
}

func TestActionSurgeBudgetsAndCasting(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s := ownTurn(t, edition)
		granted, err := GrantActionSurge(s)
		if err != nil || !granted.MainAvailable || !granted.SurgeAvailable || s.SurgeGranted {
			t.Fatal("surge grant", err)
		}
		if _, err := GrantActionSurge(granted); err == nil {
			t.Fatal("duplicate surge")
		}
		crossbow := WeaponAttackUse{Eligible: true, Record: WeaponAttackRecord{ItemID: "crossbow", Loading: true}}
		other := WeaponAttackUse{Eligible: true, Record: WeaponAttackRecord{ItemID: "sword"}}
		for i := 1; i <= 2; i++ {
			granted, _, err = ApplyWeaponAttack(granted, nil, crossbow)
			if err != nil || granted.AttacksRemaining != 1 || granted.AttackActionsStarted != i {
				t.Fatal("attack action", i, err)
			}
			if _, _, err := ApplyWeaponAttack(granted, nil, crossbow); err == nil {
				t.Fatal("loading repeated within action")
			}
			granted, _, err = ApplyWeaponAttack(granted, nil, other)
			if err != nil {
				t.Fatal(err)
			}
		}
		if granted.SurgeAvailable || granted.MainAvailable || !granted.BonusAvailable || !granted.ReactionAvailable {
			t.Fatal("incorrect remaining budgets")
		}
		if _, _, err := ApplyWeaponAttack(granted, nil, other); err == nil {
			t.Fatal("third attack action")
		}
		reset, err := StartTurn(granted, 2, "hero", Allowance{AttacksPerAction: 2})
		if err != nil || reset.SurgeGranted || reset.AttackActionsStarted != 0 {
			t.Fatal("turn reset", err)
		}
		casting, err := GrantActionSurge(s)
		if err != nil {
			t.Fatal(err)
		}
		casting, err = CastItemSpell(casting, magic.Action, 0, false)
		if err != nil {
			t.Fatal(err)
		}
		_, err = CastItemSpell(casting, magic.Action, 0, false)
		if (err == nil) != (edition == ruleset.DnD2014) {
			t.Fatal("surge magic restriction", edition, err)
		}
		if _, _, err := ApplyWeaponAttack(casting, nil, other); err != nil {
			t.Fatal("surge attack after spell", err)
		}
	}
}

package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestInnateSorceryModeIsolation(t *testing.T) {
	dc, attack := wireInt(14), wireInt(6)
	spells := []SheetSpell{{Modes: []SheetSpellMode{
		{Source: magic.ClassSource, SourceID: "sorcerer", SaveDC: &dc, AttackBonus: &attack},
		{Source: magic.ClassSource, SourceID: "wizard", SaveDC: &dc, AttackBonus: &attack},
	}}}
	applySheetInnateSorcery(spells)
	m := spells[0].Modes
	if *m[0].SaveDC != 15 || !m[0].AttackAdvantage || *m[1].SaveDC != 14 || m[1].AttackAdvantage || dc != 14 {
		t.Fatal("innate magic leaked into another source", m)
	}
}

func TestSorceryIncarnateGate(t *testing.T) {
	p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: ruleset.DnD2024}, Classes: []magic.ClassLevel{{ClassID: "sorcerer", Level: 7}}}}
	pools := []resource.Recoverable{
		{Pool: resource.Pool{Definition: resource.Definition{ID: starterInnateSorceryPool}, State: resource.State{Capacity: 2}}},
		{Pool: resource.Pool{Definition: resource.Definition{ID: starterSorceryPointPool}, State: resource.State{Capacity: 7, Remaining: 7}}},
	}
	has := func() bool {
		for _, a := range starterCatalogAbilities(p, pools) {
			if a.ID == "sorcerer-incarnate" {
				return a.PoolID == starterSorceryPointPool && a.Action.Charges == 2 && a.Action.Cost == action.Bonus
			}
		}
		return false
	}
	if !has() {
		t.Fatal("missing incarnate")
	}
	pools[0].Pool.State.Remaining = 1
	if has() {
		t.Fatal("alternative while normal uses remain")
	}
	pools[0].Pool.State.Remaining = 0
	p.Progression.Classes[0].Level = 6
	if has() {
		t.Fatal("incarnate acquired early")
	}
	p.Progression.Classes[0].Level = 7
	p.Progression.Profile.Edition = ruleset.DnD2014
	if has() {
		t.Fatal("incarnate leaked into 2014")
	}
}

func testStarterInnateSorcery(t *testing.T, d Document) {
	t.Helper()
	turn, err := ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	turn, err = StartStarterTurn(turn, 1, turn.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	use := StarterCatalogAbilityUse{ID: "sorcerer-innate"}
	out, err := ApplyStarterCatalogAbility(turn, use, nil)
	if err != nil || !starterInnateSorceryActive(out.Starter) || out.Starter.Remaining[starterInnateSorceryPool] != 1 ||
		out.Starter.Turn.BonusAvailable || !out.Starter.Turn.MainAvailable {
		t.Fatal("innate activation", err)
	}
	b, err := EncodeDocument(out)
	if err != nil {
		t.Fatal(err)
	}
	out, err = DecodeDocument(b)
	if err != nil || !starterInnateSorceryActive(out.Starter) {
		t.Fatal("innate reload", err)
	}
	out, err = ApplyStarterTracking(out, action.Untracked)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyStarterCatalogAbility(out, use, nil); err == nil {
		t.Fatal("duplicate activation")
	}
	out, err = AdvanceStarterTime(out, out.Starter.Lifecycle.Sequence+1, 60)
	if err != nil || starterInnateSorceryActive(out.Starter) {
		t.Fatal("innate expiration", err)
	}
	out, err = ApplyStarterCatalogAbility(out, use, nil)
	if err != nil || out.Starter.Remaining[starterInnateSorceryPool] != 0 {
		t.Fatal("second use", err)
	}
	out, err = ApplyStarterRest(out, ConfirmedStarterRest{Event: resource.LongRest}, out.Starter.Lifecycle.Sequence+1, 28800)
	if err != nil || starterInnateSorceryActive(out.Starter) || out.Starter.Remaining[starterInnateSorceryPool] != 2 {
		t.Fatal("long rest", err)
	}
}

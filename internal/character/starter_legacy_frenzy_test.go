package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestLegacyFrenzyWeaponBudgetAndExpiration(t *testing.T) {
	d := testBarbarianDocument(t, ruleset.DnD2014, 3)
	id := fmt.Sprintf("acquired:%064x", 1)
	d, err := ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "dagger", Quantity: 1}}, id)
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 1, d.ID, 30)
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage", LegacyFrenzy: true}, nil)
	if err != nil || !d.Starter.LegacyFrenzyActive || d.Starter.Conditions.Exhaustion != 0 {
		t.Fatal("activation", err)
	}
	c := StarterWeaponChange{ItemID: id, Mode: weapon.Melee, Hands: 1, Stat: check.STR, Distance: 5, Eligible: true, LegacyFrenzyAttack: true}
	if _, err := ProjectStarterWeapon(d, 1, c); err == nil {
		t.Fatal("activation turn attack allowed")
	}
	d, err = EndStarterOwnTurnWithContext(d, "", true)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 2, d.ID, 30)
	if err != nil {
		t.Fatal(err)
	}
	v, err := ProjectStarterWeapon(d, 1, c)
	if err != nil || !v.Available || v.Cost != action.Bonus {
		t.Fatal("bonus preview", err, v)
	}
	c.Attack = roll.Faces{D20: []int{1}}
	d, err = ApplyStarterWeaponAttack(d, c)
	if err != nil || d.Starter.Turn.BonusAvailable || !d.Starter.Turn.MainAvailable {
		t.Fatal("bonus attack must not spend main action", err)
	}
	if _, err := ApplyStarterWeaponAttack(d, c); err == nil {
		t.Fatal("second bonus attack allowed")
	}
	b, err := EncodeDocument(d)
	if err != nil {
		t.Fatal(err)
	}
	d, err = DecodeDocument(b)
	if err != nil || !d.Starter.LegacyFrenzyActive {
		t.Fatal("persisted Frenzy", err)
	}
	d, err = EndStarterCustomEffect(d, starterRageEffectID)
	if err != nil || d.Starter.LegacyFrenzyActive || d.Starter.Conditions.Exhaustion != 1 {
		t.Fatal("expiration", err)
	}
	if _, err := EndStarterCustomEffect(d, starterRageEffectID); err == nil {
		t.Fatal("ended rage reusable")
	}
}

func TestLegacyFrenzyEditionAndTimedEnd(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := testBarbarianDocument(t, edition, 3)
		next, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage", LegacyFrenzy: true}, nil)
		if edition == ruleset.DnD2024 {
			if err == nil {
				t.Fatal("legacy Frenzy in 2024")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		next, err = AdvanceStarterTime(next, next.Starter.Lifecycle.Sequence+1, 60)
		if err != nil || next.Starter.Conditions.Exhaustion != 1 || next.Starter.LegacyFrenzyActive {
			t.Fatal("timed end", err)
		}
		next, err = AdvanceStarterTime(next, next.Starter.Lifecycle.Sequence+1, 60)
		if err != nil || next.Starter.Conditions.Exhaustion != 1 {
			t.Fatal("duplicate exhaustion", err)
		}
	}
}

func TestLegacyRageActivityAndPersistentRage(t *testing.T) {
	for _, level := range []int{3, 15} {
		d := testBarbarianDocument(t, ruleset.DnD2014, level)
		d, err := ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 30)
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage", LegacyFrenzy: true}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if level < 15 {
			if _, err := StartStarterTurn(d, 2, d.ID, 30); err == nil {
				t.Fatal("activity confirmation bypassed")
			}
		}
		d, err = EndStarterOwnTurn(d)
		if err != nil {
			t.Fatal(err)
		}
		if starterRageActive(d.Starter) != (level >= 15) {
			t.Fatal("Persistent Rage gate", level)
		}
		want := 1
		if level >= 15 {
			want = 0
		}
		if d.Starter.Conditions.Exhaustion != want {
			t.Fatal("Frenzy exhaustion after turn end", level)
		}
	}
}

func TestLegacyFrenzyRestAndTerminalExhaustion(t *testing.T) {
	d := testBarbarianDocument(t, ruleset.DnD2014, 3)
	d, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage", LegacyFrenzy: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, fed := range []bool{false, true} {
		next, err := ApplyStarterRest(d, ConfirmedStarterRest{Event: resource.LongRest, Ate: fed, Drank: fed}, d.Starter.Lifecycle.Sequence+1, 28800)
		if err != nil {
			t.Fatal(err)
		}
		want := 1
		if fed {
			want = 0
		}
		if next.Starter.Conditions.Exhaustion != want || next.Starter.LegacyFrenzyActive || starterRageActive(next.Starter) {
			t.Fatal("rest ordering", fed, next.Starter.Conditions)
		}
	}
	d, err = SetStarterExhaustion(d, 5)
	if err != nil {
		t.Fatal(err)
	}
	d, err = AdvanceStarterTime(d, d.Starter.Lifecycle.Sequence+1, 60)
	if err != nil || d.Starter.Conditions.Exhaustion != 6 || d.Starter.Conditions.Status != health.TerminalLife || d.Starter.LegacyFrenzyActive {
		t.Fatal("terminal Frenzy exhaustion", err)
	}
}

func TestLegacyMindlessRageSuspendsRatherThanDeletes(t *testing.T) {
	d := testBarbarianDocument(t, ruleset.DnD2014, 6)
	var err error
	d, err = SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "frightened", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := ProjectStarterSheet(d, 1)
	if err != nil || starterHasCondition(d.Starter, "frightened") || len(sheet.SuppressedConditions) != 1 || sheet.SuppressedConditions[0] != "frightened" || len(d.Starter.PersonalConditions) != 1 {
		t.Fatal("condition must be suspended, not deleted", err)
	}
	d, err = EndStarterCustomEffect(d, starterRageEffectID)
	if err != nil || !starterHasCondition(d.Starter, "frightened") {
		t.Fatal("condition must resume after rage", err)
	}
}

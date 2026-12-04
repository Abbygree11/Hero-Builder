package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestFrenzyTrackedWeaponFirstHit(t *testing.T) {
	d := testBarbarianDocument(t, ruleset.DnD2024, 5)
	id := fmt.Sprintf("acquired:%064x", 1)
	d, err := ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "dagger", Quantity: 1}}, id)
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 1, d.ID, 40)
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	c := StarterWeaponChange{ItemID: id, Mode: weapon.Melee, Hands: 1, Stat: check.STR, Distance: 5, Eligible: true, Reckless: true}
	view, err := ProjectStarterWeapon(d, 1, c)
	if err != nil || len(view.Damage) != 2 || d.Starter.FrenzyReady {
		t.Fatal("preview must add two d6 without arming source", view, err)
	}
	c.Attack = roll.Faces{D20: []int{1, 1}}
	d, err = ApplyStarterWeaponAttack(d, c)
	if err != nil || !d.Starter.FrenzyReady {
		t.Fatal("miss consumed Frenzy", err)
	}
	c.Reckless = false
	c.Attack = roll.Faces{D20: []int{12, 14}}
	c.Damage = &WeaponDamageFaces{Initial: []int{3}, Extra: []int{4, 5}}
	d, err = ApplyStarterWeaponAttack(d, c)
	if err != nil || !d.Starter.FrenzyReady || d.Starter.LastWeaponAttack.Evidence.FrenzyDice != 2 {
		t.Fatal("unknown AC must keep first hit pending", err)
	}
	seq := pendingStarterWeaponSequence(d.Starter)
	if seq == 0 {
		t.Fatal("missing confirmation")
	}
	preview := c
	preview.Attack, preview.Damage = roll.Faces{}, nil
	if _, err := ProjectStarterWeapon(d, 2, preview); err == nil {
		t.Fatal("pending feature attack not gated")
	}
	d, err = ApplyStarterWeaponConfirmation(d, StarterWeaponConfirmation{Sequence: seq, Hit: true})
	if err != nil || d.Starter.FrenzyReady {
		t.Fatal("confirmed hit did not consume Frenzy", err)
	}
	b, err := EncodeDocument(d)
	if err != nil {
		t.Fatal(err)
	}
	d, err = DecodeDocument(b)
	if err != nil || d.Starter.FrenzyReady || d.Starter.LastWeaponAttack.Evidence.FrenzyDice != 2 {
		t.Fatal("historical damage or usage was lost", err)
	}
	d, err = EndStarterOwnTurn(d)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 2, d.ID, 40)
	if err != nil {
		t.Fatal(err)
	}
	c.Reckless = true
	c.Target = WeaponTarget{AC: 5, Creature: true, Size: "medium"}
	c.Attack = roll.Faces{D20: []int{20, 10}}
	c.Damage = &WeaponDamageFaces{Initial: []int{2, 3}, Extra: []int{1, 2, 3, 4}}
	d, err = ApplyStarterWeaponAttack(d, c)
	if err != nil || d.Starter.FrenzyReady || len(d.Starter.LastWeaponAttack.Outcome.Damage.Extra) != 4 {
		t.Fatal("critical hit should double the Frenzy dice and consume use", err)
	}
	c.Reckless = false
	c.Attack = roll.Faces{D20: []int{12, 14}}
	c.Damage = &WeaponDamageFaces{Initial: []int{3}}
	d, err = ApplyStarterWeaponAttack(d, c)
	if err != nil || d.Starter.LastWeaponAttack.Evidence.FrenzyDice != 0 {
		t.Fatal("second hit added Frenzy again", err)
	}
}

func TestFrenzySharedUnarmedAndWeapon(t *testing.T) {
	d := testBarbarianDocument(t, ruleset.DnD2024, 5)
	id := fmt.Sprintf("acquired:%064x", 1)
	d, err := ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "dagger", Quantity: 1}}, id)
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 1, d.ID, 40)
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	use := StarterCatalogAbilityUse{ID: "unarmed-str", Roll: &StarterActionRollInput{Reckless: true, AttackFaces: []int{13, 14}, DamageFaces: []int{4, 5}}}
	d, err = ApplyStarterCatalogAbility(d, use, nil)
	if err != nil || d.Starter.FeatureAttackPending == 0 || !d.Starter.FrenzyReady {
		t.Fatal("pending unarmed hit", err)
	}
	c := StarterWeaponChange{ItemID: id, Mode: weapon.Melee, Hands: 1, Stat: check.STR, Distance: 5, Eligible: true}
	if _, err := ProjectStarterWeapon(d, 1, c); err == nil {
		t.Fatal("weapon bypassed pending unarmed hit")
	}
	b, err := EncodeDocument(d)
	if err != nil {
		t.Fatal(err)
	}
	d, err = DecodeDocument(b)
	if err != nil {
		t.Fatal(err)
	}
	seq := d.Starter.FeatureAttackPending
	d, err = ApplyStarterWeaponConfirmation(d, StarterWeaponConfirmation{Sequence: seq, Hit: true})
	if err != nil || d.Starter.FrenzyReady || d.Starter.FeatureAttackPending != 0 {
		t.Fatal("shared Frenzy entitlement not spent", err)
	}
	if _, err := ApplyStarterWeaponConfirmation(d, StarterWeaponConfirmation{Sequence: seq, Hit: true}); err == nil {
		t.Fatal("replayed confirmation")
	}
	w, err := ProjectStarterWeapon(d, 1, c)
	if err != nil || len(w.Damage) != 1 {
		t.Fatal("weapon added Frenzy after unarmed hit", w, err)
	}
}

func TestFrenzyUntrackedManualSelection(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := testBarbarianDocument(t, edition, 3)
		d, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		ac := 5
		use := StarterCatalogAbilityUse{ID: "unarmed-str", Roll: &StarterActionRollInput{Reckless: true, Frenzy: true, TargetAC: &ac, AttackFaces: []int{13, 14}, DamageFaces: []int{4, 5}}}
		next, err := ApplyStarterCatalogAbility(d, use, nil)
		if edition == ruleset.DnD2014 {
			if err == nil {
				t.Fatal("2014 accepted modern Frenzy")
			}
			continue
		}
		if err != nil || next.Starter.FrenzyReady || next.Starter.FeatureAttackPending != 0 {
			t.Fatal("untracked Frenzy must not create tracked state", err)
		}
		h := next.Starter.RollHistory
		if h[len(h)-2].Free.FrenzyDice != 2 || h[len(h)-1].Free.Result.Total <= 9 {
			t.Fatal("missing manual Frenzy dice evidence")
		}
		use.Roll.Reckless = false
		if _, err := ApplyStarterCatalogAbility(d, use, nil); err == nil {
			t.Fatal("Frenzy without Reckless declaration accepted")
		}
	}
}

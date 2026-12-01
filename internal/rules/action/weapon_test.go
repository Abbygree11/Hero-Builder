package action

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func weaponTurn(t *testing.T, edition ruleset.EditionID) State {
	t.Helper()
	p := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
	s, err := NewState(p, Tracked, "hero")
	if err != nil {
		t.Fatal(err)
	}
	s, err = StartTurn(s, 1, "hero", Allowance{AttacksPerAction: 2})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestWeaponAttackLightNickAndBudget(t *testing.T) {
	s := weaponTurn(t, ruleset.DnD2024)
	normal := WeaponAttackUse{Eligible: true, Record: WeaponAttackRecord{ItemID: "sword", OtherItemID: "dagger", Light: true, MeleeWeapon: true}}
	extra := WeaponAttackUse{Eligible: true, Record: WeaponAttackRecord{ItemID: "dagger", OtherItemID: "sword", Light: true, MeleeWeapon: true, Extra: true, Nick: true}}
	if _, _, err := ApplyWeaponAttack(s, nil, extra); err == nil {
		t.Fatal("extra attack before ordinary attack")
	}
	a, _, err := ApplyWeaponAttack(s, nil, normal)
	if err != nil || a.MainAvailable || a.AttacksRemaining != 1 || !a.BonusAvailable {
		t.Fatal(a, err)
	}
	b, _, err := ApplyWeaponAttack(a, nil, extra)
	if err != nil || b.AttacksRemaining != 1 || !b.BonusAvailable || len(b.WeaponAttacks) != 2 {
		t.Fatal(b, err)
	}
	c, _, err := ApplyWeaponAttack(b, nil, normal)
	if err != nil || c.AttacksRemaining != 0 || !c.BonusAvailable {
		t.Fatal(c, err)
	}
	extra.Record.Nick = false
	if _, _, err := ApplyWeaponAttack(c, nil, extra); err == nil {
		t.Fatal("Nick plus bonus extra accepted")
	}
	if _, _, err := ApplyWeaponAttack(c, nil, normal); err == nil {
		t.Fatal("attack budget exceeded")
	}
	next, err := StartTurn(c, 2, "hero", Allowance{AttacksPerAction: 2})
	if err != nil || len(next.WeaponAttacks) != 0 || !next.MainAvailable || !next.BonusAvailable || len(a.WeaponAttacks) != 1 || len(s.WeaponAttacks) != 0 {
		t.Fatal(next, err)
	}
}

func TestWeaponAttack2014AndLoading(t *testing.T) {
	s := weaponTurn(t, ruleset.DnD2014)
	normal := WeaponAttackUse{Eligible: true, Record: WeaponAttackRecord{ItemID: "sword", OtherItemID: "dagger", Light: true, MeleeWeapon: true}}
	a, _, err := ApplyWeaponAttack(s, nil, normal)
	if err != nil {
		t.Fatal(err)
	}
	extra := WeaponAttackUse{Eligible: true, Record: WeaponAttackRecord{ItemID: "dagger", OtherItemID: "sword", Light: true, MeleeWeapon: true, Extra: true, Nick: true}}
	if _, _, err := ApplyWeaponAttack(a, nil, extra); err == nil {
		t.Fatal("2014 Nick accepted")
	}
	extra.Record.Nick = false
	extra.Record.OtherItemID = "unknown"
	if _, _, err := ApplyWeaponAttack(a, nil, extra); err == nil {
		t.Fatal("wrong held weapon")
	}
	extra.Record.OtherItemID = "sword"
	b, _, err := ApplyWeaponAttack(a, nil, extra)
	if err != nil || b.BonusAvailable || b.AttacksRemaining != 1 {
		t.Fatal(b, err)
	}
	if _, _, err := ApplyWeaponAttack(b, nil, extra); err == nil {
		t.Fatal("extra attack twice")
	}
	crossbow := WeaponAttackUse{Eligible: true, Record: WeaponAttackRecord{ItemID: "crossbow", Loading: true}}
	a, _, err = ApplyWeaponAttack(s, nil, crossbow)
	if err != nil || a.AttacksRemaining != 1 {
		t.Fatal(a, err)
	}
	if b, p, err := ApplyWeaponAttack(a, nil, crossbow); err == nil || !reflect.DeepEqual(b, State{}) || p != nil {
		t.Fatal("loading accepted twice", b, p, err)
	}
	b, _, err = ApplyWeaponAttack(a, nil, normal)
	if err != nil || b.AttacksRemaining != 0 {
		t.Fatal(b, err)
	}
}

package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func targetFixture(p ruleset.Ref) WeaponTargetState {
	return WeaponTargetState{
		Profile: p, ID: "enemy", Target: WeaponTarget{AC: 5, Creature: true, Size: "medium"},
		Life:   health.LifeState{HP: health.State{Maximum: 20, Current: 20}, Status: health.ActiveLife},
		ZeroHP: health.DeathSavesAtZero, Speed: 30,
		ConSave: &roll.Request{D20: true, Terms: []roll.Term{{ID: "con", Name: "Constitution", Flat: 2}}},
	}
}

func TestTargetVexDamageAndConsumptionOnMiss(t *testing.T) {
	s, turn := ownedWeaponFixture(t, ruleset.DnD2024)
	p := s.Draft.Progression.Profile
	item := starterOwned(t, p, "sword", "shortsword", 1, false)
	c := OwnedWeaponContext{Items: []inventory.Instance{item}, ItemID: item.ID, Mode: weapon.Melee, Hands: 1, Stat: check.DEX, Distance: 5, Eligible: true}
	target := targetFixture(p)
	target.Life.HP.Temporary = 3
	target.Defenses = []damage.Defense{{Type: damage.Piercing, Kind: damage.Resistance}}
	timeline := MasteryTimeline{Profile: p}
	f := roll.Faces{D20: []int{10}}
	d := WeaponDamageFaces{Initial: []int{4}}
	r, err := ExecuteOwnedWeaponAgainstTarget(s, turn, c, target, timeline, WeaponResolutionChoice{UseMastery: true}, WeaponResolutionDice{Attack: &f, Damage: &d}, TargetMasteryChoice{EffectID: "vex"})
	if err != nil || r.Mitigation.After != 3 || r.Target.Life.HP.Temporary != 0 || r.Target.Life.HP.Current != 20 || len(r.Timeline.Effects) != 1 || r.Timeline.Effects[0].Property != weapon.Vex || target.Life.HP.Temporary != 3 || len(timeline.Effects) != 0 {
		t.Fatal(r, err)
	}
	r.Timeline, err = applyTimedMastery(r.Timeline, "sap", target.ID, turn.Actor, weapon.Sap)
	if err != nil {
		t.Fatal(err)
	}
	r.Target.Target.AC = 100
	f.D20[0] = 2
	next, err := ExecuteOwnedWeaponAgainstTarget(r.Attack.Build, r.Attack.Turn, c, r.Target, r.Timeline, WeaponResolutionChoice{}, WeaponResolutionDice{Attack: &f}, TargetMasteryChoice{})
	if err != nil || next.Attack.Outcome.Kind != inventory.AttackMiss || next.Attack.Outcome.Roll.Advantage || next.Attack.Outcome.Roll.Disadvantage || len(next.Timeline.Effects) != 0 || len(r.Timeline.Effects) != 2 || next.Attack.Turn.AttacksRemaining != 0 {
		t.Fatal(next, err)
	}
	target.Defenses = []damage.Defense{{Type: damage.Piercing, Kind: damage.Immunity}}
	f.D20[0] = 10
	r, err = ExecuteOwnedWeaponAgainstTarget(s, turn, c, target, timeline, WeaponResolutionChoice{UseMastery: true}, WeaponResolutionDice{Attack: &f, Damage: &d}, TargetMasteryChoice{})
	if err != nil || r.Mitigation.After != 0 || len(r.Timeline.Effects) != 0 || r.Target.Life.HP.Temporary != 3 {
		t.Fatal(r, err)
	}
}

func TestTargetToppleAndProneAttack(t *testing.T) {
	s, turn := ownedWeaponFixture(t, ruleset.DnD2024)
	s.Draft.Progression.Steps[0].WeaponMastery = []string{"trident", "shortsword", "longbow"}
	p := s.Draft.Progression.Profile
	item := starterOwned(t, p, "trident", "trident", 1, false)
	c := OwnedWeaponContext{Items: []inventory.Instance{item}, ItemID: item.ID, Mode: weapon.Melee, Hands: 1, Distance: 5, Eligible: true}
	target := targetFixture(p)
	timeline := MasteryTimeline{Profile: p}
	f, save := roll.Faces{D20: []int{10}}, roll.Faces{D20: []int{3}}
	d := WeaponDamageFaces{Initial: []int{4}}
	input := WeaponResolutionDice{Attack: &f, Damage: &d}
	choice := WeaponResolutionChoice{UseMastery: true}
	if r, err := ExecuteOwnedWeaponAgainstTarget(s, turn, c, target, timeline, choice, input, TargetMasteryChoice{}); err == nil || !reflect.DeepEqual(r, TargetWeaponResult{}) {
		t.Fatal("missing save accepted", r, err)
	}
	r, err := ExecuteOwnedWeaponAgainstTarget(s, turn, c, target, timeline, choice, input, TargetMasteryChoice{ToppleFaces: &save})
	if err != nil || r.ToppleSave.Total != 5 || !r.Target.Prone || r.Target.Life.HP.Current != 16 || target.Prone || !turn.MainAvailable {
		t.Fatal(r, err)
	}
	f.D20 = []int{2, 10}
	next, err := ExecuteOwnedWeaponAgainstTarget(r.Attack.Build, r.Attack.Turn, c, r.Target, r.Timeline, WeaponResolutionChoice{}, input, TargetMasteryChoice{})
	if err != nil || !next.Attack.Outcome.Roll.Advantage || next.Target.Life.HP.Current != 12 {
		t.Fatal(next, err)
	}
	target.ProneImmune = true
	f.D20 = []int{10}
	r, err = ExecuteOwnedWeaponAgainstTarget(s, turn, c, target, timeline, choice, input, TargetMasteryChoice{})
	if err != nil || r.Target.Prone || r.ToppleSave != nil {
		t.Fatal(r, err)
	}
}

func TestTargetGrazePushSlowAndZeroHP(t *testing.T) {
	s, turn := ownedWeaponFixture(t, ruleset.DnD2024)
	s.Draft.Base.STR = 14
	s.Draft.Progression.Steps[0].WeaponMastery = []string{"greatsword", "warhammer", "longbow"}
	p := s.Draft.Progression.Profile
	timeline := MasteryTimeline{Profile: p}
	target := targetFixture(p)
	target.Target.AC = 100
	item := starterOwned(t, p, "greatsword", "greatsword", 1, false)
	c := OwnedWeaponContext{Items: []inventory.Instance{item}, ItemID: item.ID, Mode: weapon.Melee, Hands: 2, Distance: 5, Eligible: true}
	// Changing STR does not change the stored HP or pool maxima.
	f := roll.Faces{D20: []int{1}}
	choice := WeaponResolutionChoice{UseMastery: true}
	r, err := ExecuteOwnedWeaponAgainstTarget(s, turn, c, target, timeline, choice, WeaponResolutionDice{Attack: &f}, TargetMasteryChoice{})
	if err != nil || r.Attack.Outcome.Kind != inventory.AttackMiss || r.Mitigation.After != 2 || r.Target.Life.HP.Current != 18 {
		t.Fatal(r, err)
	}
	target.Target.AC = 5
	item = starterOwned(t, p, "hammer", "warhammer", 1, false)
	c.Items, c.ItemID, c.Hands = []inventory.Instance{item}, item.ID, 1
	f.D20[0] = 10
	d := WeaponDamageFaces{Initial: []int{4}}
	input := WeaponResolutionDice{Attack: &f, Damage: &d}
	r, err = ExecuteOwnedWeaponAgainstTarget(s, turn, c, target, timeline, choice, input, TargetMasteryChoice{PushFeet: 5, PushConfirmed: true})
	if err != nil || r.PushFeet != 5 || r.Target.Life.HP.Current != 14 {
		t.Fatal(r, err)
	}
	target.Target.Size = "huge"
	if r, err := ExecuteOwnedWeaponAgainstTarget(s, turn, c, target, timeline, choice, input, TargetMasteryChoice{PushFeet: 5, PushConfirmed: true}); err == nil || !reflect.DeepEqual(r, TargetWeaponResult{}) {
		t.Fatal("invalid push accepted", r, err)
	}
	target.Target.Size = "medium"
	bow := starterOwned(t, p, "bow", "longbow", 1, false)
	ammo := starterOwned(t, p, "arrows", "arrow", 2, true)
	c = OwnedWeaponContext{Items: []inventory.Instance{bow, ammo}, ItemID: bow.ID, AmmunitionItemID: ammo.ID, Mode: weapon.Ranged, Hands: 2, Distance: 30, Eligible: true}
	r, err = ExecuteOwnedWeaponAgainstTarget(s, turn, c, target, timeline, choice, input, TargetMasteryChoice{EffectID: "slow"})
	if err != nil || r.EffectiveSpeed != 20 || r.Attack.Items[1].Quantity != 1 {
		t.Fatal(r, err)
	}
	target.Life.HP.Current = 1
	target.ZeroHP = health.DeathAtZero
	r, err = ExecuteOwnedWeaponAgainstTarget(s, turn, c, target, timeline, choice, input, TargetMasteryChoice{})
	if err != nil || r.Target.Life.Status != health.TerminalLife || len(r.Timeline.Effects) != 0 || r.EffectiveSpeed != 0 {
		t.Fatal(r, err)
	}
}

func TestTargetAttackProfileAndZeroHPGuard(t *testing.T) {
	s, turn := ownedWeaponFixture(t, ruleset.DnD2014)
	p := s.Draft.Progression.Profile
	item := starterOwned(t, p, "club", "club", 1, false)
	c := OwnedWeaponContext{Items: []inventory.Instance{item}, ItemID: item.ID, Mode: weapon.Melee, Hands: 1, Distance: 5, Eligible: true}
	target := targetFixture(p)
	timeline := MasteryTimeline{Profile: p}
	f := roll.Faces{D20: []int{10}}
	d := WeaponDamageFaces{Initial: []int{3}}
	input := WeaponResolutionDice{Attack: &f, Damage: &d}
	r, err := ExecuteOwnedWeaponAgainstTarget(s, turn, c, target, timeline, WeaponResolutionChoice{}, input, TargetMasteryChoice{})
	if err != nil || r.Target.Life.HP.Current != 17 || len(r.Timeline.Effects) != 0 {
		t.Fatal(r, err)
	}
	target.Profile.Edition = ruleset.DnD2024
	if _, err := ExecuteOwnedWeaponAgainstTarget(s, turn, c, target, timeline, WeaponResolutionChoice{}, input, TargetMasteryChoice{}); err == nil {
		t.Fatal("cross-edition target accepted")
	}
	target.Profile = p
	target.Life.HP.Current = 0
	target.Life.Status = health.UnstableLife
	if _, err := ExecuteOwnedWeaponAgainstTarget(s, turn, c, target, timeline, WeaponResolutionChoice{}, input, TargetMasteryChoice{}); err == nil {
		t.Fatal("unconscious target treated as ordinary active creature")
	}
}

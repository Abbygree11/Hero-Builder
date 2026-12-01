package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestWeaponChampionCriticalNaturalAndDamage(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := builderDraftFixture(t, edition)
		q := WeaponAttackRequest{WeaponID: "rapier", Mode: weapon.Melee, Hands: 1, Stat: check.DEX}
		target := WeaponTarget{AC: 100, Creature: true, Size: "medium"}
		f := roll.Faces{D20: []int{19}}
		dmg := WeaponDamageFaces{Initial: []int{3, 5}}
		r, err := ResolveBuilderWeaponAttack(d, q, target, WeaponResolutionChoice{}, WeaponResolutionDice{Attack: &f, Damage: &dmg})
		if err != nil || r.Kind != inventory.AttackCritical || r.Critical.Threshold != 19 || r.Damage.Total != 11 {
			t.Fatal(r, err)
		}
		f.D20[0] = 1
		target.AC = 0
		r, err = ResolveBuilderWeaponAttack(d, q, target, WeaponResolutionChoice{}, WeaponResolutionDice{Attack: &f})
		if err != nil || r.Kind != inventory.AttackMiss || r.Damage != nil {
			t.Fatal(r, err)
		}
		d.Progression.Steps = d.Progression.Steps[:1]
		d.Choices.Wizard = nil
		f.D20[0] = 19
		target.AC = 100
		r, err = ResolveBuilderWeaponAttack(d, q, target, WeaponResolutionChoice{}, WeaponResolutionDice{Attack: &f})
		if err != nil || r.Kind != inventory.AttackMiss || r.Critical.Threshold != 20 {
			t.Fatal(r, err)
		}
	}
}

func TestWeaponMasteryCandidates(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2024)
	d.Base.STR = 14
	d.Progression.Steps[0].WeaponMastery = []string{"greatsword", "warhammer", "trident"}
	d.Progression.Steps[3].WeaponMastery = []string{"longsword"}
	target := WeaponTarget{AC: 100, Creature: true, Size: "medium"}
	f := roll.Faces{D20: []int{5}}
	q := WeaponAttackRequest{WeaponID: "greatsword", Mode: weapon.Melee, Hands: 2}
	c := WeaponResolutionChoice{UseMastery: true}
	r, err := ResolveBuilderWeaponAttack(d, q, target, c, WeaponResolutionDice{Attack: &f})
	if err != nil || r.Kind != inventory.AttackMiss || r.Mastery.GrazeDamage != 2 || r.Mastery.DamageType != damage.Slashing || r.Damage != nil {
		t.Fatal(r, err)
	}
	target.AC = 5
	dmg := WeaponDamageFaces{Initial: []int{4}}
	input := WeaponResolutionDice{Attack: &f, Damage: &dmg}
	q = WeaponAttackRequest{WeaponID: "warhammer", Mode: weapon.Melee, Hands: 1}
	r, err = ResolveBuilderWeaponAttack(d, q, target, c, input)
	if err != nil || r.Mastery.PushMaxFeet != 10 {
		t.Fatal(r, err)
	}
	target.Size = "huge"
	r, err = ResolveBuilderWeaponAttack(d, q, target, c, input)
	if err != nil || r.Mastery != (MasteryCandidate{}) {
		t.Fatal(r, err)
	}
	q.WeaponID = "trident"
	r, err = ResolveBuilderWeaponAttack(d, q, target, c, input)
	if err != nil || r.Mastery.SaveDC != 13 || r.Mastery.SaveStat != check.CON || r.Mastery.ConditionOnFailure != "prone" {
		t.Fatal(r, err)
	}
	q.WeaponID = "longsword"
	r, err = ResolveBuilderWeaponAttack(d, q, target, c, input)
	if err != nil || !r.Mastery.NextAttackDisadvantage || r.Mastery.RequiresDamage {
		t.Fatal(r, err)
	}
	q.WeaponID = "shortsword"
	if r, err := ResolveBuilderWeaponAttack(d, q, target, c, input); err == nil || !reflect.DeepEqual(r, WeaponOutcome{}) {
		t.Fatal("unlearned mastery accepted", r, err)
	}
	d.Progression.Steps[0].WeaponMastery = []string{"shortsword", "club", "dagger"}
	q.WeaponID = "shortsword"
	r, err = ResolveBuilderWeaponAttack(d, q, target, c, input)
	if err != nil || !r.Mastery.NextAttackAdvantage || !r.Mastery.RequiresDamage || r.Mastery.Expires != "end-of-attacker-next-turn" {
		t.Fatal(r, err)
	}
	q.WeaponID = "club"
	r, err = ResolveBuilderWeaponAttack(d, q, target, c, input)
	if err != nil || r.Mastery.SpeedReduction != 10 || !r.Mastery.RequiresDamage {
		t.Fatal(r, err)
	}
	q.WeaponID = "dagger"
	r, err = ResolveBuilderWeaponAttack(d, q, target, c, input)
	if err != nil || r.Mastery != (MasteryCandidate{}) {
		t.Fatal("Nick is not a hit effect", r, err)
	}
}

func TestWeaponTacticalMasterAndSuperiorCriticalUseClassLevel(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2024)
	d.Progression.Steps = d.Progression.Steps[:4]
	d.Choices.Wizard = nil
	d.Progression.Steps[0].WeaponMastery = []string{"longsword", "dagger", "club"}
	d.Progression.Steps[3].WeaponMastery = []string{"trident"}
	q := WeaponAttackRequest{WeaponID: "longsword", Mode: weapon.Melee, Hands: 1}
	c := WeaponResolutionChoice{UseMastery: true, TacticalReplace: weapon.Push}
	target := WeaponTarget{AC: 5, Creature: true, Size: "medium"}
	f := roll.Faces{D20: []int{10}}
	dmg := WeaponDamageFaces{Initial: []int{4}}
	input := WeaponResolutionDice{Attack: &f, Damage: &dmg}
	if _, err := ResolveBuilderWeaponAttack(d, q, target, c, input); err == nil {
		t.Fatal("early Tactical Master")
	}
	for n := 5; n <= 15; n++ {
		step := BuilderLevel{ClassID: "fighter", HPMode: health.Fixed}
		switch n {
		case 6, 8, 12, 14:
			step.ASI = []BuilderIncrease{{Stat: effect.STR, Amount: 2}}
		}
		d.Progression.Steps = append(d.Progression.Steps, step)
		if n == 9 {
			r, err := ResolveBuilderWeaponAttack(d, q, target, c, input)
			if err != nil || r.Mastery.PushMaxFeet != 10 || r.Critical.Threshold != 19 {
				t.Fatal(r, err)
			}
		}
	}
	p, err := PreviewBuilderWeaponAttack(d, q)
	if err != nil || p.CriticalThreshold != 18 || !p.TacticalMaster || p.Mastery != weapon.Sap {
		t.Fatal(p, err)
	}
}

func TestWeaponUnknownAC(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := builderDraftFixture(t, edition)
		q := WeaponAttackRequest{WeaponID: "rapier", Mode: weapon.Melee, Hands: 1, Stat: check.DEX}
		target := WeaponTarget{UnknownAC: true}
		f := roll.Faces{D20: []int{10}}
		resolve := func(input WeaponResolutionDice) WeaponOutcome {
			t.Helper()
			r, err := ResolveBuilderWeaponAttack(d, q, target, WeaponResolutionChoice{}, input)
			if err != nil {
				t.Fatal(err)
			}
			return r
		}
		r := resolve(WeaponResolutionDice{Attack: &f})
		if r.Kind != inventory.AttackUnresolved || r.Roll.Natural != 10 || r.Damage != nil || r.Mastery != (MasteryCandidate{}) {
			t.Fatal(r)
		}
		dmg := WeaponDamageFaces{Initial: []int{4}}
		r = resolve(WeaponResolutionDice{Attack: &f, Damage: &dmg})
		if r.Kind != inventory.AttackUnresolved || r.Damage == nil || r.Damage.Total != 7 {
			t.Fatal(r)
		}
		r = resolve(WeaponResolutionDice{RNG: func(sides int) (int, error) {
			if sides == 20 {
				return 10, nil
			}
			return 4, nil
		}})
		if r.Kind != inventory.AttackUnresolved || r.Damage == nil || r.Damage.Total != 7 {
			t.Fatal(r)
		}
		f.D20[0] = 1
		if r := resolve(WeaponResolutionDice{Attack: &f}); r.Kind != inventory.AttackMiss || r.Damage != nil {
			t.Fatal(r)
		}
		f.D20[0] = 19
		if r := resolve(WeaponResolutionDice{Attack: &f}); r.Kind != inventory.AttackCritical || r.Damage != nil {
			t.Fatal(r)
		}
		for _, invalid := range []WeaponTarget{{UnknownAC: true, AC: 15}, {UnknownAC: true, Creature: true, Size: "medium"}} {
			if _, err := ResolveBuilderWeaponAttack(d, q, invalid, WeaponResolutionChoice{}, WeaponResolutionDice{Attack: &f}); err == nil {
				t.Fatal("contradictory target accepted")
			}
		}
	}
}

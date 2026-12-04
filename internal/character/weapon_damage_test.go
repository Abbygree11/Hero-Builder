package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestWeaponDamagePoliciesAndExactDistribution(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := builderDraftFixture(t, edition)
		d.Progression.Steps[0].FightingStyle = "great-weapon-fighting"
		p, err := PreviewBuilderWeaponAttack(d, WeaponAttackRequest{WeaponID: "greatsword", Mode: weapon.Melee, Hands: 2, Distance: 5})
		if err != nil {
			t.Fatal(err)
		}
		plan, err := NewWeaponDamagePlan(p, false, true)
		if err != nil {
			t.Fatal(err)
		}
		faces := WeaponDamageFaces{Initial: []int{1, 2}}
		want := int64(6)
		den, weighted := uint64(36), uint64(288)
		if edition == ruleset.DnD2014 {
			faces.Rerolls = []int{1, 6}
			want, den, weighted = 7, 1296, 10800
		}
		r, err := plan.Manual(faces)
		if err != nil || r.Total != want {
			t.Fatal(r, err)
		}
		dist, err := plan.Distribution()
		if err != nil || dist.Denominator != den {
			t.Fatal(dist, err)
		}
		var sum, mean uint64
		for _, v := range dist.Outcomes {
			sum += v.Weight
			mean += uint64(v.Total) * v.Weight
		}
		if sum != den || mean != weighted {
			t.Fatal(dist, sum, mean)
		}
		draws := append(append([]int(nil), faces.Initial...), faces.Rerolls...)
		digital, err := plan.Digital(func(sides int) (int, error) {
			v := draws[0]
			draws = draws[1:]
			return v, nil
		})
		if err != nil || !reflect.DeepEqual(r, digital) || len(draws) != 0 {
			t.Fatal(digital, err)
		}
		critical, err := NewWeaponDamagePlan(p, true, false)
		if err != nil || critical.DiceCount() != 4 {
			t.Fatal(critical, err)
		}
		rolled, err := critical.Manual(WeaponDamageFaces{Initial: []int{1, 2, 3, 4}})
		if err != nil || rolled.Total != 10 {
			t.Fatal(rolled, err)
		}
	}
}

func TestWeaponDamageRejectsExtraFacesAndFloors(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2014)
	d.Base.STR = 8
	p, err := PreviewBuilderWeaponAttack(d, WeaponAttackRequest{WeaponID: "club", Mode: weapon.Melee, Hands: 1})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := NewWeaponDamagePlan(p, false, false)
	if err != nil {
		t.Fatal(err)
	}
	r, err := plan.Manual(WeaponDamageFaces{Initial: []int{1}})
	if err != nil || r.Total != 0 {
		t.Fatal(r, err)
	}
	dist, err := plan.Distribution()
	if err != nil || dist.Outcomes[0] != (DamageWeight{Total: 0, Weight: 1}) {
		t.Fatal(dist, err)
	}
	for _, f := range []WeaponDamageFaces{
		{}, {Initial: []int{0}}, {Initial: []int{5}}, {Initial: []int{1}, Rerolls: []int{2}},
	} {
		if r, err := plan.Manual(f); err == nil || !reflect.DeepEqual(r, WeaponDamageResult{}) {
			t.Fatal("invalid dice accepted", r, err)
		}
	}
	if _, err := NewWeaponDamagePlan(p, false, true); err == nil {
		t.Fatal("unavailable style accepted")
	}
}

func TestBrutalCriticalWeaponDice(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := builderDraftFixture(t, edition)
		p, err := PreviewBuilderWeaponAttack(d, WeaponAttackRequest{WeaponID: "greatsword", Mode: weapon.Melee, Hands: 2, Distance: 5})
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct{ level, extra int }{{8, 0}, {9, 1}, {12, 1}, {13, 2}, {16, 2}, {17, 3}} {
			want := tc.extra
			if edition == ruleset.DnD2024 {
				want = 0
			}
			p.BrutalCriticalDice = starterBrutalCriticalDice(p.Profile, tc.level, p.Mode)
			if p.BrutalCriticalDice != want || starterBrutalCriticalDice(p.Profile, tc.level, weapon.Ranged) != 0 {
				t.Fatal("wrong edition, level or attack mode", tc, p.BrutalCriticalDice)
			}
			p.SavageAttacks = edition == ruleset.DnD2014
			normal, err := NewWeaponDamagePlan(p, false, false)
			if err != nil || normal.DiceCount() != 2 {
				t.Fatal("normal damage changed", err)
			}
			critical, err := NewWeaponDamagePlan(p, true, false)
			count := 4 + want
			if p.SavageAttacks {
				count++
			}
			if err != nil || critical.DiceCount() != count {
				t.Fatal("critical damage dice", err, count)
			}
			faces := make([]int, count)
			for i := range faces {
				faces[i] = 2
			}
			manual, err := critical.Manual(WeaponDamageFaces{Initial: faces})
			if err != nil || manual.Total != int64(count*2+p.Damage[0].Flat) {
				t.Fatal("manual critical", manual, err)
			}
			digital, err := critical.Digital(func(int) (int, error) { return 2, nil })
			if err != nil || !reflect.DeepEqual(manual, digital) {
				t.Fatal("digital critical", digital, err)
			}
			dist, err := critical.Distribution()
			if err != nil {
				t.Fatal(err)
			}
			var sum uint64
			for _, row := range dist.Outcomes {
				sum += row.Weight
			}
			if sum != dist.Denominator {
				t.Fatal("distribution weights", sum, dist.Denominator)
			}
		}
		p.BrutalCriticalDice = 4
		if _, err := NewWeaponDamagePlan(p, true, false); err == nil {
			t.Fatal("invalid critical dice accepted")
		}
	}
}

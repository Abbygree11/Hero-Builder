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

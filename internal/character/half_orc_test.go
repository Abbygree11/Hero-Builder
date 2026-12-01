package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func halfOrcDocument(t *testing.T) Document {
	t.Helper()
	d := completeStarterDocument(t, ruleset.DnD2014)
	s := &d.Draft.Origin.Selection
	s.SpeciesID, s.VariantID = "half-orc", ""
	delete(s.Choices, "dwarf")
	out, err := InitializeStarterDocument(d)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestHalfOrcSavageAttacks(t *testing.T) {
	d := halfOrcDocument(t)
	for _, tc := range []struct {
		id    string
		mode  weapon.Kind
		hands int
		crit  int
	}{
		{"greatsword", weapon.Melee, 2, 5},
		{"longsword", weapon.Melee, 1, 3},
		{"longsword", weapon.Melee, 2, 3},
		{"dagger", weapon.Ranged, 1, 2},
		{"longbow", weapon.Ranged, 2, 2},
	} {
		q := WeaponAttackRequest{WeaponID: tc.id, Mode: tc.mode, Hands: tc.hands, Distance: 5}
		p, err := PreviewBuilderWeaponAttack(*d.Draft, q)
		if err != nil {
			t.Fatal(tc, err)
		}
		normal, err := NewWeaponDamagePlan(p, false, false)
		if err != nil || normal.DiceCount() != p.Damage[0].Dice.Count {
			t.Fatal(tc, normal, err)
		}
		crit, err := NewWeaponDamagePlan(p, true, false)
		if err != nil || crit.DiceCount() != tc.crit {
			t.Fatal(tc, crit, err)
		}
		faces := make([]int, tc.crit)
		for i := range faces {
			faces[i] = 3
		}
		f := roll.Faces{D20: []int{20}}
		damage := WeaponDamageFaces{Initial: faces}
		r, err := ResolveBuilderWeaponAttack(*d.Draft, q, WeaponTarget{AC: 100}, WeaponResolutionChoice{}, WeaponResolutionDice{Attack: &f, Damage: &damage})
		if err != nil || r.Damage == nil || r.Damage.Total != int64(tc.crit*3+p.Damage[0].Flat) {
			t.Fatal(tc, r, err)
		}
		dist, err := crit.Distribution()
		if err != nil {
			t.Fatal(err)
		}
		var sum uint64
		for _, x := range dist.Outcomes {
			sum += x.Weight
		}
		if sum != dist.Denominator {
			t.Fatal("invalid distribution")
		}
	}
}

func TestHalfOrcRelentlessEndurance(t *testing.T) {
	d := halfOrcDocument(t)
	hp := d.Starter.CurrentHP
	if d.Starter.Remaining[RelentlessEndurancePoolID] != 1 {
		t.Fatal("missing pool")
	}
	for _, amount := range []int64{0, hp - 1, hp * 2} {
		if _, err := ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: amount, UseRelentlessEndurance: true}}); err == nil {
			t.Fatal("accepted ineligible endurance", amount)
		}
	}
	c := StarterLifeChange{Damage: &StarterDamage{Amount: hp, UseRelentlessEndurance: true}}
	r, err := ApplyStarterLife(d, c)
	if err != nil || r.Starter.CurrentHP != 1 || r.Starter.Conditions.Status != health.ActiveLife || r.Starter.Remaining[RelentlessEndurancePoolID] != 0 || d.Starter.CurrentHP != hp {
		t.Fatal(r, err)
	}
	if _, err := ApplyStarterLife(r, StarterLifeChange{Damage: &StarterDamage{Amount: 1, UseRelentlessEndurance: true}}); err == nil {
		t.Fatal("second use accepted")
	}
	b, err := EncodeDocument(r)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := DecodeDocument(b)
	if err != nil || !reflect.DeepEqual(r, saved) {
		t.Fatal(err)
	}
	short, err := ApplyStarterRest(saved, ConfirmedStarterRest{Event: resource.ShortRest}, 1, 3600)
	if err != nil || short.Starter.Remaining[RelentlessEndurancePoolID] != 0 {
		t.Fatal(short, err)
	}
	long, err := ApplyStarterRest(short, ConfirmedStarterRest{Event: resource.LongRest}, 3, 28800)
	if err != nil || long.Starter.Remaining[RelentlessEndurancePoolID] != 1 {
		t.Fatal(long, err)
	}
	normal, err := ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: hp}})
	if err != nil || normal.Starter.CurrentHP != 0 || normal.Starter.Remaining[RelentlessEndurancePoolID] != 1 {
		t.Fatal(normal, err)
	}
	other, err := InitializeStarterDocument(completeStarterDocument(t, ruleset.DnD2024))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyStarterLife(other, StarterLifeChange{Damage: &StarterDamage{Amount: other.Starter.CurrentHP, UseRelentlessEndurance: true}}); err == nil {
		t.Fatal("unacquired feature accepted")
	}
}

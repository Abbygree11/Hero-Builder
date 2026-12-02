package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestWeaponAttackFinesseArcheryAndThrown(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := builderDraftFixture(t, edition)
		d.Progression.Steps[0].FightingStyle = "archery"
		if edition == ruleset.DnD2024 {
			d.Progression.Steps[0].WeaponMastery = []string{"dagger", "longbow", "trident"}
		}
		q := WeaponAttackRequest{WeaponID: "longbow", Mode: weapon.Ranged, Hands: 2, Distance: 151}
		r, err := PreviewBuilderWeaponAttack(d, q)
		if err != nil || r.AttackBonus != 8 || r.ProficiencyBonus != 3 || r.StyleAttackBonus != 2 || r.Damage[0].Flat != 3 || r.Damage[0].Dice.Sides != 8 || !r.Roll.Disadvantage || r.Stat != check.DEX {
			t.Fatal(r, err)
		}
		result, err := roll.Manual(r.Roll, roll.Faces{D20: []int{15, 10}})
		if err != nil || result.Total != 18 {
			t.Fatal(result, err)
		}
		q.Advantage = true
		r, err = PreviewBuilderWeaponAttack(d, q)
		if err != nil || r.Roll.Advantage || r.Roll.Disadvantage {
			t.Fatal("advantage cancellation", r, err)
		}
		q = WeaponAttackRequest{WeaponID: "dagger", Mode: weapon.Ranged, Hands: 1, Stat: check.DEX, Distance: 20}
		r, err = PreviewBuilderWeaponAttack(d, q)
		if err != nil || r.AttackBonus != 6 || r.StyleAttackBonus != 0 || r.Damage[0].Flat != 3 || r.Roll.Disadvantage {
			t.Fatal("thrown melee weapon received archery", r, err)
		}
		want := weapon.Mastery("")
		if edition == ruleset.DnD2024 {
			want = weapon.Nick
		}
		if r.Mastery != want {
			t.Fatal("wrong edition mastery", r)
		}
		q = WeaponAttackRequest{WeaponID: "dart", Mode: weapon.Ranged, Hands: 1, Stat: check.STR, Distance: 20}
		r, err = PreviewBuilderWeaponAttack(d, q)
		if err != nil || r.AttackBonus != 5 || r.Damage[0].Flat != 0 {
			t.Fatal("ranged finesse weapon", r, err)
		}
	}
}

func TestWeaponAttackGripStylesAndHeavy(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := builderDraftFixture(t, edition)
		d.Progression.Steps[0].FightingStyle = "great-weapon-fighting"
		q := WeaponAttackRequest{WeaponID: "trident", Mode: weapon.Melee, Hands: 2, Distance: 5}
		r, err := PreviewBuilderWeaponAttack(d, q)
		sides, rule := 8, RerollLowOnce2014
		if edition == ruleset.DnD2024 {
			sides, rule = 10, MinimumThree2024
		}
		if err != nil || r.Damage[0].Dice.Sides != sides || r.DiceRule != rule || r.Roll.Disadvantage {
			t.Fatal(r, err)
		}
		q.Hands = 1
		r, err = PreviewBuilderWeaponAttack(d, q)
		if err != nil || r.Damage[0].Dice.Sides != sides-2 || r.DiceRule != OrdinaryWeaponDice {
			t.Fatal(r, err)
		}
		q = WeaponAttackRequest{WeaponID: "greatsword", Mode: weapon.Melee, Hands: 2, Distance: 5}
		r, err = PreviewBuilderWeaponAttack(d, q)
		if err != nil || r.Roll.Disadvantage != (edition == ruleset.DnD2024) || r.DiceRule != rule {
			t.Fatal("heavy rule differs by edition", r, err)
		}
	}
	d := builderDraftFixture(t, ruleset.DnD2014)
	d.Progression.Steps[0].FightingStyle = "dueling"
	q := WeaponAttackRequest{WeaponID: "longsword", Mode: weapon.Melee, Hands: 1, Shield: true, Distance: 5}
	r, err := PreviewBuilderWeaponAttack(d, q)
	if err != nil || r.StyleDamageBonus != 2 || r.Damage[0].Flat != 2 {
		t.Fatal(r, err)
	}
	q.Shield, q.OtherWeapon = false, true
	r, err = PreviewBuilderWeaponAttack(d, q)
	if err != nil || r.StyleDamageBonus != 0 {
		t.Fatal(r, err)
	}
}

func TestWeaponAttackOriginAndClassTraining(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := builderDraftFixture(t, edition)
		d.Progression.Steps = []BuilderLevel{{ClassID: "wizard", HPMode: health.First}}
		d.Choices.Skills = []check.Skill{check.Arcana, check.History}
		q := WeaponAttackRequest{WeaponID: "battleaxe", Mode: weapon.Melee, Hands: 1, Distance: 5}
		r, err := PreviewBuilderWeaponAttack(d, q)
		want := 0
		if edition == ruleset.DnD2014 {
			want = 2
		}
		if err != nil || r.ProficiencyBonus != want || r.AttackBonus != int64(want) {
			t.Fatal("dwarven weapon training", r, err)
		}
		q.WeaponID = "mace"
		r, err = PreviewBuilderWeaponAttack(d, q)
		want = 0
		if edition == ruleset.DnD2024 {
			want = 2
		}
		if err != nil || r.ProficiencyBonus != want {
			t.Fatal("wizard weapon training", r, err)
		}
	}
	d := builderDraftFixture(t, ruleset.DnD2014)
	q := WeaponAttackRequest{WeaponID: "handaxe", Mode: weapon.Melee, Hands: 1, Distance: 5}
	r, err := PreviewBuilderWeaponAttack(d, q)
	if err != nil || len(r.TrainingSources) != 2 || r.ProficiencyBonus != 3 || r.AttackBonus != 3 {
		t.Fatal("overlapping training must not stack", r, err)
	}
}

func TestWeaponAttackRejectsInvalidContext(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2024)
	for _, q := range []WeaponAttackRequest{
		{WeaponID: "unknown", Mode: weapon.Melee, Hands: 1},
		{WeaponID: "greatsword", Mode: weapon.Melee, Hands: 1},
		{WeaponID: "dagger", Mode: weapon.Melee, Hands: 2},
		{WeaponID: "greatsword", Mode: weapon.Melee, Hands: 2, Shield: true},
		{WeaponID: "sling", Mode: weapon.Ranged, Hands: 1, Shield: true},
		{WeaponID: "longsword", Mode: weapon.Ranged, Hands: 1},
		{WeaponID: "longbow", Mode: weapon.Melee, Hands: 2},
		{WeaponID: "longbow", Mode: weapon.Ranged, Hands: 2, Distance: 601},
		{WeaponID: "dagger", Mode: weapon.Melee, Hands: 1, Distance: 6},
		{WeaponID: "dagger", Mode: weapon.Ranged, Hands: 1, Distance: -1},
		{WeaponID: "dagger", Mode: weapon.Melee, Hands: 1, Stat: check.INT},
		{WeaponID: "mace", Mode: weapon.Melee, Hands: 1, Stat: check.DEX},
	} {
		if r, err := PreviewBuilderWeaponAttack(d, q); err == nil || !reflect.DeepEqual(r, WeaponAttackPreview{}) {
			t.Fatal("invalid context accepted", q, r, err)
		}
	}
}

func TestSavedWeaponAttackUsesCurrentMasteryAndNoMutation(t *testing.T) {
	s := savedTransitionFixture(t, ruleset.DnD2024)
	s.Draft.Progression.Steps[0].WeaponMastery = []string{"dagger", "greatsword", "longbow"}
	s.Draft.Progression.Steps[3].WeaponMastery = []string{"trident"}
	r, err := CompleteSavedStarterRest(s, ConfirmedStarterRest{Event: resource.LongRest, Mastery: &WeaponMasteryReplacement{From: "dagger", To: "mace"}})
	if err != nil {
		t.Fatal(err)
	}
	r.Build.Remaining["magic:slot:1"] = 0
	before, err := EncodeSavedStarterBuild(r.Build)
	if err != nil {
		t.Fatal(err)
	}
	q := WeaponAttackRequest{WeaponID: "mace", Mode: weapon.Melee, Hands: 1, Distance: 5}
	v, err := PreviewSavedWeaponAttack(r.Build, q)
	if err != nil || v.Mastery != weapon.Sap {
		t.Fatal(v, err)
	}
	v.Weapon.Dice.Sides = 100
	v.Damage[0].Dice.Sides = 100
	v.TrainingSources[0] = "unknown"
	v, err = PreviewSavedWeaponAttack(r.Build, q)
	if err != nil || v.Damage[0].Dice.Sides != 6 || v.Weapon.Dice.Sides != 6 || v.TrainingSources[0] == "unknown" {
		t.Fatal("preview not independent", v, err)
	}
	q.WeaponID = "dagger"
	v, err = PreviewSavedWeaponAttack(r.Build, q)
	if err != nil || v.Mastery != "" {
		t.Fatal("old mastery not removed", v, err)
	}
	after, err := EncodeSavedStarterBuild(r.Build)
	if err != nil || string(before) != string(after) {
		t.Fatal("attack preview mutated save", err)
	}
}

func TestExpandedWeaponReach(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := builderDraftFixture(t, edition)
		q := WeaponAttackRequest{WeaponID: "glaive", Mode: weapon.Melee, Hands: 2, Distance: 10}
		r, err := PreviewBuilderWeaponAttack(d, q)
		if err != nil || !r.Weapon.Has(weapon.Reach) || r.Damage[0].Dice.Sides != 10 {
			t.Fatal(r, err)
		}
		q.Distance = 11
		if _, err := PreviewBuilderWeaponAttack(d, q); err == nil {
			t.Fatal("attack outside reach accepted")
		}
		q.WeaponID, q.Distance = "greatsword", 10
		if _, err := PreviewBuilderWeaponAttack(d, q); err == nil {
			t.Fatal("ordinary weapon received extended reach")
		}
	}
}

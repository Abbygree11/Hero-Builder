package character

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestMulticlassMasteryRestRoundTrip(t *testing.T) {
	d, err := InitializeStarterDocument(completeStarterDocument(t, ruleset.DnD2024))
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := ProjectStarterSheet(d, 1)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, row := range sheet.Development.NextClasses {
		if row.ClassID == "rogue" {
			found = row.WeaponMasteryRequired == 2 && slices.Contains(row.WeaponMasteryOptions, "dagger")
		}
	}
	if !found {
		t.Fatal("rogue must have independent mastery options")
	}
	step := BuilderLevel{ClassID: "rogue", HPMode: health.Fixed, SkillGrants: []check.Skill{check.Acrobatics},
		Expertise: []check.Skill{check.Athletics, check.Perception}, WeaponMastery: []string{"dagger", "shortbow"}}
	plan, err := ProjectStarterAdvancementPlan(d, step)
	if err != nil {
		t.Fatal(err)
	}
	mode := health.PreserveMissing
	policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{}}, NewRemaining: map[string]int64{}}
	for _, pool := range plan.Pools {
		if pool.Before == nil {
			policies.NewRemaining[pool.ID] = int64(pool.After)
		} else {
			policies.Resize.Resources[pool.ID] = resource.PreserveSpent
		}
	}
	d, err = ApplyStarterAdvancement(d, StarterLevelChange{Level: step, Policies: policies})
	if err != nil {
		t.Fatal(err)
	}
	id := fmt.Sprintf("acquired:%064x", 1)
	d, err = ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "dagger", Quantity: 1}}, id)
	if err != nil {
		t.Fatal(err)
	}
	c := StarterWeaponChange{ItemID: id, Mode: weapon.Melee, Hands: 1, Distance: 5, Eligible: true, Choice: WeaponResolutionChoice{UseMastery: true}}
	before, err := ProjectStarterWeapon(d, 1, c)
	if err != nil || before.Mastery != weapon.Nick {
		t.Fatal("acquired mastery", before, err)
	}
	attack := c
	attack.Attack = roll.Faces{D20: []int{15}}
	attack.Target = WeaponTarget{AC: 5, Creature: true, Size: "medium"}
	attack.Damage = &WeaponDamageFaces{Initial: []int{3}}
	d, err = ApplyStarterWeaponAttack(d, attack)
	if err != nil {
		t.Fatal(err)
	}
	digital := c
	digital.Target = attack.Target
	d, err = ApplyStarterDigitalWeaponAttack(d, digital, func(sides int) (int, error) {
		return sides, nil
	})
	if err != nil {
		t.Fatal("digital mastery attack", err)
	}
	history := d.Starter.RollHistory
	seq := d.Starter.Lifecycle.Sequence + 1
	changes := []WeaponMasteryReplacement{
		{ClassID: "fighter", From: "longbow", To: "mace"},
		{ClassID: "rogue", From: "dagger", To: "shortsword"},
		{ClassID: "rogue", From: "shortbow", To: "mace"},
	}
	request := ConfirmedStarterRest{Event: resource.LongRest, MasteryChanges: changes}
	bad := request
	bad.MasteryChanges = append(slices.Clone(changes), WeaponMasteryReplacement{ClassID: "fighter", From: "dagger", To: "rapier"})
	if _, err := ApplyStarterRest(d, bad, seq, 28800); err == nil {
		t.Fatal("excess fighter replacement")
	}
	if _, err := ApplyStarterRest(d, ConfirmedStarterRest{Event: resource.ShortRest, MasteryChanges: changes}, seq, 3600); err == nil {
		t.Fatal("short-rest replacement")
	}
	next, err := ApplyStarterRest(d, request, seq, 28800)
	if err != nil {
		t.Fatal(err)
	}
	b, err := EncodeDocument(next)
	if err != nil {
		t.Fatal(err)
	}
	next, err = DecodeDocument(b)
	if err != nil {
		t.Fatal(err)
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		t.Fatal(err)
	}
	m := v.Build.Preview.Starter.Preview.Progression.WeaponMastery
	if !m.HasForClass("fighter", "dagger") || m.HasForClass("rogue", "dagger") ||
		!m.HasForClass("fighter", "mace") || !m.HasForClass("rogue", "mace") ||
		m.Limit != 5 || len(m.Selections) != 5 || len(m.Weapons) != 4 ||
		len(d.Draft.Progression.MasteryChanges) != 0 || len(next.Draft.Progression.MasteryChanges) != 3 ||
		!reflect.DeepEqual(history, next.Starter.RollHistory) {
		t.Fatal("class replacement, reload, or historical evidence", m)
	}
	after, err := ProjectStarterWeapon(next, 2, c)
	if err != nil || after.Mastery != weapon.Nick {
		t.Fatal("fighter's overlapping choice was lost", after, err)
	}
	next, err = ApplyStarterRest(next, ConfirmedStarterRest{Event: resource.LongRest, MasteryChanges: []WeaponMasteryReplacement{
		{ClassID: "fighter", From: "dagger", To: "rapier"},
	}}, next.Starter.Lifecycle.Sequence+1, 28800)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ProjectStarterWeapon(next, 3, c); err == nil {
		t.Fatal("mastery was accepted after removing last source")
	}
	c.Choice.UseMastery = false
	after, err = ProjectStarterWeapon(next, 3, c)
	if err != nil || after.Mastery != "" || !reflect.DeepEqual(history, next.Starter.RollHistory) {
		t.Fatal("last source removed or history changed", after, err)
	}
}

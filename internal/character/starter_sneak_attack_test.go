package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestSneakAttackConditionsAndScaling(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeStarterDocument(t, edition)
		p := ProgressionPreview{Progression: progression.Result{Profile: d.Profile, Classes: []magic.ClassLevel{{ClassID: "rogue", Level: 5}, {ClassID: "fighter", Level: 5}}}}
		w, err := weapon.Lookup(d.Profile, weapon.StarterCatalogID, weapon.StarterVersion, "rapier")
		if err != nil {
			t.Fatal(err)
		}
		preview := WeaponAttackPreview{Profile: d.Profile, Weapon: w, Mode: weapon.Melee, CriticalThreshold: 20, Damage: damage.Formula{{Type: damage.Piercing, Dice: &dice.Pool{Count: 1, Sides: 8}, Flat: 3}}, Roll: roll.Request{D20: true, Advantage: true}}
		if err := addStarterSneakAttack(p, action.State{}, &preview, true, false); err != nil || len(preview.Damage) != 2 || preview.Damage[1].Dice.Count != 3 {
			t.Fatal("sneak attack class scaling", err)
		}
		crit, err := NewWeaponDamagePlan(preview, true, false)
		if err != nil {
			t.Fatal(err)
		}
		result, err := crit.Manual(WeaponDamageFaces{Initial: []int{4, 4}, Extra: []int{2, 2, 2, 2, 2, 2}})
		if err != nil || result.Total != 23 {
			t.Fatal("critical extra dice", result, err)
		}
		preview.Damage = preview.Damage[:1]
		preview.Roll.Advantage, preview.Roll.Disadvantage = false, true
		if err := addStarterSneakAttack(p, action.State{}, &preview, true, true); err == nil {
			t.Fatal("disadvantage allowed")
		}
		preview.Roll.Disadvantage = false
		if err := addStarterSneakAttack(p, action.State{}, &preview, true, false); err == nil {
			t.Fatal("missing qualification")
		}
		if err := addStarterSneakAttack(p, action.State{SneakAttackUsed: true}, &preview, true, true); err == nil {
			t.Fatal("duplicate use")
		}
		if err := addStarterSneakAttack(p, action.State{}, &preview, true, true); err != nil {
			t.Fatal("confirmed ally", err)
		}
		s, err := action.NewState(d.Profile, action.Tracked, "hero")
		if err != nil {
			t.Fatal(err)
		}
		s, err = action.StartTurn(s, 1, "hero", action.Allowance{AttacksPerAction: 1})
		if err != nil {
			t.Fatal(err)
		}
		s, _, err = action.ApplyWeaponAttack(s, nil, action.WeaponAttackUse{Eligible: true, Record: action.WeaponAttackRecord{ItemID: "rapier", MeleeWeapon: true}})
		if err != nil {
			t.Fatal(err)
		}
		miss, err := finishStarterSneakAttack(s, true, WeaponOutcome{Kind: inventory.AttackMiss})
		if err != nil || miss.SneakAttackUsed {
			t.Fatal("miss consumed sneak attack", err)
		}
		hit, err := finishStarterSneakAttack(s, true, WeaponOutcome{Kind: inventory.AttackHit})
		if err != nil || !hit.SneakAttackUsed || s.SneakAttackUsed {
			t.Fatal("hit consumption", err)
		}
		hit, err = action.StartTurn(hit, 2, "hero", action.Allowance{AttacksPerAction: 1})
		if err != nil || hit.SneakAttackUsed {
			t.Fatal("next turn", err)
		}
	}
}

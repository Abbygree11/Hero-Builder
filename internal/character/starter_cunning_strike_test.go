package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestCunningStrikeCostsAndEligibility(t *testing.T) {
	profile := completeStarterDocument(t, ruleset.DnD2024).Profile
	for _, tc := range []struct {
		level int
		ids   []string
		kit   bool
		trip  bool
	}{{4, []string{"withdraw"}, false, false}, {5, []string{"daze"}, false, false}, {5, []string{"poison"}, false, false}, {5, []string{"trip"}, false, false}, {5, []string{"withdraw", "trip"}, false, true}, {11, []string{"withdraw", "withdraw"}, false, false}, {14, []string{"knock-out", "daze"}, false, false}} {
		if _, err := starterCunningStrikeCandidates(profile, tc.level, 4, 3, tc.ids, true, tc.kit, tc.trip); err == nil {
			t.Fatal("invalid choice accepted", tc)
		}
	}
	rows, err := starterCunningStrikeCandidates(profile, 14, 5, 4, []string{"knock-out", "withdraw"}, true, false, false)
	if err != nil || len(rows) != 2 || rows[0].SaveDC != 17 || !rows[0].RepeatEndTurn || !rows[0].EndOnDamage || !rows[1].HalfSpeed {
		t.Fatal("devious strike", rows, err)
	}
	profile.Edition = ruleset.DnD2014
	if _, err := starterCunningStrikeCandidates(profile, 20, 6, 5, []string{"withdraw"}, true, false, false); err == nil {
		t.Fatal("legacy cunning strike")
	}
}

func TestCunningStrikeDamageBeforeCritical(t *testing.T) {
	profile := completeStarterDocument(t, ruleset.DnD2024).Profile
	p := ProgressionPreview{Progression: progression.Result{Profile: profile, Classes: []magic.ClassLevel{{ClassID: "rogue", Level: 14}}}, Snapshot: Snapshot{Proficiency: 5}}
	p.Snapshot.Abilities.Scores = ability.Scores{STR: 10, DEX: 18, CON: 10, INT: 10, WIS: 10, CHA: 10}
	makePreview := func() WeaponAttackPreview {
		return WeaponAttackPreview{Profile: profile, CriticalThreshold: 20, Roll: roll.Request{D20: true}, Damage: damage.Formula{{Type: damage.Piercing, Dice: &dice.Pool{Count: 1, Sides: 8}}, {Type: damage.Piercing, Dice: &dice.Pool{Count: 7, Sides: 6}}}}
	}
	preview := makePreview()
	c := OwnedWeaponContext{SneakAttack: true, CunningStrikes: []string{"obscure", "withdraw"}}
	if err := applyStarterCunningStrikes(p, &preview, c); err != nil || preview.Damage[1].Dice.Count != 3 {
		t.Fatal("remaining dice", err)
	}
	out, err := resolveWeaponOutcome(preview, WeaponTarget{AC: 10}, WeaponResolutionChoice{}, WeaponResolutionDice{Attack: &roll.Faces{D20: []int{20}}, Damage: &WeaponDamageFaces{Initial: []int{4, 4}, Extra: []int{2, 2, 2, 2, 2, 2}}})
	if err != nil || out.Damage.Total != 20 || len(out.CunningStrikes) != 2 {
		t.Fatal("critical after costs", out, err)
	}
	miss, err := resolveWeaponOutcome(preview, WeaponTarget{AC: 10}, WeaponResolutionChoice{}, WeaponResolutionDice{Attack: &roll.Faces{D20: []int{1}}})
	if err != nil || len(miss.CunningStrikes) != 0 {
		t.Fatal("miss produced effect", miss, err)
	}
	preview = makePreview()
	c.CunningStrikes = []string{"knock-out", "withdraw"}
	if err := applyStarterCunningStrikes(p, &preview, c); err != nil || len(preview.Damage) != 1 {
		t.Fatal("all dice spent", err)
	}
}

func TestThiefStealthAttack(t *testing.T) {
	profile := completeStarterDocument(t, ruleset.DnD2024).Profile
	ids := []string{"stealth-attack"}
	for _, level := range []int{5, 8, 9} {
		if _, err := starterCunningStrikeCandidates(profile, level, 4, 3, ids, true, false, false); err == nil {
			t.Fatal("non-Thief Stealth Attack", level)
		}
	}
	rows, err := starterCunningStrikeCandidates(profile, 9, 4, 3, ids, true, false, false, true)
	if err != nil || len(rows) != 1 || rows[0].DiceCost != 1 || rows[0].SaveDC != 0 {
		t.Fatal("Stealth Attack cost", rows, err)
	}
}

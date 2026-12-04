package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestBrutalStrikeThresholdsAndRoll(t *testing.T) {
	modern := ruleset.Ref{Edition: ruleset.DnD2024}
	legacy := ruleset.Ref{Edition: ruleset.DnD2014}
	for _, tc := range []struct {
		level, options, dice int
	}{{8, 0, 0}, {9, 2, 1}, {12, 2, 1}, {13, 4, 1}, {16, 4, 1}, {17, 4, 2}, {20, 4, 2}} {
		if len(starterBrutalStrikeOptions(modern, tc.level)) != tc.options || len(starterBrutalStrikeOptions(legacy, tc.level)) != 0 ||
			tc.options > 0 && starterBrutalStrikeDice(tc.level) != tc.dice {
			t.Fatal("wrong level or edition threshold", tc)
		}
	}
	for _, tc := range []struct {
		level int
		ids   []string
		ok    bool
	}{{8, []string{"forceful"}, false}, {9, []string{"forceful"}, true}, {9, []string{"staggering"}, false},
		{13, []string{"sundering"}, true}, {13, []string{"forceful", "hamstring"}, false}, {17, []string{"forceful", "sundering"}, true},
		{17, []string{"forceful", "forceful"}, false}, {17, []string{"unknown"}, false}} {
		if validStarterBrutalStrikeChoices(modern, tc.level, tc.ids) != tc.ok || validStarterBrutalStrikeChoices(legacy, tc.level, tc.ids) {
			t.Fatal("wrong choice validation", tc)
		}
	}
	q := roll.Request{D20: true, Advantage: true}
	if err := applyStarterBrutalStrikeRoll(&q, check.STR, 9); err != nil || q.Advantage || q.Disadvantage {
		t.Fatal("failed to forgo advantage", q, err)
	}
	for _, q := range []roll.Request{{D20: true}, {D20: true, Advantage: true, Disadvantage: true}, {D20: true, Disadvantage: true}} {
		if err := applyStarterBrutalStrikeRoll(&q, check.STR, 9); err == nil {
			t.Fatal("ineligible roll accepted")
		}
	}
	q = roll.Request{D20: true, Advantage: true}
	if err := applyStarterBrutalStrikeRoll(&q, check.DEX, 9); err == nil {
		t.Fatal("Dexterity attack accepted")
	}
}

func TestBrutalStrikeSharedWeaponAndUnarmed(t *testing.T) {
	d := testBarbarianDocument(t, ruleset.DnD2024, 17)
	id := fmt.Sprintf("acquired:%064x", 1)
	d, err := ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "dagger", Quantity: 1}}, id)
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 1, d.ID, 40)
	if err != nil {
		t.Fatal(err)
	}
	c := StarterWeaponChange{ItemID: id, Mode: weapon.Melee, Hands: 1, Stat: check.STR, Distance: 5, Eligible: true, Reckless: true, BrutalStrikes: []string{"forceful", "sundering"}}
	w, err := ProjectStarterWeapon(d, 1, c)
	if err != nil || w.Advantage || w.Disadvantage || len(w.Damage) != 2 || d.Starter.BrutalStrikeUsed {
		t.Fatal("preview not atomic or wrong roll", w, err)
	}
	bad := c
	bad.Disadvantage = true
	if _, err := ProjectStarterWeapon(d, 1, bad); err == nil {
		t.Fatal("disadvantage accepted")
	}
	c.Attack = roll.Faces{D20: []int{1}}
	d, err = ApplyStarterWeaponAttack(d, c)
	if err != nil || !d.Starter.BrutalStrikeUsed || d.Starter.LastWeaponAttack.Evidence.BrutalStrikeLevel != 17 {
		t.Fatal("miss must spend Brutal Strike", err)
	}
	use := StarterCatalogAbilityUse{ID: "unarmed-str", Roll: &StarterActionRollInput{BrutalStrikes: []string{"hamstring"}, AttackFaces: []int{1}}}
	if _, err := ApplyStarterCatalogAbility(d, use, nil); err == nil {
		t.Fatal("unarmed path bypassed used marker")
	}
	d, err = EndStarterOwnTurn(d)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 2, d.ID, 40)
	if err != nil || d.Starter.BrutalStrikeUsed {
		t.Fatal("new turn did not reset Brutal Strike", err)
	}
	d, err = ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	use.Roll = &StarterActionRollInput{Reckless: true, BrutalStrikes: []string{"hamstring", "staggering"}, AttackFaces: []int{13}, DamageFaces: []int{7, 8, 1, 2, 3, 4}}
	d, err = ApplyStarterCatalogAbility(d, use, nil)
	if err != nil || !d.Starter.BrutalStrikeUsed || !d.Starter.FrenzyReady || d.Starter.FeatureAttackPending == 0 {
		t.Fatal("combined attack pending", err)
	}
	seq := d.Starter.FeatureAttackPending
	b, err := EncodeDocument(d)
	if err != nil {
		t.Fatal(err)
	}
	d, err = DecodeDocument(b)
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterWeaponConfirmation(d, StarterWeaponConfirmation{Sequence: seq, Hit: true})
	if err != nil || d.Starter.FrenzyReady || !d.Starter.BrutalStrikeUsed {
		t.Fatal("confirmation must spend Frenzy but preserve Brutal Strike usage", err)
	}
	sheet, err := ProjectStarterSheet(d, 1)
	if err != nil || len(sheet.BrutalStrikeOptions) != 0 {
		t.Fatal("spent Brutal Strike still offered", err)
	}
	found := false
	for _, e := range sheet.RollHistory {
		if int64(e.Sequence) == seq {
			found = len(e.BrutalStrikes) == 2 && e.ActionOutcome == "hit"
		}
	}
	if !found {
		t.Fatal("confirmed external effect history missing")
	}
}

func TestBrutalStrikeUntrackedCritical(t *testing.T) {
	d := testBarbarianDocument(t, ruleset.DnD2024, 9)
	id := fmt.Sprintf("acquired:%064x", 1)
	d, err := ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "dagger", Quantity: 1}}, id)
	if err != nil {
		t.Fatal(err)
	}
	c := StarterWeaponChange{ItemID: id, Mode: weapon.Melee, Hands: 1, Stat: check.STR, Distance: 5, Eligible: true, Reckless: true, BrutalStrikes: []string{"forceful"},
		Attack: roll.Faces{D20: []int{20}}, Damage: &WeaponDamageFaces{Initial: []int{2, 3}, Extra: []int{5, 6}}}
	d, err = ApplyStarterWeaponAttack(d, c)
	if err != nil || d.Starter.BrutalStrikeUsed || len(d.Starter.LastWeaponAttack.Outcome.Damage.Extra) != 2 {
		t.Fatal("critical extra dice or untracked state", err)
	}
}

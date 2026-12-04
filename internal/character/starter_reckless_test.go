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

func TestRecklessAttackTurnAndEdition(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d := testBarbarianDocument(t, edition, 5)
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
			c := StarterWeaponChange{ItemID: id, Mode: weapon.Melee, Hands: 1, Stat: check.STR, Distance: 5, Eligible: true, Reckless: true}
			if !starterRecklessAttackEligible(edition, check.STR, true) ||
				starterRecklessAttackEligible(edition, check.DEX, true) ||
				starterRecklessAttackEligible(edition, check.STR, false) != (edition == ruleset.DnD2024) {
				t.Fatal("wrong attack eligibility")
			}
			c.Attack = roll.Faces{D20: []int{1, 1}}
			next, err := ApplyStarterWeaponAttack(d, c)
			if err != nil {
				t.Fatal(err)
			}
			if !next.Starter.RecklessAttackActive || !next.Starter.FirstAttackRolled || d.Starter.RecklessAttackActive {
				t.Fatal("first miss must activate Reckless Attack without mutating source")
			}
			if _, err := ApplyStarterWeaponAttack(next, c); err == nil {
				t.Fatal("second declaration accepted")
			}
			c.Reckless = false
			next, err = ApplyStarterWeaponAttack(next, c)
			if err != nil {
				t.Fatal("second Strength attack lost advantage", err)
			}
			next, err = EndStarterOwnTurn(next)
			if err != nil || !next.Starter.RecklessAttackActive || next.Starter.FirstAttackRolled {
				t.Fatal("incoming advantage must survive end of own turn", err)
			}
			next, err = StartStarterTurn(next, 2, next.ID, 40)
			if err != nil || next.Starter.RecklessAttackActive || next.Starter.FirstAttackRolled {
				t.Fatal("next own turn must clear Reckless Attack", err)
			}
			c.Attack = roll.Faces{D20: []int{1}}
			next, err = ApplyStarterWeaponAttack(next, c)
			if err != nil {
				t.Fatal(err)
			}
			c.Reckless = true
			c.Attack = roll.Faces{D20: []int{1, 1}}
			if _, err := ApplyStarterWeaponAttack(next, c); err == nil {
				t.Fatal("late declaration after normal miss accepted")
			}
		})
	}
}

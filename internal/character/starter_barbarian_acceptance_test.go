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

// Exercise the actual creator, advancement plan, confirmed advancement,
// projection, canonical resource ledger and reload at every class level.
func TestBarbarianPersonalAcceptanceAllLevels(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			modern := edition == ruleset.DnD2024
			beforeSTR, beforeCON := 0, 0
			testBarbarianDocumentWithVisit(t, edition, 20, func(d Document, level int) {
				t.Helper()
				v, err := ProjectStarterDocument(d)
				if err != nil {
					t.Fatal(level, err)
				}
				p := v.Build.Preview.Starter.Preview
				s, err := ProjectStarterSheet(d, 1)
				if err != nil {
					t.Fatal(level, err)
				}
				if len(s.Classes) != 1 || int(s.Classes[0].Level) != level || int(s.Level) != level {
					t.Fatal("class level", level, s.Classes)
				}
				if (s.Classes[0].SubclassID == "berserker") != (level >= 3) || s.RecklessAvailable != (level >= 2) || s.Initiative.Advantage != (level >= 7) {
					t.Fatal("subclass, Reckless, Feral Instinct", level)
				}
				extra, movement := 1, 0
				if level >= 5 {
					extra, movement = 2, 10
				}
				if p.Progression.AttacksPerAction != extra || s.BaseSpeed == nil || s.EffectiveSpeed == nil || int(*s.EffectiveSpeed)-int(*s.BaseSpeed) != movement {
					t.Fatal("extra attack or fast movement", level)
				}
				if int(s.ArmorClass) != 10+s.Modifiers.DEX+max(0, s.Modifiers.CON) {
					t.Fatal("unarmored defense", level, s.ArmorClass)
				}
				wantRage := int64(2)
				switch {
				case level >= 17:
					wantRage = 6
				case level >= 12:
					wantRage = 5
				case level >= 6:
					wantRage = 4
				case level >= 3:
					wantRage = 3
				}
				if !modern && level == 20 {
					wantRage = 0
				}
				rage := findTestCatalogAbility(t, s, "barbarian-rage")
				if int64(rage.Remaining) != wantRage || (rage.Action.Charges == 0) != (!modern && level == 20) {
					t.Fatal("rage resource", level, rage)
				}
				wantMastery := 0
				if modern {
					wantMastery = 2
					if level >= 4 {
						wantMastery++
					}
					if level >= 10 {
						wantMastery++
					}
				}
				if len(p.Progression.WeaponMastery.Weapons) != wantMastery {
					t.Fatal("weapon mastery", level, p.Progression.WeaponMastery)
				}
				retaliationLevel, intimidationLevel := 14, 10
				if modern {
					retaliationLevel, intimidationLevel = 10, 14
				}
				if s.RetaliationAvailable != (level >= retaliationLevel) {
					t.Fatal("Retaliation", level)
				}
				for id, expected := range map[string]bool{
					"barbarian-retaliation-unarmed":        level >= retaliationLevel,
					"barbarian-intimidating-presence":      !modern && level >= intimidationLevel,
					"barbarian-intimidating-presence-2024": modern && level >= intimidationLevel,
					"barbarian-frenzy-unarmed":             !modern && level >= 3,
					"barbarian-rage-end":                   !modern,
					"barbarian-rage-maintain":              modern && level < 15,
				} {
					found := false
					for _, entry := range s.CatalogAbilities {
						found = found || entry.ID == id
					}
					if found != expected {
						t.Fatal("catalog ability gate", level, id)
					}
				}
				if (rage.PounceLimit > 0) != (modern && level >= 7) || (d.Starter.Remaining["class:barbarian:persistent-rage"] > 0) != (modern && level >= 15) {
					t.Fatal("Pounce or Persistent Rage", level)
				}
				if level == 19 {
					beforeSTR, beforeCON = p.Snapshot.Abilities.Scores.STR, p.Snapshot.Abilities.Scores.CON
				}
				if level == 20 {
					cap := 24
					if modern {
						cap = 25
					}
					if p.Snapshot.Abilities.Scores.STR != min(cap, beforeSTR+4) || p.Snapshot.Abilities.Scores.CON != min(cap, beforeCON+4) {
						t.Fatal("Primal Champion", p.Snapshot.Abilities.Scores, beforeSTR, beforeCON)
					}
					next, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage"}, nil)
					if err != nil || !starterRageActive(next.Starter) {
						t.Fatal("capstone Rage", err)
					}
					b, err := EncodeDocument(next)
					if err != nil {
						t.Fatal(err)
					}
					reloaded, err := DecodeDocument(b)
					if err != nil || !starterRageActive(reloaded.Starter) || reloaded.Starter.Remaining["class:barbarian:rage"] != max(0, wantRage-1) {
						t.Fatal("capstone round trip", err)
					}
				}
			})
		})
	}
}

func TestBarbarianRetaliationWeaponAndReactionBudget(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		level := 14
		if edition == ruleset.DnD2024 {
			level = 10
		}
		d := testBarbarianDocument(t, edition, level)
		id := fmt.Sprintf("acquired:%064x", 1)
		d, err := ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "dagger", Quantity: 1}}, id)
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 30)
		if err != nil {
			t.Fatal(err)
		}
		c := StarterWeaponChange{ItemID: id, Mode: weapon.Melee, Hands: 1, Stat: check.STR, Distance: 5, Eligible: true, Retaliation: true}
		bad := c
		bad.Distance = 10
		if _, err := ProjectStarterWeapon(d, 1, bad); err == nil {
			t.Fatal("remote Retaliation allowed")
		}
		view, err := ProjectStarterWeapon(d, 1, c)
		if err != nil || !view.Available || view.Cost != action.Reaction {
			t.Fatal("reaction preview", view, err)
		}
		c.Attack = roll.Faces{D20: []int{1}}
		next, err := ApplyStarterWeaponAttack(d, c)
		if err != nil || next.Starter.Turn.ReactionAvailable || !next.Starter.Turn.MainAvailable || !next.Starter.Turn.BonusAvailable || !d.Starter.Turn.ReactionAvailable {
			t.Fatal("reaction transaction", err)
		}
		if _, err := ApplyStarterCatalogAbility(next, StarterCatalogAbilityUse{ID: "barbarian-retaliation"}, nil); err == nil {
			t.Fatal("second reaction allowed")
		}
		b, err := EncodeDocument(next)
		if err != nil {
			t.Fatal(err)
		}
		next, err = DecodeDocument(b)
		if err != nil || !next.Starter.LastWeaponAttack.Input.Retaliation || next.Starter.Turn.ReactionAvailable {
			t.Fatal("reaction evidence round trip", err)
		}
		next, err = EndStarterOwnTurn(next)
		if err != nil {
			t.Fatal(err)
		}
		next, err = StartStarterTurn(next, 2, next.ID, 30)
		if err != nil {
			t.Fatal(err)
		}
		next, err = ApplyStarterCatalogAbility(next, StarterCatalogAbilityUse{ID: "barbarian-retaliation-unarmed", Roll: &StarterActionRollInput{AttackFaces: []int{1}}}, nil)
		if err != nil || next.Starter.Turn.ReactionAvailable || !next.Starter.Turn.MainAvailable || !next.Starter.Turn.BonusAvailable {
			t.Fatal("unarmed reaction cost", err)
		}
	}
}

func TestBarbarianTrackedRageEndAndModernExpiration(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := testBarbarianDocument(t, edition, 3)
		d, err := ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 30)
		if err != nil {
			t.Fatal(err)
		}
		legacy := edition == ruleset.DnD2014
		d, err = ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage", LegacyFrenzy: legacy}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := StartStarterTurn(d, 2, d.ID, 30); err == nil {
			t.Fatal("skipped Rage turn-end gate")
		}
		if _, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage-end"}, nil); err == nil {
			t.Fatal("end Rage not available in this context")
		}
		d, err = EndStarterOwnTurnWithContext(d, "", legacy)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 2, d.ID, 30)
		if err != nil {
			t.Fatal(err)
		}
		if legacy {
			d, err = ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage-end"}, nil)
			if err != nil || d.Starter.Turn.BonusAvailable || d.Starter.Conditions.Exhaustion != 1 {
				t.Fatal("voluntary Rage end", err)
			}
		} else {
			d, err = EndStarterOwnTurn(d)
			if err != nil {
				t.Fatal(err)
			}
		}
		if starterRageActive(d.Starter) {
			t.Fatal("Rage did not end", edition)
		}
	}
}

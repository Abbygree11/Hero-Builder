package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestFighterPersonalAcceptanceAllLevels(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			modern := edition == ruleset.DnD2024
			testFighterDocumentWithVisit(t, edition, 20, func(d Document, level int) {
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
				if len(s.Classes) != 1 || int(s.Level) != level || int(s.Classes[0].Level) != level || (s.Classes[0].SubclassID == "champion") != (level >= 3) {
					t.Fatal("class progression", level, s.Classes)
				}
				attacks := 1
				if level >= 5 {
					attacks = 2
				}
				if level >= 11 {
					attacks = 3
				}
				if level == 20 {
					attacks = 4
				}
				if p.Progression.AttacksPerAction != attacks {
					t.Fatal("Extra Attack", level, p.Progression.AttacksPerAction)
				}
				styleLevel := 10
				if modern {
					styleLevel = 7
				}
				if !p.Progression.FightingStyles.Has("defense") || p.Progression.FightingStyles.Has("archery") != (level >= styleLevel) {
					t.Fatal("fighting styles", level)
				}
				wind, surge, indomitable := int64(1), int64(0), int64(0)
				if modern {
					wind = 2
					if level >= 4 {
						wind = 3
					}
					if level >= 10 {
						wind = 4
					}
				}
				if level >= 2 {
					surge = 1
				}
				if level >= 9 {
					indomitable = 1
				}
				if level >= 13 {
					indomitable = 2
				}
				if level >= 17 {
					surge, indomitable = 2, 3
				}
				if d.Starter.Remaining[progression.SecondWindPoolID] != wind || d.Starter.Remaining[progression.ActionSurgePoolID] != surge || d.Starter.Remaining[progression.IndomitablePoolID] != indomitable {
					t.Fatal("canonical resources", level, d.Starter.Remaining)
				}
				mastery := 0
				if modern {
					mastery = 3
					if level >= 4 {
						mastery++
					}
					if level >= 10 {
						mastery++
					}
					if level >= 16 {
						mastery++
					}
				}
				if len(p.Progression.WeaponMastery.Weapons) != mastery || s.HeroicWarrior != (modern && level >= 10) ||
					s.StudiedAttacksAvailable != (modern && level >= 13) || s.TacticalMindAvailable != (modern && level >= 2) ||
					(s.TacticalShiftLimit > 0) != (modern && level >= 5) || s.Initiative.Advantage != (modern && level >= 3) ||
					starterChampionDefyDeath(p) != (modern && level >= 18) {
					t.Fatal("personal feature gates", level)
				}
				threshold := 20
				if level >= 3 {
					threshold = 19
				}
				if level >= 15 {
					threshold = 18
				}
				id := fmt.Sprintf("acquired:%064x", 1)
				armed, err := ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "dagger", Quantity: 1}}, id)
				if err != nil {
					t.Fatal(level, err)
				}
				view, err := ProjectStarterWeapon(armed, 1, StarterWeaponChange{ItemID: id, Mode: weapon.Melee, Hands: 1, Stat: check.STR, Distance: 5, Eligible: true})
				if err != nil || int(view.CriticalThreshold) != threshold {
					t.Fatal("weapon critical range", level, view, err)
				}
				if modern && starterUnarmedCriticalThreshold(p, true) != threshold || !modern && starterUnarmedCriticalThreshold(p, true) != 20 {
					t.Fatal("unarmed critical range", level)
				}
				if level == 20 {
					b, err := EncodeDocument(d)
					if err != nil {
						t.Fatal(err)
					}
					reloaded, err := DecodeDocument(b)
					if err != nil || reloaded.Starter.Remaining[progression.SecondWindPoolID] != wind {
						t.Fatal("final round trip", err)
					}
				}
			})
		})
	}
}

func TestFighterSurgeAndSurvivorTransactions(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := testFighterDocument(t, edition, 18)
		manual, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "fighter-action-surge"}, nil)
		if err != nil || manual.Starter.Remaining[progression.ActionSurgePoolID] != 1 {
			t.Fatal("untracked Action Surge", err)
		}
		d, err = ApplyStarterManualHP(d, 1)
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 30)
		if err != nil || d.Starter.CurrentHP <= 1 {
			t.Fatal("Survivor healing", err)
		}
		d, err = ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "fighter-action-surge"}, nil)
		if err != nil || !d.Starter.Turn.SurgeAvailable || d.Starter.Remaining[progression.ActionSurgePoolID] != 1 {
			t.Fatal("tracked Action Surge", err)
		}
		if _, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "fighter-action-surge"}, nil); err == nil {
			t.Fatal("duplicate surge")
		}
		for i := 0; i < 2; i++ {
			d, err = ApplyStarterManualSpend(d, StarterManualSpend{Cost: action.Main, Confirmed: true})
			if err != nil {
				t.Fatal(err)
			}
		}
		if d.Starter.Turn.MainAvailable || d.Starter.Turn.SurgeAvailable {
			t.Fatal("extra action not consumed")
		}
		d, err = EndStarterOwnTurn(d)
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterTracking(d, action.Untracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterRest(d, ConfirmedStarterRest{Event: resource.ShortRest}, d.Starter.Lifecycle.Sequence+1, 3600)
		if err != nil || d.Starter.Remaining[progression.ActionSurgePoolID] != 2 {
			t.Fatal("Surge recovery", err)
		}
	}
}

func TestChampionHeroicInspirationAndStudiedAttacks(t *testing.T) {
	d := testFighterDocument(t, ruleset.DnD2024, 15)
	d, err := ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 1, d.ID, 30)
	if err != nil || !d.Starter.HeroicInspiration {
		t.Fatal("Heroic Warrior grant", err)
	}
	d, err = ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.AbilityCheck, ID: "str", Advantage: true, Faces: &roll.Faces{D20: []int{20, 3}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	prev := d.Starter.RollHistory[len(d.Starter.RollHistory)-1]
	face := 1
	d, err = ApplyStarterHeroicInspiration(d, StarterHeroicInspirationUse{Operation: "reroll", Sequence: prev.Sequence, Index: 0, Face: &face}, nil)
	if err != nil || d.Starter.HeroicInspiration {
		t.Fatal("Heroic Inspiration spend", err)
	}
	f := d.Starter.RollHistory[len(d.Starter.RollHistory)-1].Free
	if f.Result.Natural != 3 || f.Faces.D20[0] != 1 || f.Faces.D20[1] != 3 || f.HeroicReroll == nil {
		t.Fatal("single die reroll must keep worse new result")
	}
	d, err = EndStarterOwnTurn(d)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 2, d.ID, 30)
	if err != nil || !d.Starter.HeroicInspiration {
		t.Fatal("next-turn refill", err)
	}
	ac := 100
	d, err = ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "unarmed-str", Roll: &StarterActionRollInput{TargetAC: &ac, StudiedAttack: true, AttackFaces: []int{1, 18}}}, nil)
	if err != nil {
		t.Fatal("unarmed critical", err)
	}
	s, err := ProjectStarterSheet(d, 1)
	if err != nil || s.ChampionCriticalMoveLimit <= 0 || !d.Starter.HeroicInspiration {
		t.Fatal("critical movement offer", err)
	}
	c := StarterChampionCriticalMove{Sequence: int64(s.ChampionCriticalSequence), Distance: s.ChampionCriticalMoveLimit}
	bad := c
	bad.Distance++
	if _, err := ApplyStarterChampionCriticalMove(d, bad); err == nil {
		t.Fatal("excess critical movement")
	}
	before := d.Starter.Turn
	d, err = ApplyStarterChampionCriticalMove(d, c)
	if err != nil || d.Starter.ChampionCriticalPending != 0 || before.MovementRemaining != d.Starter.Turn.MovementRemaining {
		t.Fatal("critical movement transaction", err)
	}
	if _, err := ApplyStarterChampionCriticalMove(d, c); err == nil {
		t.Fatal("duplicate critical movement")
	}
	b, err := EncodeDocument(d)
	if err != nil {
		t.Fatal(err)
	}
	d, err = DecodeDocument(b)
	if err != nil || !d.Starter.HeroicInspiration {
		t.Fatal("Heroic Inspiration round trip", err)
	}
}

func TestStudiedAttacksEditionAndClassGate(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := testFighterDocument(t, edition, 13)
		id := fmt.Sprintf("acquired:%064x", 1)
		d, err := ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "dagger", Quantity: 1}}, id)
		if err != nil {
			t.Fatal(err)
		}
		c := StarterWeaponChange{ItemID: id, Mode: weapon.Melee, Hands: 1, Stat: check.STR, Distance: 5, Eligible: true, StudiedAttack: true}
		v, err := ProjectStarterWeapon(d, 1, c)
		if edition == ruleset.DnD2014 {
			if err == nil {
				t.Fatal("legacy Studied Attacks")
			}
			continue
		}
		if err != nil || !v.Advantage {
			t.Fatal("studied attack advantage", err)
		}
		c.Disadvantage = true
		v, err = ProjectStarterWeapon(d, 1, c)
		if err != nil || v.Advantage || v.Disadvantage {
			t.Fatal("advantage cancellation", v, err)
		}
	}
}

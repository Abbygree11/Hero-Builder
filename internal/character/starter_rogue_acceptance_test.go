package character

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func testRogueDocumentWithVisit(t *testing.T, edition ruleset.EditionID, target int, visit func(Document, int)) Document {
	t.Helper()
	d := completeStarterDocument(t, edition)
	d.Draft.Progression.Steps[0] = BuilderLevel{ClassID: "rogue", HPMode: health.First, Expertise: []check.Skill{check.Stealth, check.Perception}}
	d.Draft.Choices.Skills = []check.Skill{check.Acrobatics, check.SleightOfHand, check.Stealth, check.Perception}
	if edition == ruleset.DnD2024 {
		d.Draft.Progression.Steps[0].WeaponMastery = []string{"dagger", "shortbow"}
		d.Draft.Progression.Steps[0].RogueLanguage = "celestial"
	}
	catalog, err := ProjectCreatorCatalog(d.Profile)
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range catalog.Classes {
		if class.ID != "rogue" {
			continue
		}
		if edition == ruleset.DnD2014 {
			d.Draft.Choices.Equipment = &StarterEquipmentChoices{ClassPackage: "gold", GoldRolls: make([]int, class.GoldDice)}
			for i := range d.Draft.Choices.Equipment.GoldRolls {
				d.Draft.Choices.Equipment.GoldRolls[i] = 4
			}
		} else {
			d.Draft.Choices.Equipment = &StarterEquipmentChoices{ClassPackage: class.GoldPackage}
		}
	}
	d, err = InitializeStarterDocument(d)
	if err != nil {
		t.Fatal(err)
	}
	if visit != nil {
		visit(d, 1)
	}
	for level := 2; level <= target; level++ {
		step := BuilderLevel{ClassID: "rogue", HPMode: health.Fixed}
		if level == 3 {
			step.SubclassID = "thief"
		}
		switch level {
		case 6:
			step.Expertise = []check.Skill{check.Acrobatics, check.SleightOfHand}
		case 4, 8, 10, 12, 16, 19:
			v, err := ProjectStarterDocument(d)
			if err != nil {
				t.Fatal(err)
			}
			s := v.Build.Preview.Starter.Preview.Progression.Scores
			for _, candidate := range []struct {
				stat  effect.Stat
				value int
			}{{effect.DEX, s.DEX}, {effect.WIS, s.WIS}, {effect.CON, s.CON}, {effect.INT, s.INT}, {effect.CHA, s.CHA}, {effect.STR, s.STR}} {
				if candidate.value <= 18 {
					step.ASI = []BuilderIncrease{{Stat: candidate.stat, Amount: 2}}
					break
				}
			}
		}
		plan, err := ProjectStarterAdvancementPlan(d, step)
		if err != nil {
			t.Fatal("rogue plan", edition, level, err)
		}
		hp := health.PreserveMissing
		policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &hp, Resources: map[string]resource.ResizeMode{}}, NewRemaining: map[string]int64{}}
		for _, pool := range plan.Pools {
			if pool.Removed {
				t.Fatal("unexpected removed rogue pool", pool)
			}
			if pool.Before == nil {
				policies.NewRemaining[pool.ID] = int64(pool.After)
			} else {
				policies.Resize.Resources[pool.ID] = resource.PreserveSpent
			}
		}
		d, err = ApplyStarterAdvancement(d, StarterLevelChange{Level: step, Policies: policies})
		if err != nil {
			t.Fatal("rogue advancement", edition, level, err)
		}
		if visit != nil {
			visit(d, level)
		}
	}
	return d
}

func TestRoguePersonalAcceptanceAllLevels(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			modern := edition == ruleset.DnD2024
			testRogueDocumentWithVisit(t, edition, 20, func(d Document, level int) {
				v, err := ProjectStarterDocument(d)
				if err != nil {
					t.Fatal(level, err)
				}
				p := v.Build.Preview.Starter.Preview
				s, err := ProjectStarterSheet(d, 1)
				if err != nil {
					t.Fatal(level, err)
				}
				if !slices.Contains(s.Languages, "thieves-cant") {
					t.Fatal("missing Thieves Cant", level)
				}
				if modern && !slices.Contains(s.Languages, "celestial") {
					t.Fatal("missing rogue bonus language", level)
				}
				if len(s.Classes) != 1 || int(s.Level) != level || (s.Classes[0].SubclassID == "thief") != (level >= 3) || starterSneakAttackDice(p) != (level+1)/2 {
					t.Fatal("class progression", level, s.Classes)
				}
				for id, expected := range map[string]bool{
					"rogue-main-dash":          level >= 2,
					"rogue-dash":               level >= 2,
					"rogue-fast-hands-sleight": level >= 3,
					"rogue-steady-aim":         modern && level >= 3,
					"rogue-stroke-of-luck":     level >= 20,
					"rogue-stroke-hit":         !modern && level >= 20,
				} {
					found := slices.ContainsFunc(s.CatalogAbilities, func(a SheetCatalogAbility) bool { return a.ID == id })
					if found != expected {
						t.Fatal("catalog ability gate", level, id)
					}
				}
				limit := 3
				if modern && level >= 13 {
					limit = 4
				}
				if int(s.AttunementLimit) != limit || s.ThiefReflexes != (level >= 17) || s.RogueElusive != (level >= 18) || (s.RogueBlindsense == 10) != (!modern && level >= 14) {
					t.Fatal("rogue personal passives", level)
				}
				if (s.ThiefClimbSpeed != nil) != (modern && level >= 3) || s.ThiefLegacyClimb != (!modern && level >= 3) {
					t.Fatal("Second-Story Work", level)
				}
				reliable := 11
				if modern {
					reliable = 7
				}
				for _, c := range s.Checks {
					if c.Kind == check.SkillCheck && c.ID == string(check.Stealth) && (c.MinimumD20 == 10) != (level >= reliable) {
						t.Fatal("Reliable Talent", level, c)
					}
				}
				if level == 20 {
					b, err := EncodeDocument(d)
					if err != nil {
						t.Fatal(err)
					}
					reloaded, err := DecodeDocument(b)
					if err != nil || reloaded.Starter.Remaining["class:rogue:stroke-of-luck"] != 1 {
						t.Fatal("Stroke of Luck round trip", err)
					}
				}
			})
		})
	}
}

func TestRogueTrackedActionsAndMagicDevice(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d := testRogueDocumentWithVisit(t, edition, 20, nil)
			must := func(next Document, err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
				d = next
			}
			use := func(id string) {
				t.Helper()
				must(ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: id}, nil))
			}
			must(ApplyStarterTracking(d, action.Tracked))
			must(StartStarterTurn(d, 1, d.ID, 30))
			baseMovement := d.Starter.Turn.MovementRemaining
			use("rogue-main-dash")
			dashDistance := d.Starter.Turn.MovementRemaining - baseMovement
			if dashDistance <= 0 {
				t.Fatal("Dash must grant movement")
			}
			use("rogue-dash")
			if d.Starter.Turn.MainAvailable || d.Starter.Turn.BonusAvailable || d.Starter.Movement.DashCount != 2 || d.Starter.Turn.MovementRemaining != baseMovement+2*dashDistance {
				t.Fatal("double Dash", d.Starter.Turn)
			}
			must(StartStarterTurn(d, 2, d.ID, 30))
			must(ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "rogue-fast-hands-sleight", Roll: &StarterActionRollInput{AttackFaces: []int{2}}}, nil))
			f := d.Starter.RollHistory[len(d.Starter.RollHistory)-1].Free
			if d.Starter.Turn.BonusAvailable || f.CheckID != string(check.SleightOfHand) || f.Request.MinimumD20 != 10 {
				t.Fatal("Fast Hands check", f)
			}
			must(StartStarterTurn(d, 3, d.ID, 30))
			if edition == ruleset.DnD2014 {
				v, err := ProjectStarterDocument(d)
				if err != nil {
					t.Fatal(err)
				}
				limit, ok := starterSupremeSneakLimit(d, v)
				if !ok || limit <= 0 {
					t.Fatal("Supreme Sneak unavailable")
				}
				must(ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SkillCheck, ID: "stealth", UseSupremeSneak: true, Faces: &roll.Faces{D20: []int{2, 15}}}, nil))
				if d.Starter.Turn.MovementRemaining != limit {
					t.Fatal("Supreme Sneak movement cap")
				}
				if _, err := ApplyStarterManualSpend(d, StarterManualSpend{Cost: action.Move, Distance: limit + 1, Confirmed: true}); err == nil {
					t.Fatal("Supreme Sneak allowed excess movement")
				}
			}
			if edition == ruleset.DnD2024 {
				use("rogue-steady-aim")
				if !starterSteadyAimReady(d.Starter) || d.Starter.Turn.MovementRemaining != 0 || d.Starter.Turn.BonusAvailable {
					t.Fatal("Steady Aim", d.Starter.Turn)
				}
				if _, err := ApplyStarterManualSpend(d, StarterManualSpend{Cost: action.Move, Distance: 1, Confirmed: true}); err == nil {
					t.Fatal("movement after Steady Aim")
				}
				use("rogue-steady-aim-external")
				if starterSteadyAimReady(d.Starter) || d.Starter.Turn.MovementRemaining != 0 {
					t.Fatal("external attack consumed wrong state")
				}
			}
			must(ApplyStarterTracking(d, action.Untracked))
			use("rogue-stroke-of-luck")
			if d.Starter.Remaining["class:rogue:stroke-of-luck"] != 0 {
				t.Fatal("capstone resource")
			}
			if _, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "rogue-stroke-of-luck"}, nil); err == nil {
				t.Fatal("repeat Stroke of Luck")
			}
			must(ApplyStarterRest(d, ConfirmedStarterRest{Event: resource.ShortRest}, d.Starter.Lifecycle.Sequence+1, 3600))
			if d.Starter.Remaining["class:rogue:stroke-of-luck"] != 1 {
				t.Fatal("capstone rest")
			}
			if edition != ruleset.DnD2024 {
				return
			}
			wand, scroll := fmt.Sprintf("acquired:%064x", 1), fmt.Sprintf("acquired:%064x", 2)
			must(ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-magic-items", ItemID: "wand-of-magic-missiles", Quantity: 1}}, wand))
			six, one := 6, 1
			must(ApplyStarterTracking(d, action.Tracked))
			must(StartStarterTurn(d, 1, d.ID, 30))
			must(ApplyStarterInventory(d, StarterInventoryChange{SpendCharges: &StarterChargeSpend{InstanceID: wand, Amount: 3, ThiefFace: &six, FastHands: true}}, ""))
			if d.Starter.Turn.BonusAvailable || !d.Starter.Turn.MainAvailable {
				t.Fatal("Fast Hands magic item cost")
			}
			must(ApplyStarterTracking(d, action.Untracked))
			if d.Starter.ItemCharges[wand] != 7 {
				t.Fatal("charge preserved")
			}
			must(ApplyStarterInventory(d, StarterInventoryChange{SpendCharges: &StarterChargeSpend{InstanceID: wand, Amount: 3, ThiefFace: &one}}, ""))
			if d.Starter.ItemCharges[wand] != 4 {
				t.Fatal("charge spent")
			}
			must(ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: starterScrollCatalogID, ItemID: "fireball", Quantity: 2}}, scroll))
			must(ApplyStarterInventory(d, StarterInventoryChange{CastScroll: &StarterScrollUse{InstanceID: scroll, ClassID: "rogue", Faces: []int{1}}}, ""))
			if d.Starter.LastScroll.Check == nil || d.Starter.LastScroll.DC != 13 || d.Starter.LastScroll.Check.CheckID != string(check.Arcana) {
				t.Fatal("scroll Arcana", d.Starter.LastScroll)
			}
			must(ApplyStarterInventory(d, StarterInventoryChange{CastScroll: &StarterScrollUse{InstanceID: scroll, ClassID: "rogue", Faces: []int{20}}}, ""))
			if d.Starter.LastScroll.Check.Result.Total < 13 || slices.ContainsFunc(d.Starter.Items, func(i inventory.Instance) bool { return i.ID == scroll }) {
				t.Fatal("scroll consumption")
			}
		})
	}
}

func TestRogueReactionAttackLedger(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeStarterDocument(t, edition)
		s, err := action.NewState(d.Profile, action.Tracked, "hero")
		if err != nil {
			t.Fatal(err)
		}
		s, err = action.StartTurn(s, 1, "other", action.Allowance{})
		if err != nil {
			t.Fatal(err)
		}
		s, _, err = action.Apply(s, nil, action.Use{Cost: action.Reaction, Eligible: true, ReactionConfirmed: true})
		if err != nil {
			t.Fatal(err)
		}
		s.ReactionWeaponAttack = true
		s, err = action.MarkSneakAttack(s)
		if err != nil || !s.SneakAttackUsed || s.ReactionAvailable {
			t.Fatal("reaction Sneak Attack", s, err)
		}
		if _, err := action.MarkSneakAttack(s); err == nil {
			t.Fatal("duplicate Sneak Attack on same turn")
		}
		s, err = action.StartTurn(s, 2, "hero", action.Allowance{AttacksPerAction: 1})
		if err != nil || s.SneakAttackUsed || !s.ReactionAvailable {
			t.Fatal("next own turn reset", s, err)
		}
	}
}

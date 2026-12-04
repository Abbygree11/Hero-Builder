package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestMonkReturnUsesOneReactionAndExistingPool(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d := completeStarterDocument(t, edition)
			d.Draft.Progression.Steps[0] = BuilderLevel{ClassID: "monk", HPMode: health.First, ToolGrants: []string{"lute"}}
			d.Draft.Choices.Skills = []check.Skill{check.Acrobatics, check.Stealth}
			catalog, err := ProjectCreatorCatalog(d.Profile)
			if err != nil {
				t.Fatal(err)
			}
			for _, class := range catalog.Classes {
				if class.ID != "monk" {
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
			for _, subclass := range []string{"", "open-hand"} {
				level := BuilderLevel{ClassID: "monk", HPMode: health.Fixed, SubclassID: subclass}
				plan, err := ProjectStarterAdvancementPlan(d, level)
				if err != nil {
					t.Fatal(err)
				}
				hp := health.ClampCurrent
				policies := StarterAdvancementPolicies{
					Resize:       ResizePolicies{HP: &hp, Resources: map[string]resource.ResizeMode{}},
					NewRemaining: map[string]int64{},
				}
				for _, pool := range plan.Pools {
					if pool.Before == nil {
						policies.NewRemaining[pool.ID] = int64(pool.After)
					} else {
						policies.Resize.Resources[pool.ID] = resource.PreserveSpent
					}
				}
				d, err = ApplyStarterAdvancement(d, StarterLevelChange{Level: level, Policies: policies})
				if err != nil {
					t.Fatal(err)
				}
			}
			d, err = ApplyStarterTracking(d, action.Tracked)
			if err != nil {
				t.Fatal(err)
			}
			d, err = StartStarterTurn(d, 1, d.ID, 25)
			if err != nil {
				t.Fatal(err)
			}
			view, err := ProjectStarterDocument(d)
			if err != nil {
				t.Fatal(err)
			}
			snap := view.Build.Preview.Starter.Preview.Snapshot
			mods, err := snap.Abilities.Scores.Modifiers(ability.Standard)
			if err != nil {
				t.Fatal(err)
			}
			targetAC := 10
			redirect := StarterMonkReturn{Trigger: "missile", Distance: 25, Roll: StarterActionRollInput{TargetAC: &targetAC, AttackFaces: []int{15, 17}, DamageFaces: []int{3}}}
			id, pool := "monk-return-missile", "class:monk:ki"
			phase, wantDamage := "attack", 3+mods.DEX
			if edition == ruleset.DnD2024 {
				redirect = StarterMonkReturn{Trigger: "ranged", Distance: 60, Roll: StarterActionRollInput{SaveResult: "failure", DamageFaces: []int{3, 5}}}
				id, pool = "monk-redirect-attack", "class:monk:focus"
				phase, wantDamage = "save", 8+mods.DEX
			}
			input := StarterDamage{Amount: 1, Type: damage.Piercing, MonkDefense: "deflect", MonkDefenseFaces: []int{10}, MonkReturn: &redirect}
			after, err := ApplyStarterDamage(d, StarterLifeChange{Damage: &input}, nil)
			if err != nil {
				t.Fatal(err)
			}
			s := after.Starter
			if s.CurrentHP != d.Starter.CurrentHP || s.Turn.ReactionAvailable || s.Remaining[pool] != d.Starter.Remaining[pool]-1 || len(s.RollHistory) != 3 {
				t.Fatal("invalid damage, reaction, pool, or journal after return", s.CurrentHP, s.Remaining[pool], len(s.RollHistory))
			}
			resolution, rolledDamage := s.RollHistory[1].Free, s.RollHistory[2].Free
			if resolution.ActionPhase != phase || resolution.CatalogAbilityID != id || rolledDamage.ActionPhase != "damage" ||
				rolledDamage.CatalogAbilityID != id || rolledDamage.Result.Total != int64(wantDamage) {
				t.Fatal("invalid return journal", resolution, rolledDamage)
			}
			if edition == ruleset.DnD2024 {
				if resolution.Result.Total != int64(8+mods.WIS+snap.Proficiency) {
					t.Fatal("incorrect redirect DC", resolution.Result.Total)
				}
				redirect.Roll = StarterActionRollInput{SaveResult: "success"}
				stopped, err := ApplyStarterDamage(d, StarterLifeChange{Damage: &input}, nil)
				if err != nil || len(stopped.Starter.RollHistory) != 2 || stopped.Starter.Remaining[pool] != d.Starter.Remaining[pool]-1 {
					t.Fatal("successful external save should prevent damage", err)
				}
			} else if !resolution.Request.Disadvantage || resolution.Result.Total != int64(15+mods.DEX+snap.Proficiency) {
				t.Fatal("long range attack should use disadvantage and proficiency", resolution)
			}
			input.Amount = 14 + int64(mods.DEX)
			partial, err := ApplyStarterDamage(d, StarterLifeChange{Damage: &input}, nil)
			if err != nil || partial.Starter.Remaining[pool] != d.Starter.Remaining[pool] || partial.Starter.CurrentHP != d.Starter.CurrentHP-1 || len(partial.Starter.RollHistory) != 1 {
				t.Fatal("partial deflection", err)
			}
			input.Amount = 1
			redirect.Distance = 61
			if _, err := ApplyStarterDamage(d, StarterLifeChange{Damage: &input}, nil); err == nil || !d.Starter.Turn.ReactionAvailable {
				t.Fatal("out of range return must fail atomically")
			}
		})
	}
}

func TestStunningStrikeTrackedTurnLimitByEdition(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d := completeStarterDocument(t, edition)
			d.Draft.Progression.Steps[0] = BuilderLevel{ClassID: "monk", HPMode: health.First, ToolGrants: []string{"lute"}}
			d.Draft.Choices.Skills = []check.Skill{check.Acrobatics, check.Stealth}
			catalog, err := ProjectCreatorCatalog(d.Profile)
			if err != nil {
				t.Fatal(err)
			}
			for _, class := range catalog.Classes {
				if class.ID != "monk" {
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
			d = advanceTestClassResourceCaster(t, d, "monk", "open-hand", 5)
			d, err = ApplyStarterTracking(d, action.Tracked)
			if err != nil {
				t.Fatal(err)
			}
			d, err = StartStarterTurn(d, 1, d.ID, 25)
			if err != nil {
				t.Fatal(err)
			}
			modern := edition == ruleset.DnD2024
			pool := "class:monk:ki"
			if modern {
				pool = "class:monk:focus"
			}
			before := d.Starter.Remaining[pool]
			use := StarterCatalogAbilityUse{ID: "monk-stunning-strike", Roll: &StarterActionRollInput{SaveResult: "failure"}}
			out, err := ApplyStarterCatalogAbility(d, use, nil)
			if err != nil || out.Starter.Remaining[pool] != before-1 || out.Starter.Turn.StunningStrikeUsed != modern {
				t.Fatal("first strike", err)
			}
			b, err := EncodeDocument(out)
			if err != nil {
				t.Fatal(err)
			}
			out, err = DecodeDocument(b)
			if err != nil || out.Starter.Turn.StunningStrikeUsed != modern {
				t.Fatal("round-trip", err)
			}
			again, err := ApplyStarterCatalogAbility(out, use, nil)
			if modern {
				if err == nil || out.Starter.Remaining[pool] != before-1 {
					t.Fatal("repeat strike must be blocked atomically")
				}
			} else if err != nil || again.Starter.Remaining[pool] != before-2 {
				t.Fatal("2014 permits repeated strike", err)
			}
			out, err = StartStarterTurn(out, 2, "other", 0)
			if err != nil || out.Starter.Turn.StunningStrikeUsed {
				t.Fatal("new actual turn must reset limit", err)
			}
			out, err = ApplyStarterCatalogAbility(out, use, nil)
			if err != nil || out.Starter.Remaining[pool] != before-2 || out.Starter.Turn.StunningStrikeUsed != modern {
				t.Fatal("strike on another creature's turn", err)
			}
		})
	}
}

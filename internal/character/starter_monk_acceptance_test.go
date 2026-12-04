package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func testMonkDocumentWithVisit(t *testing.T, edition ruleset.EditionID, target int, visit func(Document, int)) Document {
	t.Helper()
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
	if visit != nil {
		visit(d, 1)
	}
	for level := 2; level <= target; level++ {
		step := BuilderLevel{ClassID: "monk", HPMode: health.Fixed}
		if level == 3 {
			step.SubclassID = "open-hand"
		}
		switch level {
		case 4, 8, 12, 16, 19:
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
			t.Fatal("monk plan", edition, level, err)
		}
		hp := health.PreserveMissing
		policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &hp, Resources: map[string]resource.ResizeMode{}}, NewRemaining: map[string]int64{}}
		for _, pool := range plan.Pools {
			if pool.Removed {
				t.Fatal("unexpected removed monk pool", pool)
			}
			if pool.Before == nil {
				policies.NewRemaining[pool.ID] = int64(pool.After)
			} else {
				policies.Resize.Resources[pool.ID] = resource.PreserveSpent
			}
		}
		d, err = ApplyStarterAdvancement(d, StarterLevelChange{Level: step, Policies: policies})
		if err != nil {
			t.Fatal("monk advancement", edition, level, err)
		}
		if visit != nil {
			visit(d, level)
		}
	}
	return d
}

func TestMonkPersonalAcceptanceAllLevels(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			modern := edition == ruleset.DnD2024
			beforeDEX, beforeWIS := 0, 0
			testMonkDocumentWithVisit(t, edition, 20, func(d Document, level int) {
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
				if len(s.Classes) != 1 || int(s.Level) != level || int(s.Classes[0].Level) != level || (s.Classes[0].SubclassID == "open-hand") != (level >= 3) {
					t.Fatal("class progression", level, s.Classes)
				}
				attacks, movement, die := 1, 0, 4
				if modern {
					die = 6
				}
				if level >= 2 {
					movement = 10 + 5*((level-2)/4)
				}
				if level >= 5 {
					attacks = 2
					die += 2
				}
				if level >= 11 {
					die += 2
				}
				if level >= 17 {
					die += 2
				}
				if p.Progression.AttacksPerAction != attacks || s.BaseSpeed == nil || s.EffectiveSpeed == nil || int(*s.EffectiveSpeed)-int(*s.BaseSpeed) != movement {
					t.Fatal("Extra Attack or movement", level)
				}
				if int(s.ArmorClass) != 10+s.Modifiers.DEX+s.Modifiers.WIS {
					t.Fatal("unarmored defense", level, s.ArmorClass)
				}
				unarmed := findTestCatalogAbility(t, s, "monk-unarmed-dex")
				if unarmed.Action.Resolution.Damage[0].Dice.Sides != die || unarmed.Action.Resolution.Damage[0].Type != damage.Bludgeoning {
					t.Fatal("martial arts die", level, unarmed)
				}
				pool, other := "class:monk:ki", "class:monk:focus"
				if modern {
					pool, other = other, pool
				}
				want := int64(0)
				if level >= 2 {
					want = int64(level)
				}
				if d.Starter.Remaining[pool] != want {
					t.Fatal("canonical Ki/Focus capacity", level, d.Starter.Remaining)
				}
				if _, exists := d.Starter.Remaining[other]; exists {
					t.Fatal("other edition pool leaked", level)
				}
				for id, expected := range map[string]bool{
					"monk-flurry":            level >= 2,
					"monk-wholeness":         level >= 6,
					"monk-stunning-strike":   level >= 5,
					"monk-unarmed-dex-force": modern && level >= 6,
					"monk-disengage":         modern && level >= 2,
					"monk-stillness-charmed": !modern && level >= 7,
				} {
					found := false
					for _, a := range s.CatalogAbilities {
						found = found || a.ID == id
					}
					if found != expected {
						t.Fatal("catalog ability gate", level, id)
					}
				}
				if level == 19 {
					beforeDEX, beforeWIS = p.Snapshot.Abilities.Scores.DEX, p.Snapshot.Abilities.Scores.WIS
				}
				if level == 20 {
					increase := 0
					if modern {
						increase = 4
					}
					if p.Snapshot.Abilities.Scores.DEX != min(25, beforeDEX+increase) || p.Snapshot.Abilities.Scores.WIS != min(25, beforeWIS+increase) {
						t.Fatal("Body and Mind", p.Snapshot.Abilities.Scores)
					}
					b, err := EncodeDocument(d)
					if err != nil {
						t.Fatal(err)
					}
					reloaded, err := DecodeDocument(b)
					if err != nil || reloaded.Starter.Remaining[pool] != want {
						t.Fatal("round trip", err)
					}
				}
			})
		})
	}
}

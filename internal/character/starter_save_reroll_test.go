package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestSaveRerollEditionBonus(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ruleset.Ref{Edition: edition}
		e := StarterSaveRerollEvidence{Feature: "fighter-indomitable", Level: 9, Request: roll.Request{D20: true, Disadvantage: true, Terms: []roll.Term{{ID: "ability", Name: "Ability", Flat: 2}}}}
		q, err := starterSaveRerollRequest(p, e)
		if err != nil {
			t.Fatal(err)
		}
		r, err := roll.Manual(q, roll.Faces{D20: []int{15, 3}})
		want := int64(5)
		if edition == ruleset.DnD2024 {
			want += 9
		}
		if err != nil || r.Natural != 3 || r.Total != want {
			t.Fatal("new result and edition bonus", r, err)
		}
		e.Feature, e.Level = "monk-save-reroll", 14
		q, err = starterSaveRerollRequest(p, e)
		if err != nil || len(q.Terms) != 1 {
			t.Fatal("monk reroll does not add fighter bonus", q, err)
		}
		e.Level = 13
		if _, err := starterSaveRerollRequest(p, e); err == nil {
			t.Fatal("premature reroll")
		}
	}
}

func TestConcentrationRerollResolvesBeforeEndingEffect(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
			if err != nil {
				t.Fatal(err)
			}
			for level := 2; level <= 9; level++ {
				step := BuilderLevel{ClassID: "fighter", HPMode: health.Fixed}
				switch level {
				case 3:
					step.SubclassID = "champion"
				case 4, 6, 8:
					stat := map[int]effect.Stat{4: effect.INT, 6: effect.WIS, 8: effect.CHA}[level]
					step.ASI = []BuilderIncrease{{Stat: stat, Amount: 2}}
				}
				if edition == ruleset.DnD2024 {
					switch level {
					case 4:
						step.WeaponMastery = []string{"mace"}
					case 7:
						step.FightingStyle = "archery"
					}
				}
				plan, err := ProjectStarterAdvancementPlan(d, step)
				if err != nil {
					t.Fatalf("plan level %d: %v", level, err)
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
				d, err = ApplyStarterAdvancement(d, StarterLevelChange{Level: step, Policies: policies})
				if err != nil {
					t.Fatalf("apply level %d: %v", level, err)
				}
			}
			index, err := starterScrollSpells(d.Profile)
			if err != nil {
				t.Fatal(err)
			}
			if err := startStarterSpellEffect(d, index.byID["detect-magic"], 1, false); err != nil {
				t.Fatal(err)
			}
			d, err = ApplyStarterLife(d, StarterLifeChange{Temporary: &StarterTemporary{Amount: 100, Choice: health.ReplaceTemporary}})
			if err != nil {
				t.Fatal(err)
			}
			const pool = progression.IndomitablePoolID
			damage := StarterDamage{
				Amount: 1, ConcentrationFaces: []int{1},
				ConcentrationRerollFeature: "fighter-indomitable", ConcentrationRerollFaces: []int{12},
			}
			saved, err := ApplyStarterDamage(d, StarterLifeChange{Damage: &damage}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if starterConcentration(saved.Starter) < 0 || saved.Starter.Remaining[pool] != d.Starter.Remaining[pool]-1 {
				t.Fatal("successful reroll must retain concentration and spend once")
			}
			sheet, err := ProjectStarterSheet(saved, 1)
			if err != nil {
				t.Fatal(err)
			}
			if len(sheet.RollHistory) != 2 || sheet.RollHistory[0].Outcome != "" ||
				sheet.RollHistory[1].Outcome != "concentration_held" || sheet.RollHistory[1].RerollOf != sheet.RollHistory[0].Sequence {
				t.Fatal("both throws must be kept, with only the final outcome applied", sheet.RollHistory)
			}
			wantDifference := int64(11)
			if edition == ruleset.DnD2024 {
				wantDifference += 9
			}
			if int64(sheet.RollHistory[1].Total-sheet.RollHistory[0].Total) != wantDifference {
				t.Fatal("wrong edition bonus", sheet.RollHistory)
			}
			damage.ConcentrationFaces = []int{20}
			succeeded, err := ApplyStarterDamage(d, StarterLifeChange{Damage: &damage}, nil)
			if err != nil || len(succeeded.Starter.RollHistory) != 1 || succeeded.Starter.Remaining[pool] != d.Starter.Remaining[pool] {
				t.Fatal("successful original save must not reroll", err)
			}
			damage.Amount = 40
			damage.ConcentrationFaces, damage.ConcentrationRerollFaces = []int{1}, []int{1}
			failed, err := ApplyStarterDamage(d, StarterLifeChange{Damage: &damage}, nil)
			if err != nil || starterConcentration(failed.Starter) >= 0 || len(failed.Starter.RollHistory) != 2 {
				t.Fatal("failed reroll must end concentration", err)
			}
			last := failed.Starter.RollHistory[1]
			if _, err := ApplyStarterSaveReroll(failed, StarterSaveReroll{Sequence: last.Sequence, Feature: "fighter-indomitable", Faces: []int{20}}, nil); err == nil {
				t.Fatal("concentration save must not reroll again after the damage command")
			}
		})
	}
}

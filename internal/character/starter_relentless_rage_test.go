package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestRelentlessRageEligibilityAndEdition(t *testing.T) {
	s := &StarterState{CustomEffects: map[string]StarterCustomEffect{starterRageEffectID: {}}}
	before := health.LifeState{Status: health.ActiveLife}
	before.HP.Current = 5
	after := health.LifeState{Status: health.UnstableLife}
	if !starterRelentlessRageEligible(11, s, before, after) || starterRelentlessRageEligible(10, s, before, after) {
		t.Fatal("wrong level gate")
	}
	after.Status = health.TerminalLife
	if starterRelentlessRageEligible(11, s, before, after) {
		t.Fatal("instant death cannot be prevented")
	}
	after.Status = health.UnstableLife
	s.CustomEffects = nil
	if starterRelentlessRageEligible(11, s, before, after) {
		t.Fatal("requires active rage")
	}
	if starterRelentlessRageHP(ruleset.Ref{Edition: ruleset.DnD2014}, 11, 100) != 1 ||
		starterRelentlessRageHP(ruleset.Ref{Edition: ruleset.DnD2024}, 11, 100) != 22 ||
		starterRelentlessRageHP(ruleset.Ref{Edition: ruleset.DnD2024}, 11, 20) != 20 {
		t.Fatal("wrong replacement HP")
	}
	if starterRelentlessRageDC(s) != 10 || !validRelentlessRageDC(15) || validRelentlessRageDC(14) {
		t.Fatal("invalid DC")
	}
	s.RelentlessRageDC = 20
	if starterRelentlessRageDC(s) != 20 {
		t.Fatal("lost accumulated DC")
	}
}

func testBarbarianDocument(t *testing.T, edition ruleset.EditionID, target int) Document {
	t.Helper()
	return testBarbarianDocumentWithVisit(t, edition, target, nil)
}

func testBarbarianDocumentWithVisit(t *testing.T, edition ruleset.EditionID, target int, visit func(Document, int)) Document {
	t.Helper()
	d := completeStarterDocument(t, edition)
	d.Draft.Progression.Steps[0] = BuilderLevel{ClassID: "barbarian", HPMode: health.First}
	d.Draft.Origin.Selection.VariantID = ""
	delete(d.Draft.Origin.Selection.Choices, "dwarf")
	d.Draft.Choices.Skills = []check.Skill{check.Athletics, check.Perception}
	catalog, err := ProjectCreatorCatalog(d.Profile)
	if err != nil {
		t.Fatal(err)
	}
	for _, klass := range catalog.Classes {
		if klass.ID != "barbarian" {
			continue
		}
		if edition == ruleset.DnD2014 {
			d.Draft.Origin.Selection.SpeciesID = "half-orc"
			d.Draft.Origin.Selection.Choices["acolyte"]["languages"] = []string{"dwarvish", "elvish"}
			faces := make([]int, klass.GoldDice)
			for i := range faces {
				faces[i] = 4
			}
			d.Draft.Choices.Equipment = &StarterEquipmentChoices{ClassPackage: "gold", GoldRolls: faces}
		} else {
			d.Draft.Progression.Steps[0].WeaponMastery = []string{"dagger", "greataxe"}
			d.Draft.Origin.Selection.SpeciesID = "orc"
			d.Draft.Origin.Selection.Choices["acolyte"]["equipment"] = []string{"gold"}
			d.Draft.Choices.Equipment = &StarterEquipmentChoices{ClassPackage: klass.GoldPackage}
		}
	}
	d, err = InitializeStarterDocument(d)
	if err != nil {
		t.Fatal("barbarian creation", edition, err)
	}
	if visit != nil {
		visit(d, 1)
	}
	for level := 2; level <= target; level++ {
		step := BuilderLevel{ClassID: "barbarian", HPMode: health.Fixed}
		switch level {
		case 3:
			step.SubclassID = "berserker"
			if edition == ruleset.DnD2024 {
				step.SkillGrants = []check.Skill{check.Nature}
			}
		case 4, 8:
			step.ASI = []BuilderIncrease{{Stat: effect.STR, Amount: 2}}
		case 12, 16:
			step.ASI = []BuilderIncrease{{Stat: effect.CON, Amount: 2}}
		case 19:
			stat := effect.CON
			if edition == ruleset.DnD2014 {
				// The half-orc fixture has already reached its CON cap.
				stat = effect.DEX
			}
			step.ASI = []BuilderIncrease{{Stat: stat, Amount: 2}}
		}
		if edition == ruleset.DnD2024 {
			switch level {
			case 4:
				step.WeaponMastery = []string{"longsword"}
			case 10:
				step.WeaponMastery = []string{"mace"}
			}
		}
		plan, err := ProjectStarterAdvancementPlan(d, step)
		if err != nil {
			t.Fatal("barbarian plan", edition, level, err)
		}
		mode := health.PreserveMissing
		policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{}}, NewRemaining: map[string]int64{}}
		for _, pool := range plan.Pools {
			if pool.Removed {
				if edition != ruleset.DnD2014 || level != 20 || pool.ID != "class:barbarian:rage" || pool.Before == nil || int64(*pool.Before) != 6 {
					t.Fatal("unexpected removed class resource", edition, level, pool)
				}
				continue
			}
			if pool.Before == nil {
				policies.NewRemaining[pool.ID] = int64(pool.After)
			} else {
				policies.Resize.Resources[pool.ID] = resource.PreserveSpent
			}
		}
		d, err = ApplyStarterAdvancement(d, StarterLevelChange{Level: step, Policies: policies})
		if err != nil {
			t.Fatal("barbarian advancement", edition, level, err)
		}
		if visit != nil {
			visit(d, level)
		}
	}
	return d
}

func TestRelentlessRageDamageAndRestRoundTrip(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d := testBarbarianDocument(t, edition, 11)
			var err error
			d, err = ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "barbarian-rage"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			endurance := RelentlessEndurancePoolID
			wantHP := int64(1)
			if edition == ruleset.DnD2024 {
				endurance = OrcEndurancePoolID
				wantHP = 22
			}
			for _, dc := range []int64{10, 15} {
				d, err = ApplyStarterManualHP(d, 1)
				if err != nil {
					t.Fatal(err)
				}
				before := d
				input := StarterLifeChange{Damage: &StarterDamage{Amount: 1, RelentlessRage: &StarterRelentlessRage{Faces: []int{20}}, UseRelentlessEndurance: true}}
				d, err = ApplyStarterLife(d, input)
				if err != nil {
					t.Fatal("survival", dc, err)
				}
				last := d.Starter.RollHistory[len(d.Starter.RollHistory)-1].Free
				if last == nil || last.RelentlessRageDC != dc || d.Starter.RelentlessRageDC != dc+5 ||
					d.Starter.CurrentHP != wantHP || !starterRageActive(d.Starter) || d.Starter.Remaining[endurance] != 1 ||
					before.Starter.CurrentHP != 1 || starterRelentlessRageDC(before.Starter) != dc {
					t.Fatal("successful survival or source mutation", dc, last)
				}
				b, err := EncodeDocument(d)
				if err != nil {
					t.Fatal(err)
				}
				d, err = DecodeDocument(b)
				if err != nil {
					t.Fatal(err)
				}
			}
			d, err = ApplyStarterManualHP(d, 1)
			if err != nil {
				t.Fatal(err)
			}
			d, err = ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: 1, RelentlessRage: &StarterRelentlessRage{Faces: []int{1}}, UseRelentlessEndurance: true}})
			if err != nil || d.Starter.CurrentHP != 1 || d.Starter.RelentlessRageDC != 25 || d.Starter.Remaining[endurance] != 0 {
				t.Fatal("failed save with racial fallback", err)
			}
			sheet, err := ProjectStarterSheet(d, 1)
			if err != nil || sheet.RelentlessRageDC != 25 || sheet.RollHistory[len(sheet.RollHistory)-1].Outcome != "relentless_rage_failure" {
				t.Fatal("sheet evidence", err)
			}
			d, err = ApplyStarterRest(d, ConfirmedStarterRest{Event: resource.ShortRest}, d.Starter.Lifecycle.Sequence+1, 3600)
			if err != nil || starterRelentlessRageDC(d.Starter) != 10 || starterRageActive(d.Starter) || d.Starter.Remaining[endurance] != 0 {
				t.Fatal("short rest must reset DC but not racial pool", err)
			}
		})
	}
}

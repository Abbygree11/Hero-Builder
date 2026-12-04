package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func testFighterDocument(t *testing.T, edition ruleset.EditionID, target int) Document {
	t.Helper()
	return testFighterDocumentWithVisit(t, edition, target, nil)
}

func testFighterDocumentWithVisit(t *testing.T, edition ruleset.EditionID, target int, visit func(Document, int)) Document {
	t.Helper()
	d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
	if err != nil {
		t.Fatal(err)
	}
	if visit != nil {
		visit(d, 1)
	}
	for level := 2; level <= target; level++ {
		step := BuilderLevel{ClassID: "fighter", HPMode: health.Fixed}
		switch level {
		case 3:
			step.SubclassID = "champion"
		case 4, 6, 8, 12, 14, 16, 19:
			stat := map[int]effect.Stat{4: effect.WIS, 6: effect.INT, 8: effect.CHA, 12: effect.DEX, 14: effect.STR, 16: effect.CON, 19: effect.STR}[level]
			step.ASI = []BuilderIncrease{{Stat: stat, Amount: 2}}
		}
		if edition == ruleset.DnD2024 {
			switch level {
			case 4:
				step.WeaponMastery = []string{"mace"}
			case 7:
				step.FightingStyle = "archery"
			case 10:
				step.WeaponMastery = []string{"rapier"}
			case 16:
				step.WeaponMastery = []string{"greatsword"}
			}
		} else if level == 10 {
			step.FightingStyle = "archery"
		}
		plan, err := ProjectStarterAdvancementPlan(d, step)
		if err != nil {
			t.Fatal("fighter plan", edition, level, err)
		}
		mode := health.PreserveMissing
		policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{}}, NewRemaining: map[string]int64{}}
		for _, pool := range plan.Pools {
			if pool.Removed {
				t.Fatal("unexpected removed fighter pool", pool)
			}
			if pool.Before == nil {
				policies.NewRemaining[pool.ID] = int64(pool.After)
			} else {
				policies.Resize.Resources[pool.ID] = resource.PreserveSpent
			}
		}
		d, err = ApplyStarterAdvancement(d, StarterLevelChange{Level: step, Policies: policies})
		if err != nil {
			t.Fatal("fighter advancement", edition, level, err)
		}
		if visit != nil {
			visit(d, level)
		}
	}
	return d
}

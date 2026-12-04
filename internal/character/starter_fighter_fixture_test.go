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
	d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
	if err != nil {
		t.Fatal(err)
	}
	for level := 2; level <= target; level++ {
		step := BuilderLevel{ClassID: "fighter", HPMode: health.Fixed}
		switch level {
		case 3:
			step.SubclassID = "champion"
		case 4:
			step.ASI = []BuilderIncrease{{Stat: effect.WIS, Amount: 2}}
			if edition == ruleset.DnD2024 {
				step.WeaponMastery = []string{"mace"}
			}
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
	}
	return d
}

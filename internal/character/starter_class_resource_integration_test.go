package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

func advanceTestClassResourceCaster(t *testing.T, d Document, classID, subclass string, target int) Document {
	t.Helper()
	for level := len(d.Draft.Progression.Steps) + 1; level <= target; level++ {
		step := BuilderLevel{ClassID: classID, HPMode: health.Fixed}
		if classID == "sorcerer" && level == 2 {
			step.Metamagic = []string{"quickened", "extended"}
		}
		if level == 3 {
			step.SubclassID = subclass
		}
		if level == 4 {
			step.ASI = []BuilderIncrease{{Stat: effect.CON, Amount: 2}}
		}
		plan, err := ProjectStarterAdvancementPlan(d, step)
		if err != nil {
			t.Fatal("class resource advancement plan", level, err)
		}
		mode := health.ClampCurrent
		policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{}}, NewRemaining: map[string]int64{}}
		for _, pool := range plan.Pools {
			if pool.Before == nil {
				policies.NewRemaining[pool.ID] = int64(pool.After)
			} else {
				policies.Resize.Resources[pool.ID] = resource.PreserveSpent
			}
		}
		var picks *magic.ClassSpellChoices
		if plan.ClassMagic != nil {
			picks = &magic.ClassSpellChoices{ClassID: classID}
			for _, c := range plan.ClassMagic.CantripOptions[:int(plan.ClassMagic.CantripCount)] {
				picks.Cantrips = append(picks.Cantrips, c.ID)
			}
			for _, s := range plan.ClassMagic.SpellOptions[:int(plan.ClassMagic.SpellCount)] {
				picks.Spells = append(picks.Spells, s.ID)
			}
		}
		d, err = ApplyStarterAdvancement(d, StarterLevelChange{Level: step, Policies: policies, ClassMagic: picks})
		if err != nil {
			t.Fatal("class resource advancement", level, err)
		}
	}
	return d
}

func testStarterSorcerousRestoration(t *testing.T, d Document) {
	t.Helper()
	d = advanceTestClassResourceCaster(t, d, "sorcerer", "draconic-sorcery", 5)
	d, err := ApplyStarterResourceCorrection(d, starterSorceryPointPool, 0)
	if err != nil {
		t.Fatal(err)
	}
	short := ConfirmedStarterRest{Event: resource.ShortRest}
	rested, err := ApplyStarterRest(d, short, d.Starter.Lifecycle.Sequence+1, 3600)
	if err != nil || rested.Starter.Remaining[starterSorceryPointPool] != 0 || rested.Starter.Remaining[starterSorcerousRestorationPool] != 1 {
		t.Fatal("optional recovery was spent without consent", err)
	}
	short.SorcerousRestoration = true
	out, err := ApplyStarterRest(rested, short, rested.Starter.Lifecycle.Sequence+1, 3600)
	if err != nil || out.Starter.Remaining[starterSorceryPointPool] != 2 || out.Starter.Remaining[starterSorcerousRestorationPool] != 0 {
		t.Fatal("short-rest sorcerous restoration", err)
	}
	if rested.Starter.Remaining[starterSorceryPointPool] != 0 {
		t.Fatal("mutated source")
	}
	b, err := EncodeDocument(out)
	if err != nil {
		t.Fatal(err)
	}
	out, err = DecodeDocument(b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyStarterRest(out, short, out.Starter.Lifecycle.Sequence+1, 3600); err == nil {
		t.Fatal("second use before long rest")
	}
	long, err := ApplyStarterRest(out, ConfirmedStarterRest{Event: resource.LongRest}, out.Starter.Lifecycle.Sequence+1, 28800)
	if err != nil || long.Starter.Remaining[starterSorceryPointPool] != 5 || long.Starter.Remaining[starterSorcerousRestorationPool] != 1 {
		t.Fatal("long rest must restore both pools", err)
	}
}

func testStarterDivineSpark(t *testing.T, d Document) {
	t.Helper()
	const pool = "class:cleric:channel-divinity"
	d = advanceTestClassResourceCaster(t, d, "cleric", "life-domain", 2)
	d, err := ApplyStarterManualHP(d, 1)
	if err != nil {
		t.Fatal(err)
	}
	v, err := ProjectStarterDocument(d)
	if err != nil {
		t.Fatal(err)
	}
	snap := v.Build.Preview.Starter.Preview.Snapshot
	wis, err := ability.Modifier(snap.Abilities.Scores.WIS)
	if err != nil {
		t.Fatal(err)
	}
	turn, err := ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	turn, err = StartStarterTurn(turn, 1, turn.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	heal := StarterCatalogAbilityUse{ID: "cleric-divine-spark-heal", Roll: &StarterActionRollInput{HealingFaces: []int{6}}}
	healed, err := ApplyStarterCatalogAbility(turn, heal, nil)
	if err != nil || healed.Starter.CurrentHP != 1 || healed.Starter.Turn.MainAvailable || healed.Starter.Remaining[pool] != 1 {
		t.Fatal("external healing must not change own HP", err)
	}
	history := healed.Starter.RollHistory
	last := history[len(history)-1].Free
	if last.Result.Total != int64(6+wis) || last.CatalogAbilityID != heal.ID {
		t.Fatal("external healing roll not recorded", last)
	}
	if _, err := ApplyStarterCatalogAbility(healed, heal, nil); err == nil {
		t.Fatal("action reused")
	}
	use := StarterCatalogAbilityUse{ID: "cleric-divine-spark-radiant", Roll: &StarterActionRollInput{SaveResult: "success", DamageFaces: []int{7}}}
	healed, err = EndStarterOwnTurn(healed)
	if err != nil {
		t.Fatal(err)
	}
	healed, err = StartStarterTurn(healed, 2, healed.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	out, err := ApplyStarterCatalogAbility(healed, use, nil)
	if err != nil || out.Starter.Remaining[pool] != 0 {
		t.Fatal("shared channel divinity pool", err)
	}
	history = out.Starter.RollHistory
	last = history[len(history)-1].Free
	save := history[len(history)-2].Free
	if save.Result.Total != int64(8+wis+snap.Proficiency) || starterActionDamageTotals(last.Result, last.ActionOutcome == "half")[damage.Radiant] != int64(7+wis)/2 {
		t.Fatal("save DC and half damage", save, last)
	}
	out, err = ApplyStarterTracking(out, action.Untracked)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyStarterCatalogAbility(out, heal, nil); err == nil {
		t.Fatal("empty channel divinity pool")
	}
	out, err = ApplyStarterRest(out, ConfirmedStarterRest{Event: resource.ShortRest}, out.Starter.Lifecycle.Sequence+1, 3600)
	if err != nil || out.Starter.Remaining[pool] != 1 {
		t.Fatal("short-rest channel divinity recovery", err)
	}
}

package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterPersonalAbilitiesAndEffectSaves(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
			if err != nil {
				t.Fatal(err)
			}
			must := func(next Document, err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
				d = next
			}
			sheet := func() StarterSheet {
				t.Helper()
				s, err := ProjectStarterSheet(d, 1)
				if err != nil {
					t.Fatal(err)
				}
				return s
			}
			base := sheet()
			g := StarterPersonalAbilityGroup{Name: "Personal focus", Base: 1, PerLevel: 1, LevelClassID: "fighter", PerProficiency: 1, Recovery: "short_rest",
				Actions: []StarterCustomAction{
					{ID: "guard", Name: "Guard", Cost: action.Bonus, Charges: 1, Modifiers: []StarterItemModifier{{Target: "armor_class", Amount: 2}}, Expiration: &StarterEffectExpiration{Save: &StarterEffectSave{Stat: check.WIS, DC: 15}}},
					{ID: "reaction", Name: "React", Cost: action.Reaction, Charges: 1},
				}}
			save := func() {
				t.Helper()
				must(ApplyStarterPersonalAbility(d, StarterPersonalAbilityChange{ID: "focus", Save: &g}, nil))
			}
			use := func(id string) StarterPersonalAbilityChange {
				return StarterPersonalAbilityChange{ID: "focus", Use: &StarterPersonalAbilityUse{ActionID: id}}
			}
			save()
			capacity := 1 + int(base.Level) + int(base.Proficiency)
			if s := sheet(); s.PersonalAbilities[0].Capacity != capacity || s.PersonalAbilities[0].Remaining != capacity {
				t.Fatal("derived initial capacity", s.PersonalAbilities)
			}
			must(ApplyStarterTracking(d, action.Tracked))
			must(StartStarterTurn(d, 1, d.ID, 30))
			must(ApplyStarterPersonalAbility(d, use("guard"), nil))
			if s := sheet(); s.Turn.BonusAvailable || s.ArmorClass != base.ArmorClass+2 || s.PersonalAbilities[0].Remaining != capacity-1 || len(s.Items) != len(base.Items) {
				t.Fatal("personal action did not share budget and modifiers")
			}
			if _, err := ApplyStarterPersonalAbility(d, use("guard"), nil); err == nil {
				t.Fatal("reused bonus action")
			}
			effectID := sheet().CustomEffects[0].ID
			must(EndStarterOwnTurn(d))
			must(ApplyStarterPersonalAbility(d, use("reaction"), nil))
			if sheet().Turn.ReactionAvailable {
				t.Fatal("reaction not spent")
			}
			must(ApplyStarterTracking(d, action.Untracked))
			g.Base++
			g.Actions[0].Expiration.Save.DC = 1
			save()
			if s := sheet(); s.PersonalAbilities[0].Remaining != capacity-1 || s.CustomEffects[0].Save.DC != 15 {
				t.Fatal("edit changed spent count or active save snapshot")
			}
			must(ApplyStarterEffectSave(d, StarterEffectSaveUse{EffectID: effectID, Flat: -100, Faces: &roll.Faces{D20: []int{1}}}, nil))
			if s := sheet(); len(s.CustomEffects) != 1 || s.RollHistory[len(s.RollHistory)-1].EffectSave.Success {
				t.Fatal("failed save ended effect")
			}
			level := BuilderLevel{ClassID: "fighter", HPMode: health.Fixed}
			plan, err := ProjectStarterAdvancementPlan(d, level)
			if err != nil {
				t.Fatal(err)
			}
			if len(plan.PersonalPools) != 1 || plan.PersonalPools[0].RemainingAfter != capacity {
				t.Fatal("missing scaled capacity preview", plan.PersonalPools)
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
			must(ApplyStarterAdvancement(d, StarterLevelChange{Level: level, Policies: policies}))
			if s := sheet(); s.PersonalAbilities[0].Remaining != capacity || s.PersonalAbilities[0].Spent != 2 {
				t.Fatal("advancement reset spent uses", s.PersonalAbilities)
			}
			must(ApplyStarterRest(d, ConfirmedStarterRest{Event: resource.ShortRest}, d.Starter.Lifecycle.Sequence+1, 3600))
			if s := sheet(); s.PersonalAbilities[0].Remaining != s.PersonalAbilities[0].Capacity || len(s.CustomEffects) != 1 {
				t.Fatal("rest did not recover personal pool")
			}
			must(ApplyStarterPersonalAbility(d, StarterPersonalAbilityChange{ID: "focus", Remove: true}, nil))
			if s := sheet(); len(s.PersonalAbilities) != 0 || len(s.CustomEffects) != 1 {
				t.Fatal("removing definition ended independent effect")
			}
			must(ApplyStarterEffectSave(d, StarterEffectSaveUse{EffectID: effectID, Flat: 100, Faces: &roll.Faces{D20: []int{20}}}, nil))
			s := sheet()
			e := s.RollHistory[len(s.RollHistory)-1].EffectSave
			if len(s.CustomEffects) != 0 || e == nil || !e.Success || e.Rule.DC != 15 || e.Name != "Guard" {
				t.Fatal("successful save did not end correct snapshot")
			}
			if _, err := ApplyStarterEffectSave(d, StarterEffectSaveUse{EffectID: effectID}, nil); err == nil {
				t.Fatal("accepted save against expired effect")
			}
			b, err := EncodeDocument(d)
			if err != nil {
				t.Fatal(err)
			}
			must(DecodeDocument(b))
			if s := sheet(); !s.RollHistory[len(s.RollHistory)-1].EffectSave.Success {
				t.Fatal("save evidence lost during reload")
			}
		})
	}
}

func TestStarterEffectSaveForcedFailure(t *testing.T) {
	d, err := InitializeStarterDocument(completeStarterDocument(t, ruleset.DnD2024))
	if err != nil {
		t.Fatal(err)
	}
	g := StarterPersonalAbilityGroup{Name: "Curse", Recovery: "none", Actions: []StarterCustomAction{
		{ID: "curse", Name: "Curse", Cost: action.Free, Modifiers: []StarterItemModifier{{Target: "armor_class", Amount: -1}}, Expiration: &StarterEffectExpiration{Save: &StarterEffectSave{Stat: check.STR, DC: 10}}},
	}}
	d, err = ApplyStarterPersonalAbility(d, StarterPersonalAbilityChange{ID: "curse", Save: &g}, nil)
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterPersonalAbility(d, StarterPersonalAbilityChange{ID: "curse", Use: &StarterPersonalAbilityUse{ActionID: "curse"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	d, err = SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "paralyzed", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	id := "custom-effect:personal:curse:curse"
	d, err = ApplyStarterEffectSave(d, StarterEffectSaveUse{EffectID: id}, nil)
	if err != nil {
		t.Fatal(err)
	}
	e := d.Starter.RollHistory[len(d.Starter.RollHistory)-1]
	if e.Forced == nil || e.EffectSave == nil || e.EffectSave.Success || len(d.Starter.CustomEffects) != 1 {
		t.Fatal("automatic failure invented dice or ended effect")
	}
}

func TestStarterPersonalCapacityUsesSelectedClass(t *testing.T) {
	g := StarterPersonalAbilityGroup{Base: 1, PerLevel: 2, PerProficiency: 1, LevelClassID: "monk"}
	if got := g.capacity(10, 4, map[string]int{"monk": 3, "fighter": 7}); got != 11 {
		t.Fatal("class level mixed with character level", got)
	}
	g.LevelClassID = ""
	if got := g.capacity(10, 4, map[string]int{"monk": 3, "fighter": 7}); got != 25 {
		t.Fatal("wrong total level capacity", got)
	}
}

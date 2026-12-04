package character

import (
	"reflect"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestNewCoreClassCreators(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		base := completeStarterDocument(t, edition)
		c, err := ProjectCreatorCatalog(base.Profile)
		if err != nil || len(c.Classes) != 12 {
			t.Fatal(c, err)
		}
		for _, klass := range c.Classes {
			if !progression.ManualClass(klass.ID) {
				continue // Existing fighter and wizard creator tests cover these.
			}
			t.Run(string(edition)+"/"+klass.ID, func(t *testing.T) {
				d := completeStarterDocument(t, edition)
				d.Draft.Progression.Steps[0] = BuilderLevel{ClassID: klass.ID, HPMode: health.First, WeaponMastery: slices.Clone(klass.MasteryOptions[:klass.MasteryCount])}
				if klass.ToolGrantCount > 0 {
					d.Draft.Progression.Steps[0].ToolGrants = slices.Clone(klass.ToolGrantOptions[:klass.ToolGrantCount])
				}
				if len(klass.FirstSubclasses) > 0 {
					d.Draft.Progression.Steps[0].SubclassID = klass.FirstSubclasses[0]
				}
				d.Draft.Choices.Skills = nil
				for _, skill := range klass.Skills {
					if skill == check.Insight || skill == check.Religion {
						continue // Acolyte already grants these.
					}
					d.Draft.Choices.Skills = append(d.Draft.Choices.Skills, skill)
					if len(d.Draft.Choices.Skills) == klass.SkillCount {
						break
					}
				}
				if klass.ExpertiseCount > 0 {
					count := klass.ExpertiseCount
					if len(klass.ToolExpertiseOptions) > 0 {
						d.Draft.Progression.Steps[0].ToolExpertise = slices.Clone(klass.ToolExpertiseOptions)
						count--
					}
					d.Draft.Progression.Steps[0].Expertise = slices.Clone(d.Draft.Choices.Skills[:count])
				}
				wealth := klass.GoldGP + 50
				if edition == ruleset.DnD2014 {
					faces := make([]int, klass.GoldDice)
					for i := range faces {
						faces[i] = 4
					}
					d.Draft.Choices.Equipment = &StarterEquipmentChoices{ClassPackage: "gold", GoldRolls: faces}
					wealth = int64(4 * klass.GoldDice * klass.GoldMultiplier)
				} else {
					d.Draft.Origin.Selection.Choices["acolyte"]["equipment"] = []string{"gold"}
					d.Draft.Choices.Equipment = &StarterEquipmentChoices{ClassPackage: klass.GoldPackage}
				}
				if klass.ClassMagic != nil {
					pre, err := PreviewBuilderDraft(*d.Draft)
					if err != nil {
						t.Fatal(err)
					}
					limit := pre.ClassMagic.Limits[klass.ID]
					picks := magic.ClassSpellChoices{ClassID: klass.ID}
					for _, s := range c.Spells {
						if !slices.Contains(s.Classes, klass.ID) {
							continue
						}
						if s.Level == 0 && len(picks.Cantrips) < limit.Cantrips {
							picks.Cantrips = append(picks.Cantrips, s.ID)
						}
						if s.Level == 1 && len(picks.Spells) < limit.Spells {
							picks.Spells = append(picks.Spells, s.ID)
						}
					}
					d.Draft.Choices.ClassSpells = []magic.ClassSpellChoices{picks}
				}
				preview, _, err := PrepareCreator(d.ID, d.Name, *d.Draft, PersonalDetails{})
				if err != nil || !preview.Ready || preview.Candidate == nil {
					t.Fatal("creator preview", preview, err)
				}
				saved, err := InitializeStarterDocument(d)
				if err != nil {
					t.Fatal("initialize", err)
				}
				b, err := EncodeDocument(saved)
				if err != nil {
					t.Fatal(err)
				}
				reloaded, err := DecodeDocument(b)
				if err != nil {
					t.Fatal(err)
				}
				sheet, err := ProjectStarterSheet(reloaded, 1)
				if err != nil || !reflect.DeepEqual(*preview.Candidate, sheet) || int64(sheet.CoinsCP) != wealth*100 || len(sheet.Classes) != 1 || sheet.Classes[0].ID != klass.ID {
					t.Fatal("persisted class", err)
				}
				for _, id := range d.Draft.Progression.Steps[0].ToolGrants {
					if !slices.ContainsFunc(sheet.TrainedTools, func(tool SheetToolTraining) bool { return tool.ID == id }) {
						t.Fatal("chosen class tool missing after reload", id)
					}
				}
				if len(klass.ToolExpertiseOptions) > 0 {
					if !slices.ContainsFunc(sheet.TrainedTools, func(tool SheetToolTraining) bool { return tool.ID == "thieves-tools" && tool.Expertise }) {
						t.Fatal("tool expertise lost after reload")
					}
					for _, row := range sheet.Checks {
						if row.Kind != check.AbilityCheck || row.ID != "dex" {
							continue
						}
						rolled, err := ApplyStarterCheckRoll(reloaded, StarterCheckRoll{Kind: check.AbilityCheck, ID: "dex", ToolID: "thieves-tools", Faces: &roll.Faces{D20: []int{8}}}, nil)
						if err != nil || rolled.Starter.RollHistory[0].Free.Result.Total != int64(row.Total)+8+2*int64(sheet.Proficiency) {
							t.Fatal("tool expertise roll", err)
						}
					}
				}
				if klass.ExpertiseCount > 0 {
					for _, skill := range d.Draft.Progression.Steps[0].Expertise {
						found := false
						for _, row := range sheet.Checks {
							if row.Kind != check.SkillCheck || row.ID != string(skill) {
								continue
							}
							found = true
							if !slices.ContainsFunc(row.Contributions, func(c SheetContribution) bool {
								return c.ID == "proficiency" && int64(c.Value) == 2*int64(sheet.Proficiency)
							}) {
								t.Fatal("expertise missing from sheet", skill)
							}
							rolled, err := ApplyStarterCheckRoll(reloaded, StarterCheckRoll{Kind: check.SkillCheck, ID: string(skill), Faces: &roll.Faces{D20: []int{8}}}, nil)
							if err != nil || rolled.Starter.RollHistory[0].Free.Result.Total != int64(row.Total)+8 {
								t.Fatal("expertise roll differs from sheet", err)
							}
						}
						if !found {
							t.Fatal("missing expert skill", skill)
						}
					}
				}
				if klass.ID == "barbarian" || klass.ID == "monk" || klass.ID == "sorcerer" && edition == ruleset.DnD2014 {
					view, err := ProjectStarterDocument(reloaded)
					if err != nil {
						t.Fatal(err)
					}
					mods, err := view.Build.Preview.Starter.Preview.Snapshot.Abilities.Scores.Modifiers(ability.Standard)
					if err != nil {
						t.Fatal(err)
					}
					want := 10 + mods.DEX
					switch klass.ID {
					case "barbarian":
						want += max(0, mods.CON)
					case "monk":
						want += max(0, mods.WIS)
					case "sorcerer":
						want += 3
					}
					if int(sheet.ArmorClass) != want {
						t.Fatal("class base armor", sheet.ArmorClass, want)
					}
				}
				if klass.ID == "barbarian" {
					entry := findTestCatalogAbility(t, sheet, "barbarian-rage")
					after, err := ApplyStarterCatalogAbility(reloaded, StarterCatalogAbilityUse{ID: entry.ID}, nil)
					if err != nil || after.Starter.Remaining[entry.PoolID] != int64(entry.Remaining)-1 || !starterRageActive(after.Starter) || starterRageActive(reloaded.Starter) {
						t.Fatal("rage activation", err)
					}
					active, err := ProjectStarterSheet(after, 2)
					if err != nil || !active.ArmorConsequences.SpellcastingBlocked || !slices.Contains(active.DamageResistances, damage.Slashing) {
						t.Fatal("rage defenses", err)
					}
					adv, _ := starterCustomCheckModes(after.Starter, check.Request{Kind: check.SavingThrow, Stat: check.STR}, check.STR, false)
					if !adv {
						t.Fatal("rage save advantage missing")
					}
					fallen, err := ApplyStarterManualHP(after, 0)
					if err != nil || starterRageActive(fallen.Starter) || !starterRageActive(after.Starter) {
						t.Fatal("rage must end at zero HP", err)
					}
					ended, err := EndStarterCustomEffect(after, starterRageEffectID)
					if err != nil || starterRageActive(ended.Starter) || ended.Starter.Remaining[entry.PoolID] != int64(entry.Remaining)-1 {
						t.Fatal("rage removal", err)
					}
				}
				if klass.ID == "bard" {
					entry := findTestCatalogAbility(t, sheet, "bard-inspiration")
					after, err := ApplyStarterCatalogAbility(reloaded, StarterCatalogAbilityUse{ID: entry.ID}, nil)
					if err != nil || after.Starter.Remaining[entry.PoolID] != int64(entry.Remaining)-1 || entry.DieSides != 6 {
						t.Fatal("bardic inspiration", err)
					}
				}
				if klass.ID == "paladin" {
					entry := findTestCatalogAbility(t, sheet, "paladin-lay-on-hands-self")
					wounded, err := ApplyStarterManualHP(reloaded, reloaded.Starter.CurrentHP-3)
					if err != nil {
						t.Fatal(err)
					}
					after, err := ApplyStarterCatalogAbility(wounded, StarterCatalogAbilityUse{ID: entry.ID, Amount: 2}, nil)
					if err != nil || after.Starter.CurrentHP != reloaded.Starter.CurrentHP-1 || after.Starter.Remaining[entry.PoolID] != 3 {
						t.Fatal("lay on hands", err)
					}
					poisoned, err := SetStarterPersonalCondition(reloaded, StarterPersonalConditionChange{ID: "poisoned", Enabled: true})
					if err != nil {
						t.Fatal(err)
					}
					clean, err := ApplyStarterCatalogAbility(poisoned, StarterCatalogAbilityUse{ID: entry.ID, Cleanse: []string{"poisoned"}}, nil)
					if err != nil || clean.Starter.CurrentHP != poisoned.Starter.CurrentHP || clean.Starter.Remaining[entry.PoolID] != 0 ||
						slices.Contains(clean.Starter.PersonalConditions, "poisoned") || !slices.Contains(poisoned.Starter.PersonalConditions, "poisoned") {
						t.Fatal("condition removal", err)
					}
					if _, err := ApplyStarterCatalogAbility(clean, StarterCatalogAbilityUse{ID: entry.ID, Cleanse: []string{"poisoned"}}, nil); err == nil {
						t.Fatal("invalid second cleanse accepted")
					}
					if _, err := ApplyStarterCatalogAbility(after, StarterCatalogAbilityUse{ID: entry.ID, Amount: 4}, nil); err == nil {
						t.Fatal("overspent healing pool")
					}
					other, err := ApplyStarterCatalogAbility(after, StarterCatalogAbilityUse{ID: "paladin-lay-on-hands-other", Amount: 1}, nil)
					if err != nil || other.Starter.CurrentHP != after.Starter.CurrentHP || other.Starter.Remaining[entry.PoolID] != 2 {
						t.Fatal("external healing mutated self", err)
					}
				}
				if klass.ID == "sorcerer" || klass.ID == "warlock" && edition == ruleset.DnD2024 {
					testStarterMagicConversion(t, reloaded, klass.ID)
				}
				if klass.ID == "sorcerer" && edition == ruleset.DnD2024 {
					testStarterInnateSorcery(t, reloaded)
					testStarterSorcerousRestoration(t, reloaded)
				}
				if klass.ID == "cleric" && edition == ruleset.DnD2024 {
					testStarterDivineSpark(t, reloaded)
				}
				if klass.ID == "druid" && edition == ruleset.DnD2024 {
					testStarterDruidResurgence(t, reloaded)
				}
				if klass.ID == "monk" || klass.ID == "rogue" {
					level := BuilderLevel{ClassID: klass.ID, HPMode: health.Fixed}
					plan, err := ProjectStarterAdvancementPlan(reloaded, level)
					if err != nil {
						t.Fatal(err)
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
					advanced, err := ApplyStarterAdvancement(reloaded, StarterLevelChange{Level: level, Policies: policies})
					if err != nil {
						t.Fatal("level two", err)
					}
					newSheet, err := ProjectStarterSheet(advanced, 2)
					if err != nil {
						t.Fatal(err)
					}
					if klass.ID == "monk" && int(*newSheet.EffectiveSpeed) != int(*sheet.EffectiveSpeed)+10 {
						t.Fatal("monk movement not acquired at level two")
					}
					id := "rogue-dash"
					if klass.ID == "monk" {
						id = "monk-wind-dash"
					}
					entry := findTestCatalogAbility(t, newSheet, id)
					if _, err := ApplyStarterCatalogAbility(reloaded, StarterCatalogAbilityUse{ID: id}, nil); err == nil {
						t.Fatal("ability accepted before level gate")
					}
					turn, err := ApplyStarterTracking(advanced, action.Tracked)
					if err != nil {
						t.Fatal(err)
					}
					turn, err = StartStarterTurn(turn, 1, turn.ID, int(*newSheet.EffectiveSpeed))
					if err != nil {
						t.Fatal(err)
					}
					if klass.ID == "monk" {
						before := turn
						if edition == ruleset.DnD2014 {
							if _, err := ApplyStarterCatalogAbility(turn, StarterCatalogAbilityUse{ID: "monk-flurry"}, nil); err == nil {
								t.Fatal("2014 flurry before Attack action")
							}
							before, err = ApplyStarterManualSpend(before, StarterManualSpend{Cost: action.AttackPart, Confirmed: true})
							if err != nil {
								t.Fatal(err)
							}
						}
						flurry, err := ApplyStarterCatalogAbility(before, StarterCatalogAbilityUse{ID: "monk-flurry"}, nil)
						if err != nil || flurry.Starter.Turn.FlurryRemaining != 2 || flurry.Starter.Turn.BonusAvailable || flurry.Starter.Remaining[entry.PoolID] != before.Starter.Remaining[entry.PoolID]-1 {
							t.Fatal("flurry grant", err)
						}
						use := StarterCatalogAbilityUse{ID: "monk-flurry-dex", Roll: &StarterActionRollInput{AttackFaces: []int{15}, DamageFaces: []int{3}}}
						for i := 1; i >= 0; i-- {
							flurry, err = ApplyStarterCatalogAbility(flurry, use, nil)
							if err != nil || flurry.Starter.Turn.FlurryRemaining != i || flurry.Starter.Remaining[entry.PoolID] != before.Starter.Remaining[entry.PoolID]-1 {
								t.Fatal("flurry strike", err)
							}
						}
						if _, err := ApplyStarterCatalogAbility(flurry, use, nil); err == nil {
							t.Fatal("extra flurry strike")
						}
					}
					turn, err = ApplyStarterManualSpend(turn, StarterManualSpend{Cost: action.Move, Distance: 5, Confirmed: true})
					if err != nil {
						t.Fatal(err)
					}
					after, err := ApplyStarterCatalogAbility(turn, StarterCatalogAbilityUse{ID: id}, nil)
					if err != nil || after.Starter.Turn.BonusAvailable || after.Starter.Turn.MovementRemaining != 2*int(*newSheet.EffectiveSpeed)-5 {
						t.Fatal("catalog dash", err)
					}
					if entry.PoolID != "" && after.Starter.Remaining[entry.PoolID] != int64(entry.Remaining)-1 {
						t.Fatal("monk pool not spent")
					}
				}
				if !slices.ContainsFunc(sheet.Features, func(f SheetFeature) bool { return f.ID == "manual-class-mechanics" }) {
					t.Fatal("manual boundary absent")
				}
				if klass.ClassMagic != nil {
					var accessID, poolID string
					for _, s := range sheet.Spells {
						if s.Level == 0 || s.Timing != magic.Action {
							continue
						}
						for _, mode := range s.Modes {
							if mode.SourceID == klass.ID && len(mode.Options) > 0 {
								accessID, poolID = mode.AccessID, mode.Options[0].PoolID
								break
							}
						}
					}
					if accessID != "" {
						before := reloaded.Starter.Remaining[poolID]
						after, err := ApplyStarterCast(reloaded, accessID, poolID, action.Gate{Eligible: true})
						if err != nil || after.Starter.Remaining[poolID] != before-1 || reloaded.Starter.Remaining[poolID] != before {
							t.Fatal("class cast", err)
						}
						if _, err := ApplyStarterCast(reloaded, "class:"+klass.ID+":unacquired-spell", poolID, action.Gate{Eligible: true}); err == nil {
							t.Fatal("unacquired spell accepted")
						}
					}
				}
				if len(klass.FirstSubclasses) > 0 && sheet.Classes[0].SubclassID != klass.FirstSubclasses[0] {
					t.Fatal("subclass not persisted")
				}
			})
		}
	}
}

func testStarterMagicConversion(t *testing.T, d Document, classID string) {
	t.Helper()
	step := BuilderLevel{ClassID: classID, HPMode: health.Fixed}
	if classID == "sorcerer" && d.Profile.Edition == ruleset.DnD2024 {
		step.Metamagic = []string{"quickened", "extended"}
	}
	plan, err := ProjectStarterAdvancementPlan(d, step)
	if err != nil {
		t.Fatal(err)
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
	picks := &magic.ClassSpellChoices{ClassID: classID}
	for _, c := range plan.ClassMagic.CantripOptions[:int(plan.ClassMagic.CantripCount)] {
		picks.Cantrips = append(picks.Cantrips, c.ID)
	}
	for _, s := range plan.ClassMagic.SpellOptions[:int(plan.ClassMagic.SpellCount)] {
		picks.Spells = append(picks.Spells, s.ID)
	}
	d, err = ApplyStarterAdvancement(d, StarterLevelChange{Level: step, Policies: policies, ClassMagic: picks})
	if err != nil {
		t.Fatal(err)
	}
	switch classID {
	case "sorcerer":
		testStarterCreatedSpellSlots(t, d)
		const slot = "magic:slot:1"
		d, err = ApplyStarterResourceCorrection(d, starterSorceryPointPool, 1)
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 10)
		if err != nil {
			t.Fatal(err)
		}
		use := StarterCatalogAbilityUse{ID: "sorcerer-slot-to-points", SlotPoolID: slot}
		if _, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: use.ID, SlotPoolID: "magic:pact"}, nil); err == nil {
			t.Fatal("unknown pool as conversion source")
		}
		out, err := ApplyStarterCatalogAbility(d, use, nil)
		if err != nil || out.Starter.Remaining[slot] != d.Starter.Remaining[slot]-1 ||
			out.Starter.Remaining[starterSorceryPointPool] != 2 || out.Starter.Turn.BonusAvailable != (d.Profile.Edition == ruleset.DnD2024) {
			t.Fatal("slot conversion did not use both canonical balances or the edition action cost", err)
		}
		if _, err := ApplyStarterCatalogAbility(out, use, nil); err == nil {
			t.Fatal("allowed conversion into full sorcery pool")
		}
	case "warlock":
		const slot = "magic:pact"
		d, err = ApplyStarterResourceCorrection(d, slot, 0)
		if err != nil {
			t.Fatal(err)
		}
		use := StarterCatalogAbilityUse{ID: "warlock-magical-cunning"}
		out, err := ApplyStarterCatalogAbility(d, use, nil)
		if err != nil || out.Starter.Remaining[slot] != 1 || out.Starter.Remaining[starterPactRecoveryPool] != 0 {
			t.Fatal("ritual must restore one of two slots and use the long-rest counter", err)
		}
		if _, err := ApplyStarterCatalogAbility(out, use, nil); err == nil {
			t.Fatal("ritual allowed twice")
		}
	}
}

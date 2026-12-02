package character

import (
	"reflect"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Exercise the current playable origin path for every open species and
// lineage, not just isolated data validation. Manual features remain
// explicitly outside the automated transition coverage.
func TestAllOpenSpeciesCreateAndRestore(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		base := completeStarterDocument(t, edition)
		s := base.Draft.Origin.Selection
		c, err := origin.StarterCatalog(s.Profile, s.CatalogID, s.CatalogVersion)
		if err != nil {
			t.Fatal(err)
		}
		var speciesCount, combinations int
		for _, species := range c.Definitions {
			if species.Kind != origin.Species {
				continue
			}
			speciesCount++
			var variants []origin.Definition
			for _, variant := range c.Definitions {
				if variant.Kind == origin.Variant && variant.Parent == species.ID {
					variants = append(variants, variant)
				}
			}
			if !species.RequiresVariant {
				variants = append(variants, origin.Definition{})
			}
			for _, variant := range variants {
				combinations++
				t.Run(string(edition)+"/"+species.ID+"/"+variant.ID, func(t *testing.T) {
					d := completeStarterDocument(t, edition)
					s := &d.Draft.Origin.Selection
					s.SpeciesID, s.VariantID = species.ID, variant.ID
					s.Choices = map[string]map[string][]string{}
					selected := []origin.Definition{species, variant}
					for _, def := range c.Definitions {
						if def.ID == s.BackgroundID {
							selected = append(selected, def)
						}
					}
					known := map[string]bool{}
					key := func(g origin.Grant) string { return string(g.Kind) + ":" + g.Target }
					unique := func(g origin.Grant) bool { return g.Kind == origin.Language || g.Kind == origin.Skill }
					for _, def := range selected {
						for _, g := range def.Grants {
							if unique(g) {
								known[key(g)] = true
							}
						}
					}
					for _, def := range selected {
						for _, group := range def.Choices {
							if s.Choices[def.ID] == nil {
								s.Choices[def.ID] = map[string][]string{}
							}
							for _, g := range group.Options {
								if unique(g) && known[key(g)] {
									continue
								}
								if unique(g) {
									known[key(g)] = true
								}
								s.Choices[def.ID][group.ID] = append(s.Choices[def.ID][group.ID], g.ID)
								if len(s.Choices[def.ID][group.ID]) == group.Count {
									break
								}
							}
						}
					}
					r, err := origin.Resolve(c, *s, 1)
					if err != nil {
						t.Fatal(err)
					}
					if _, err := origin.Resolve(c, *s, 5); err != nil {
						t.Fatal("later level", err)
					}
					options, err := progression.StarterSkillOptions(s.Profile, "fighter")
					if err != nil {
						t.Fatal(err)
					}
					d.Draft.Choices.Skills = nil
					for _, id := range options {
						if !known["skill:"+string(id)] {
							d.Draft.Choices.Skills = append(d.Draft.Choices.Skills, check.Skill(id))
						}
						if len(d.Draft.Choices.Skills) == 2 {
							break
						}
					}
					initialized, err := InitializeStarterDocument(d)
					if err != nil {
						t.Fatal("initialize", err)
					}
					b, err := EncodeDocument(initialized)
					if err != nil {
						t.Fatal(err)
					}
					restored, err := DecodeDocument(b)
					if err != nil || !reflect.DeepEqual(initialized, restored) {
						t.Fatal("round trip", err)
					}
					sheet, err := ProjectStarterSheet(restored, 1)
					if err != nil || sheet.Origin.SpeciesID != species.ID || sheet.Origin.VariantID != variant.ID || sheet.BaseSpeed == nil || len(sheet.Origin.Grants) != len(r.Entitlements) {
						t.Fatal("sheet", err)
					}
					condition := ""
					switch species.ID {
					case "elf", "half-elf":
						condition = "charmed"
					case "dwarf":
						condition = "poisoned"
					case "halfling":
						condition = "frightened"
					}
					if condition != "" {
						if !slices.Contains(sheet.ConditionSaveAdvantages, condition) {
							t.Fatal("missing catalog condition protection", condition)
						}
						rolled, err := ApplyStarterCheckRoll(restored, StarterCheckRoll{Kind: check.SavingThrow, ID: "wis", AgainstCondition: condition, Faces: &roll.Faces{D20: []int{2, 15}}}, nil)
						if err != nil || rolled.Starter.RollHistory[0].Free.Result.Natural != 15 {
							t.Fatal("conditional origin save", err)
						}
					}
					if species.ID == "dragonborn" {
						entry := findTestCatalogAbility(t, sheet, "dragonborn-breath")
						die := entry.Action.Resolution.Damage[0].Dice
						wantCount, wantSides, wantCost := 2, 6, action.Main
						if edition == ruleset.DnD2024 {
							wantCount, wantSides, wantCost = 1, 10, action.AttackPart
						}
						if die.Count != wantCount || die.Sides != wantSides || entry.Action.Cost != wantCost {
							t.Fatal("wrong breath formula", entry)
						}
						turn, err := ApplyStarterTracking(restored, action.Tracked)
						if err != nil {
							t.Fatal(err)
						}
						turn, err = StartStarterTurn(turn, 1, turn.ID, int(*sheet.EffectiveSpeed))
						if err != nil {
							t.Fatal(err)
						}
						use := StarterCatalogAbilityUse{ID: entry.ID, Roll: &StarterActionRollInput{SaveResult: "success", DamageFaces: make([]int, wantCount)}}
						for i := range use.Roll.DamageFaces {
							use.Roll.DamageFaces[i] = 4
						}
						after, err := ApplyStarterCatalogAbility(turn, use, nil)
						if err != nil || after.Starter.Remaining[entry.PoolID] != int64(entry.Remaining)-1 || after.Starter.Turn.MainAvailable {
							t.Fatal("breath spend", err)
						}
						last := after.Starter.RollHistory[len(after.Starter.RollHistory)-1].Free
						if last.ActionOutcome != "half" || last.Result.Total != int64(4*wantCount) {
							t.Fatal("breath save evidence", last)
						}
						if _, err := ApplyStarterCatalogAbility(after, use, nil); err == nil {
							t.Fatal("second breath in same attack action")
						}
					}
					if edition == ruleset.DnD2024 && species.ID == "orc" {
						entry := findTestCatalogAbility(t, sheet, "orc-adrenaline-rush")
						turn, err := ApplyStarterTracking(restored, action.Tracked)
						if err != nil {
							t.Fatal(err)
						}
						turn, err = StartStarterTurn(turn, 1, turn.ID, int(*sheet.EffectiveSpeed))
						if err != nil {
							t.Fatal(err)
						}
						after, err := ApplyStarterCatalogAbility(turn, StarterCatalogAbilityUse{ID: entry.ID}, nil)
						if err != nil || after.Starter.TemporaryHP != int64(sheet.Proficiency) || after.Starter.Turn.BonusAvailable ||
							after.Starter.Turn.MovementRemaining != 2*int(*sheet.EffectiveSpeed) || after.Starter.Remaining[entry.PoolID] != int64(entry.Remaining)-1 {
							t.Fatal("adrenaline rush", err)
						}
					}
					if edition == ruleset.DnD2024 && species.ID == "gnome" {
						for _, q := range sheet.Checks {
							if q.Kind == check.SavingThrow && (q.Stat == check.INT || q.Stat == check.WIS || q.Stat == check.CHA) && !q.Advantage {
								t.Fatal("gnome mental save advantage missing", q)
							}
						}
						rolled, err := ApplyStarterCheckRoll(restored, StarterCheckRoll{Kind: check.SavingThrow, ID: "int", Faces: &roll.Faces{D20: []int{1, 20}}}, nil)
						if err != nil || rolled.Starter.RollHistory[0].Free.Result.Natural != 20 {
							t.Fatal("gnome roll", err)
						}
					}
					if edition == ruleset.DnD2024 && species.ID == "human" {
						for _, q := range sheet.Checks {
							if q.Kind == check.AbilityCheck && q.Stat == check.DEX && int64(sheet.Initiative.Total) != int64(q.Total)+int64(sheet.Proficiency) {
								t.Fatal("Alert applied to wrong check or missing", q, sheet.Initiative)
							}
						}
						rolled, err := ApplyStarterCheckRoll(restored, StarterCheckRoll{Kind: starterInitiativeKind, ID: "initiative", Faces: &roll.Faces{D20: []int{10}}}, nil)
						if err != nil || rolled.Starter.RollHistory[0].Free.Result.Total != 10+int64(sheet.Initiative.Total) {
							t.Fatal("Alert initiative roll", err)
						}
					}
					if species.ID == "half-elf" && (int(sheet.Abilities.STR) != d.Draft.Base.STR+1 || int(sheet.Abilities.DEX) != d.Draft.Base.DEX+1 || int(sheet.Abilities.CHA) != d.Draft.Base.CHA+2) {
						t.Fatal("selected half-elf ability increases", sheet.Abilities)
					}
				})
			}
		}
		want := 18
		if edition == ruleset.DnD2024 {
			want = 28
		}
		if speciesCount != 9 || combinations != want {
			t.Fatal("open species coverage", edition, speciesCount, combinations)
		}
	}
}

func TestRacialPoolsUnlockAtActualCharacterLevel(t *testing.T) {
	in, d, progressionSelection := starterSessionFixture(t, ruleset.DnD2024)
	d.Selection.CatalogVersion = "v2"
	d.Selection.SpeciesID, d.Selection.VariantID = "dragonborn", "dragon-black"
	delete(d.Selection.Choices, "dwarf")
	progressionSelection.Steps = progressionSelection.Steps[:4]
	for _, level := range []int{4, 5} {
		s := progressionSelection
		if level == 5 {
			s.Steps = append(append([]progression.Step(nil), s.Steps...), progression.Step{ClassID: "fighter", HPMode: health.Fixed})
		}
		initial, err := InitialStarterSession(in, d, s)
		if err != nil {
			t.Fatal(err)
		}
		var breath, flight int64
		for _, pool := range initial.Session.Resources {
			switch pool.Pool.Definition.ID {
			case "origin:dragonborn:breath":
				breath = pool.Pool.State.Capacity
			case "origin:dragonborn:draconic-flight":
				flight = pool.Pool.State.Capacity
			}
		}
		if level == 4 && (breath != 2 || flight != 0) || level == 5 && (breath != 3 || flight != 1) {
			t.Fatal("wrong level-dependent pools", level, breath, flight)
		}
	}
}

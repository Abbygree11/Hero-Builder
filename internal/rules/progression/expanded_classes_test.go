package progression

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestAllCoreClassHistories(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s := starter(edition)
		defs, err := StarterClasses(s.Profile, s.CatalogID, s.Version)
		if err != nil || len(defs) != 12 {
			t.Fatal(defs, err)
		}
		for _, d := range defs {
			t.Run(string(edition)+"/"+d.ID, func(t *testing.T) {
				s := starter(edition)
				start := ability.Scores{STR: 13, DEX: 13, CON: 14, INT: 13, WIS: 13, CHA: 13}
				stats := []effect.Stat{effect.STR, effect.DEX, effect.CON, effect.INT, effect.WIS, effect.CHA}
				for level := 1; level <= 20; level++ {
					step := Step{ClassID: d.ID, HPMode: health.Fixed}
					if level == 1 {
						step.HPMode = health.First
					}
					if level == d.SubclassLevel {
						step.SubclassID = d.Subclasses[0]
					}
					if slices.Contains(d.ASILevels, level) {
						step.ASI = []Increase{{Stat: stats[(level/2)%len(stats)], Amount: 2}}
					}
					s.Steps = append(s.Steps, step)
					r, err := Resolve(start, s)
					wantSaves := 2
					if d.ID == "monk" && level >= 14 {
						wantSaves = 6
					}
					if d.ID == "rogue" && level >= 15 {
						wantSaves = 3
						if edition == ruleset.DnD2024 {
							wantSaves = 4
						}
					}
					if err != nil || len(r.History) != level || len(r.Capabilities.InitialHitDice) != 1 || r.Capabilities.InitialHitDice[0].Sides != d.HitDie || len(r.Capabilities.SavingThrows) != wantSaves {
						t.Fatal(level, r, err)
					}
				}
			})
		}
	}
}

func TestDraconicResilienceScalesByClassLevel(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s := starter(edition)
		s.AllowMulticlass = true
		s.Steps = []Step{{ClassID: "sorcerer", HPMode: health.First}, {ClassID: "sorcerer", HPMode: health.Fixed}, {ClassID: "sorcerer", HPMode: health.Fixed}, {ClassID: "fighter", HPMode: health.Fixed}}
		if edition == ruleset.DnD2014 {
			s.Steps[0].SubclassID = "draconic-bloodline"
		} else {
			s.Steps[2].SubclassID = "draconic-sorcery"
		}
		r, err := Resolve(ability.Scores{STR: 14, DEX: 14, CON: 14, INT: 10, WIS: 10, CHA: 14}, s)
		if err != nil {
			t.Fatal(err)
		}
		// 6 + 4 + 4 + 6 hit dice, four CON modifiers, three sorcerer HP.
		if r.HP.Maximum != 31 {
			t.Fatal("draconic HP", edition, r.HP.Maximum)
		}
		n, err := effect.ResolveNumeric(len(s.Steps), r.Sources, nil)
		if err != nil || n.Total(effect.Target{Kind: effect.MaximumHP}) != 3 {
			t.Fatal("draconic HP source", n, err)
		}
	}
}

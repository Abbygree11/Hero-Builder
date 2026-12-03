package progression

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestEpicBoonPrerequisitesAndCap(t *testing.T) {
	s := fighterFour(ruleset.DnD2024)
	base := scores()
	base.STR = 20
	s.Steps[3].ASI = nil
	s.Steps[3].FeatID = "boon-of-fate"
	s.Steps[3].ASI = []Increase{{Stat: effect.STR, Amount: 1}}
	if _, err := Resolve(base, s); err == nil {
		t.Fatal("premature boon")
	}
	s = fighterFour(ruleset.DnD2024)
	for level := 5; level <= 18; level++ {
		step := Step{ClassID: "fighter", HPMode: health.Fixed}
		if slices.Contains([]int{6, 8, 12, 14, 16}, level) {
			step.ASI = []Increase{{Stat: effect.INT, Amount: 1}, {Stat: effect.DEX, Amount: 1}}
		}
		s.Steps = append(s.Steps, step)
	}
	options, err := NextOptions(base, s)
	if err != nil || !slices.Contains(options[0].Feats, "boon-of-fate") || slices.Contains(options[0].Feats, "boon-of-spell-recall") {
		t.Fatal(options, err)
	}
	s.Steps = append(s.Steps, Step{ClassID: "fighter", HPMode: health.Fixed, FeatID: "boon-of-fate", ASI: []Increase{{Stat: effect.STR, Amount: 1}}})
	r, err := Resolve(base, s)
	if err != nil || r.Scores.STR != 21 {
		t.Fatal(r, err)
	}
	if !slices.ContainsFunc(r.Capabilities.InitialResources, func(p resource.Recoverable) bool { return p.Pool.Definition.ID == BoonFatePoolID }) {
		t.Fatal("missing fate resource")
	}
	s.Steps[18].FeatID = "boon-of-spell-recall"
	if _, err := Resolve(base, s); err == nil {
		t.Fatal("spell recall without Spellcasting")
	}
	if _, ok := findAdvancementFeat(starter(ruleset.DnD2024).Profile, base, nil, 19, []magic.ClassLevel{{ClassID: "wizard", Level: 19}}, "boon-of-spell-recall"); !ok {
		t.Fatal("spell recall unavailable to wizard")
	}
	if _, ok := findAdvancementFeat(starter(ruleset.DnD2014).Profile, base, nil, 19, nil, "boon-of-fate"); ok {
		t.Fatal("boon leaked into 2014")
	}
}

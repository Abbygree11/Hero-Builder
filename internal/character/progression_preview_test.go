package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestPreviewProgressionCombinesOrigin(t *testing.T) {
	in := fixture(t)
	in.History = nil
	in.Sources = nil
	in.Checks = append(in.Checks, check.Request{Kind: check.SkillCheck, Skill: check.Insight})
	d := starterDraft(ruleset.DnD2024)
	s := progression.Selection{
		Profile:         d.Selection.Profile,
		CatalogID:       "srd-progression",
		Version:         "v1",
		AllowMulticlass: true,
		Steps: []progression.Step{
			{ClassID: "fighter", HPMode: health.First},
			{ClassID: "fighter", HPMode: health.Fixed},
			{ClassID: "fighter", HPMode: health.Fixed, SubclassID: "champion"},
			{ClassID: "fighter", HPMode: health.Fixed, FeatID: "tough"},
			{ClassID: "wizard", HPMode: health.Fixed},
		},
	}
	r, err := PreviewProgression(in, d, s)
	if err != nil || r.Snapshot.Level != 5 || r.Snapshot.Proficiency != 3 ||
		r.Snapshot.Abilities.Scores.INT != 18 || r.Snapshot.HP.Maximum != 57 || r.Progression.HP.Maximum != 52 ||
		r.Snapshot.Checks[3].Total != 4 || r.Progression.Slots.EffectiveCasterLevel != 1 {
		t.Fatal(r, err)
	}
	again, err := PreviewProgression(in, d, s)
	if err != nil || !reflect.DeepEqual(r, again) || in.Base.INT != 16 || len(in.History) != 0 || len(in.Sources) != 0 {
		t.Fatal("projection not repeatable", again, err)
	}
	s.Steps[3].FeatID = ""
	s.Steps[3].ASI = []progression.Increase{{Stat: effect.CON, Amount: 2}}
	r, err = PreviewProgression(in, d, s)
	if err != nil || r.Snapshot.Abilities.Scores.CON != 16 || r.Snapshot.HP.Maximum != 52 {
		t.Fatal("replacement did not recalculate", r, err)
	}
	in.Sources = []effect.Source{{ID: "temporary", Name: "Temporary", Kind: effect.Item, Effects: []effect.AbilityEffect{{ID: "int", Stat: effect.INT, Amount: 2}}}}
	if out, err := PreviewProgression(in, d, s); err == nil || !reflect.DeepEqual(out, ProgressionPreview{}) {
		t.Fatal("unsupported ability effect accepted", out, err)
	}
}

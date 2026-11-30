package character

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func originFixture() (origin.Catalog, origin.Selection) {
	ref := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2014, Version: ruleset.InitialVersion}
	c := origin.Catalog{ID: "demo", Version: "v1", Profile: ref, Source: "synthetic", License: "test", Definitions: []origin.Definition{
		{ID: "folk", Name: "Folk", Kind: origin.Species, FixedASI: []origin.Increase{{Stat: effect.CON, Amount: 2}},
			Bonuses: []effect.NumericEffect{{ID: "hp", Target: effect.Target{Kind: effect.MaximumHP}, PerLevel: 1}},
			Grants:  []origin.Grant{{ID: "skill", Kind: origin.Skill, Target: "perception"}}},
		{ID: "other", Name: "Other", Kind: origin.Species},
		{ID: "scholar", Name: "Scholar", Kind: origin.Background, Grants: []origin.Grant{{ID: "skill", Kind: origin.Skill, Target: "perception"}, {ID: "study", Kind: origin.Skill, Target: "investigation"}}},
	}}
	s := origin.Selection{CatalogID: c.ID, CatalogVersion: c.Version, Profile: ref, SpeciesID: "folk", BackgroundID: "scholar"}
	return c, s
}

func TestCalculateWithOrigin(t *testing.T) {
	in := fixture(t)
	in.Checks = append(in.Checks, check.Request{Kind: check.SkillCheck, Skill: check.Perception, Rank: check.Half})
	c, selection := originFixture()
	state, bindings := lifecycleFixture()
	before, _ := json.Marshal(in)
	a, err := CalculateWithOrigin(in, state, bindings, c, selection)
	if err != nil || a.Snapshot.Abilities.Scores.CON != 18 || a.Snapshot.HP.Maximum != 28 ||
		a.Snapshot.Checks[3].Total != 3 || a.Snapshot.Checks[0].Total != 13 {
		t.Fatal(a, err)
	}
	again, err := CalculateWithOrigin(in, state, bindings, c, selection)
	if err != nil || !reflect.DeepEqual(a, again) {
		t.Fatal("not repeatable", err)
	}
	selection.SpeciesID = "other"
	b, err := CalculateWithOrigin(in, state, bindings, c, selection)
	if err != nil || b.Snapshot.Abilities.Scores.CON != 16 || b.Snapshot.HP.Maximum != 24 ||
		b.Snapshot.Checks[3].Total != 3 || b.Snapshot.AC.AC != 15 {
		t.Fatal("replacement removed independent grants", b, err)
	}
	after, _ := json.Marshal(in)
	if string(before) != string(after) {
		t.Fatal("mutated input")
	}
}

func TestCalculateWithOriginRejectsDoubleProjection(t *testing.T) {
	in := fixture(t)
	c, s := originFixture()
	r, err := origin.Resolve(c, s, 2)
	if err != nil {
		t.Fatal(err)
	}
	in.Sources = append(in.Sources, r.Sources...)
	if out, err := CalculateWithOrigin(in, lifecycle.State{}, nil, c, s); err == nil || !reflect.DeepEqual(out, OriginSnapshot{}) {
		t.Fatal("accepted materialized origin", out, err)
	}
	in = fixture(t)
	c.Definitions[0].Bonuses[0].Condition = "unknown"
	if out, err := CalculateWithOrigin(in, lifecycle.State{}, nil, c, s); err == nil || !reflect.DeepEqual(out, OriginSnapshot{}) {
		t.Fatal("accepted invalid effect", out, err)
	}
}

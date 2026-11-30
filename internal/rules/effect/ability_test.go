package effect

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
)

func initial() ability.Scores {
	return ability.Scores{STR: 10, DEX: 17, CON: 14, INT: 16, WIS: 12, CHA: 10}
}
func capAt(v int) *int { return &v }
func TestPermanentAndConditional(t *testing.T) {
	base := initial()
	sources := []Source{
		{ID: "feat", Name: "Feat", Kind: Feat, Effects: []AbilityEffect{{ID: "dex", Stat: DEX, Amount: 1, Cap: capAt(20)}}},
		{ID: "manual", Name: "Manual", Kind: Manual, Effects: []AbilityEffect{{ID: "int", Stat: INT, Amount: 2}}},
		{ID: "item", Name: "Item", Kind: Item, Effects: []AbilityEffect{{ID: "dex", Stat: DEX, Amount: 2, Condition: "equipped:item", Priority: 1}}},
	}
	a, e := ResolveAbilities(base, ability.Standard, sources, nil)
	if e != nil || a.Scores.DEX != 18 || a.Scores.INT != 18 || len(a.Changes) != 2 {
		t.Fatalf("%+v %v", a, e)
	}
	again, e := ResolveAbilities(base, ability.Standard, sources, nil)
	if e != nil || !reflect.DeepEqual(a, again) || base != initial() {
		t.Fatal("not repeatable")
	}
	b, e := ResolveAbilities(base, ability.Standard, sources, map[string]bool{"equipped:item": true})
	if e != nil || b.Scores.DEX != 20 || len(b.Changes) != 3 {
		t.Fatalf("%+v %v", b, e)
	}
	c, e := ResolveAbilities(base, ability.Standard, sources[1:], nil)
	if e != nil || c.Scores.DEX != 17 || c.Scores.INT != 18 {
		t.Fatalf("%+v %v", c, e)
	}
	if b.Changes[1].SourceID != "manual" || b.Changes[2].EffectID != "dex" || b.Changes[2].Before != 18 || b.Changes[2].After != 20 {
		t.Fatal(b.Changes)
	}
	data, e := json.Marshal(sources)
	if e != nil {
		t.Fatal(e)
	}
	var decoded []Source
	if e = json.Unmarshal(data, &decoded); e != nil || !reflect.DeepEqual(sources, decoded) {
		t.Fatal(e)
	}
}
func TestCapAndOrder(t *testing.T) {
	base := initial()
	base.DEX = 19
	s := Source{ID: "feat", Name: "Feat", Kind: Feat, Effects: []AbilityEffect{{ID: "a", Stat: DEX, Amount: 2, Cap: capAt(20)}, {ID: "b", Stat: DEX, Amount: 1, Cap: capAt(20)}}}
	a, e := ResolveAbilities(base, ability.Standard, []Source{s}, nil)
	if e != nil || a.Scores.DEX != 20 || a.Changes[0].After != 20 || a.Changes[1].After != 20 {
		t.Fatalf("%+v %v", a, e)
	}
	base.DEX = 22
	a, e = ResolveAbilities(base, ability.Standard, []Source{s}, nil)
	if e != nil || a.Scores.DEX != 22 {
		t.Fatalf("cap lowered score: %+v %v", a, e)
	}
	s.Effects[1].Cap = capAt(22)
	if _, e = ResolveAbilities(base, ability.Standard, []Source{s}, nil); e == nil {
		t.Fatal("ambiguous order")
	}
	s.Effects[1].Priority = 1
	a, e = ResolveAbilities(initial(), ability.Standard, []Source{s}, nil)
	if e != nil || a.Scores.DEX != 20 {
		t.Fatalf("%+v %v", a, e)
	}
	s.Effects[0], s.Effects[1] = s.Effects[1], s.Effects[0]
	b, e := ResolveAbilities(initial(), ability.Standard, []Source{s}, nil)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal("input order changed result")
	}
}
func TestAllStatsAndIntegration(t *testing.T) {
	base := initial()
	s := Source{ID: "feat", Name: "Feat", Kind: Feat, Effects: []AbilityEffect{{ID: "a", Stat: STR, Amount: 1}, {ID: "b", Stat: DEX, Amount: 1}, {ID: "c", Stat: CON, Amount: 1}, {ID: "d", Stat: INT, Amount: 2}, {ID: "e", Stat: WIS, Amount: -1}, {ID: "f", Stat: CHA, Amount: 1}}}
	r, e := ResolveAbilities(base, ability.Standard, []Source{s}, nil)
	if e != nil || r.Scores != (ability.Scores{STR: 11, DEX: 18, CON: 15, INT: 18, WIS: 11, CHA: 11}) {
		t.Fatalf("%+v %v", r, e)
	}
	ac, e := armor.Unarmored().Evaluate(r.Scores, ability.Standard)
	if e != nil || ac != 14 {
		t.Fatalf("AC %d %v", ac, e)
	}
	c, e := check.Calculate(r.Scores, ability.Standard, 4, check.Request{Kind: check.SkillCheck, Skill: check.Investigation, Rank: check.Expertise, Bonuses: []check.Bonus{{ID: "manual", Name: "Manual", Value: 2}}})
	if e != nil || c.Total != 14 {
		t.Fatalf("check %+v %v", c, e)
	}
	f := damage.Formula{{Type: damage.Force, Ability: &damage.AbilityTerm{Stat: damage.DEX, Coefficient: 2}}}
	d, e := f.Resolve(&r.Scores, ability.Standard)
	if e != nil || d[0].Flat != 8 {
		t.Fatalf("damage %+v %v", d, e)
	}
}
func TestInvalid(t *testing.T) {
	b := initial()
	good := AbilityEffect{ID: "a", Stat: DEX, Amount: 1}
	for _, x := range []AbilityEffect{{ID: "", Stat: DEX, Amount: 1}, {ID: "a", Stat: "bad", Amount: 1}, {ID: "a", Stat: DEX, Amount: 0}, {ID: "a", Stat: DEX, Amount: 1001}, {ID: "a", Stat: DEX, Amount: -1, Cap: capAt(20)}, {ID: "a", Stat: DEX, Amount: 1, Cap: capAt(0)}, {ID: "a", Stat: DEX, Amount: 1, Condition: " bad"}, {ID: "a", Stat: DEX, Amount: 1, Priority: 1001}, {ID: "a", Stat: DEX, Amount: -100}} {
		r, e := ResolveAbilities(b, ability.Standard, []Source{{ID: "s", Name: "s", Kind: Feat, Effects: []AbilityEffect{x}}}, nil)
		if e == nil || !reflect.DeepEqual(r, Result{}) {
			t.Fatalf("accepted %+v", x)
		}
	}
	for _, s := range [][]Source{{{ID: "", Name: "s", Kind: Feat}}, {{ID: "s", Name: "s", Kind: "bad"}}, {{ID: "s", Name: "s", Kind: Feat, Effects: []AbilityEffect{good, good}}}, {{ID: "s", Name: "s", Kind: Feat}, {ID: "s", Name: "s", Kind: Item}}} {
		if _, e := ResolveAbilities(b, ability.Standard, s, nil); e == nil {
			t.Fatal("invalid source")
		}
	}
	b.DEX = 0
	if _, e := ResolveAbilities(b, ability.Standard, nil, nil); e == nil {
		t.Fatal("invalid base")
	}
}

func TestHealthAndLimits(t *testing.T) {
	base := initial()
	source := Source{ID: "con", Name: "Constitution", Kind: Feat, Effects: []AbilityEffect{{ID: "a", Stat: CON, Amount: 2}}}
	r, e := ResolveAbilities(base, ability.Standard, []Source{source}, nil)
	if e != nil {
		t.Fatal(e)
	}
	h := health.History{{ClassID: "fighter", HitDie: 10, Mode: health.First, Constitution: 14}, {ClassID: "fighter", HitDie: 10, Mode: health.Fixed, Constitution: 14}}
	before, e := h.Maximum(base.CON, ability.Standard, 0)
	if e != nil {
		t.Fatal(e)
	}
	after, e := h.Maximum(r.Scores.CON, ability.Standard, 0)
	if e != nil || after.Maximum-before.Maximum != 2 {
		t.Fatalf("%+v %v", after, e)
	}
	base.CON = 30
	if _, e = ResolveAbilities(base, ability.Standard, []Source{source}, nil); e == nil {
		t.Fatal("standard overflow")
	}
	base.CON = MaxScore
	if _, e = ResolveAbilities(base, ability.Homebrew, []Source{source}, nil); e == nil {
		t.Fatal("technical limit")
	}
	base.CON = MaxScore + 1
	if _, e = ResolveAbilities(base, ability.Homebrew, nil, nil); e == nil {
		t.Fatal("technical base limit")
	}
}

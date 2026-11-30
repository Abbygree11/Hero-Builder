package effect

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

func numericFixture() []Source {
	return []Source{
		{ID: "tough", Name: "Tough", Kind: Feat, Bonuses: []NumericEffect{{ID: "hp", Target: Target{Kind: MaximumHP}, PerLevel: 2}}},
		{ID: "ring", Name: "Ring", Kind: Item, Bonuses: []NumericEffect{{ID: "skill", Target: Target{Kind: SkillBonus, ID: "investigation"}, Fixed: 3, Condition: "equipped:ring"}, {ID: "ac", Target: Target{Kind: ArmorClass}, Fixed: 1, Condition: "equipped:ring"}}},
		{ID: "manual", Name: "Manual", Kind: Manual, Bonuses: []NumericEffect{{ID: "skill", Target: Target{Kind: SkillBonus, ID: "investigation"}, Fixed: 2}, {ID: "save", Target: Target{Kind: SaveBonus, ID: "dex"}, Fixed: -1}, {ID: "pool", Target: Target{Kind: ResourceCapacity, ID: "wind"}, Fixed: 1}}},
	}
}
func TestNumericScalingAndRemoval(t *testing.T) {
	s := numericFixture()
	facts := map[string]bool{"equipped:ring": true}
	hp := Target{Kind: MaximumHP}
	skill := Target{Kind: SkillBonus, ID: "investigation"}
	for _, level := range []int{1, 4, 5, 20} {
		r, e := ResolveNumeric(level, s, facts)
		if e != nil || r.Total(hp) != int64(2*level) || r.Total(skill) != 5 {
			t.Fatalf("%+v %v", r, e)
		}
		again, e := ResolveNumeric(level, s, facts)
		if e != nil || !reflect.DeepEqual(r, again) {
			t.Fatal("not repeatable")
		}
	}
	r, e := ResolveNumeric(5, s[1:], nil)
	if e != nil || r.Total(hp) != 0 || r.Total(skill) != 2 || r.Total(Target{Kind: ArmorClass}) != 0 || r.Total(Target{Kind: SaveBonus, ID: "dex"}) != -1 || r.Total(Target{Kind: ResourceCapacity, ID: "wind"}) != 1 {
		t.Fatalf("%+v %v", r, e)
	}
	if r.Total(Target{Kind: SkillBonus, ID: "perception"}) != 0 {
		t.Fatal("leaked target")
	}
}
func TestNumericOrderAndJSON(t *testing.T) {
	s := numericFixture()
	facts := map[string]bool{"equipped:ring": true}
	data, e := json.Marshal(s)
	if e != nil {
		t.Fatal(e)
	}
	var decoded []Source
	if e = json.Unmarshal(data, &decoded); e != nil || !reflect.DeepEqual(s, decoded) {
		t.Fatal(e)
	}
	a, e := ResolveNumeric(5, s, facts)
	if e != nil {
		t.Fatal(e)
	}
	decoded[0], decoded[2] = decoded[2], decoded[0]
	decoded[0].Bonuses[0], decoded[0].Bonuses[2] = decoded[0].Bonuses[2], decoded[0].Bonuses[0]
	b, e := ResolveNumeric(5, decoded, facts)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatalf("%+v %v", b, e)
	}
	if a.Contributions[0].SourceID != "manual" || a.Contributions[0].SourceName != "Manual" || a.Contributions[0].EffectID != "pool" || a.Contributions[0].Value != 1 {
		t.Fatal(a)
	}
}
func TestNumericInvalid(t *testing.T) {
	for _, level := range []int{0, 21, -1} {
		if _, e := ResolveNumeric(level, nil, nil); e == nil {
			t.Fatal("bad level")
		}
	}
	good := NumericEffect{ID: "x", Target: Target{Kind: MaximumHP}, Fixed: 1}
	for _, b := range []NumericEffect{{ID: "x", Target: Target{Kind: "bad"}, Fixed: 1}, {ID: "x", Target: Target{Kind: SkillBonus, ID: "bad"}, Fixed: 1}, {ID: "x", Target: Target{Kind: SaveBonus, ID: "bad"}, Fixed: 1}, {ID: "x", Target: Target{Kind: ResourceCapacity}, Fixed: 1}, {ID: "x", Target: Target{Kind: MaximumHP, ID: "unexpected"}, Fixed: 1}, {ID: "", Target: Target{Kind: MaximumHP}, Fixed: 1}, {ID: "x", Target: Target{Kind: MaximumHP}}, {ID: "x", Target: Target{Kind: MaximumHP}, Fixed: 1001}, {ID: "x", Target: Target{Kind: MaximumHP}, PerLevel: -1001}, {ID: "x", Target: Target{Kind: MaximumHP}, Fixed: 1, Condition: " bad"}} {
		s := []Source{{ID: "s", Name: "S", Kind: Feat, Bonuses: []NumericEffect{b}}}
		r, e := ResolveNumeric(5, s, nil)
		if e == nil || !reflect.DeepEqual(r, NumericResult{}) {
			t.Fatalf("accepted %+v", b)
		}
		if _, e = ResolveAbilities(initial(), ability.Standard, s, nil); e == nil {
			t.Fatal("inconsistent source validation")
		}
	}
	for _, s := range [][]Source{{{ID: "s", Name: "S", Kind: Feat, Bonuses: []NumericEffect{good, good}}}, {{ID: "s", Name: "S", Kind: Feat, Effects: []AbilityEffect{{ID: "x", Stat: DEX, Amount: 1}}, Bonuses: []NumericEffect{good}}}, {{ID: "s", Name: "S", Kind: Feat}, {ID: "s", Name: "S", Kind: Manual}}} {
		if _, e := ResolveNumeric(5, s, nil); e == nil {
			t.Fatal("duplicate")
		}
	}
}
func TestNumericIntegration(t *testing.T) {
	s := numericFixture()
	r, e := ResolveNumeric(5, s, map[string]bool{"equipped:ring": true})
	if e != nil {
		t.Fatal(e)
	}
	h := health.History{{ClassID: "fighter", HitDie: 10, Mode: health.First, Constitution: 14}}
	for i := 1; i < 5; i++ {
		h = append(h, health.Level{ClassID: "fighter", HitDie: 10, Mode: health.Fixed, Constitution: 14})
	}
	max, e := h.Maximum(14, ability.Standard, int(r.Total(Target{Kind: MaximumHP})))
	if e != nil || max.Maximum != 54 {
		t.Fatalf("HP %+v %v", max, e)
	}
	q := check.Request{Kind: check.SkillCheck, Skill: check.Investigation, Rank: check.Expertise, Bonuses: []check.Bonus{{ID: "resolved", Name: "Effects", Value: int(r.Total(Target{Kind: SkillBonus, ID: "investigation"}))}}}
	c, e := check.Calculate(initial(), ability.Standard, 3, q)
	if e != nil || c.Total != 14 {
		t.Fatalf("check %+v %v", c, e)
	}
	a, e := armor.Calculate(initial(), ability.Standard, armor.Context{}, []armor.Base{{ID: "normal", Formula: armor.Unarmored(), Requirement: armor.NoArmor}}, "normal", []armor.Bonus{{ID: "resolved", Value: int(r.Total(Target{Kind: ArmorClass})), Requirement: armor.AnyArmor}})
	if e != nil || a.AC != 14 {
		t.Fatalf("AC %+v %v", a, e)
	}
	pool, e := (resource.State{Capacity: 3, Remaining: 1}).Resize(3+r.Total(Target{Kind: ResourceCapacity, ID: "wind"}), resource.PreserveRemaining)
	if e != nil || pool != (resource.State{Capacity: 4, Remaining: 1}) {
		t.Fatalf("pool %+v %v", pool, e)
	}
}

func TestNumericTargetAndBounds(t *testing.T) {
	for _, id := range []string{"str", "dex", "con", "int", "wis", "cha"} {
		for _, k := range []TargetKind{AbilityCheckBonus, SaveBonus} {
			if e := (Target{Kind: k, ID: id}).validate(); e != nil {
				t.Fatal(e)
			}
		}
	}
	for _, k := range []TargetKind{AbilityCheckBonus, SaveBonus} {
		if (Target{Kind: k}).validate() == nil {
			t.Fatal("missing stat")
		}
	}
	s := []Source{{ID: "s", Name: "S", Kind: Manual, Bonuses: []NumericEffect{{ID: "both", Target: Target{Kind: MaximumHP}, Fixed: -1000, PerLevel: 1000}}}}
	r, e := ResolveNumeric(20, s, nil)
	if e != nil || r.Total(Target{Kind: MaximumHP}) != 19000 {
		t.Fatalf("%+v %v", r, e)
	}
	r, e = ResolveNumeric(1, s, nil)
	if e != nil || r.Total(Target{Kind: MaximumHP}) != 0 || len(r.Contributions) != 1 {
		t.Fatal(r, e)
	}
	s[0].Effects = []AbilityEffect{{ID: "invalid", Stat: "bad", Amount: 1}}
	if _, e = ResolveNumeric(1, s, nil); e == nil {
		t.Fatal("invalid ability effect")
	}
	if _, e = ResolveNumeric(1, make([]Source, 101), nil); e == nil {
		t.Fatal("too many sources")
	}
}

package check

import (
	"encoding/json"
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"reflect"
	"testing"
)

func stats() ability.Scores {
	return ability.Scores{STR: 8, DEX: 18, CON: 14, INT: 16, WIS: 12, CHA: 10}
}
func TestSkills(t *testing.T) {
	groups := map[Stat][]Skill{STR: {Athletics}, DEX: {Acrobatics, SleightOfHand, Stealth}, INT: {Arcana, History, Investigation, Nature, Religion}, WIS: {AnimalHandling, Insight, Medicine, Perception, Survival}, CHA: {Deception, Intimidation, Performance, Persuasion}}
	n := 0
	for stat, skills := range groups {
		for _, skill := range skills {
			n++
			got, e := DefaultStat(skill)
			if e != nil || got != stat {
				t.Fatalf("%s %s %v", skill, got, e)
			}
		}
	}
	if n != 18 {
		t.Fatal(n)
	}
}
func TestInvestigation(t *testing.T) {
	s := stats()
	q := Request{Kind: SkillCheck, Skill: Investigation, Rank: Expertise, Bonuses: []Bonus{{ID: "manual", Name: "Manual", Value: 2}, {ID: "penalty", Name: "Penalty", Value: -1}}}
	r, e := Calculate(s, ability.Standard, 4, q)
	if e != nil || r.Total != 12 || r.Stat != INT || len(r.Contributions) != 4 {
		t.Fatalf("%+v %v", r, e)
	}
	s.INT = 18
	r, e = Calculate(s, ability.Standard, 4, q)
	if e != nil || r.Total != 13 {
		t.Fatalf("%+v %v", r, e)
	}
	q.Bonuses = q.Bonuses[:1]
	r, e = Calculate(s, ability.Standard, 4, q)
	if e != nil || r.Total != 14 {
		t.Fatalf("%+v %v", r, e)
	}
	q.Stat = STR
	r, e = Calculate(s, ability.Standard, 4, q)
	if e != nil || r.Total != 9 {
		t.Fatalf("%+v %v", r, e)
	}
	data, e := json.Marshal(q)
	if e != nil {
		t.Fatal(e)
	}
	var decoded Request
	if e = json.Unmarshal(data, &decoded); e != nil || !reflect.DeepEqual(q, decoded) {
		t.Fatal(e)
	}
}
func TestRanksToolsAndPassive(t *testing.T) {
	for _, tc := range []struct {
		rank Rank
		tool bool
		want int64
		adv  bool
	}{{None, false, 1, false}, {Half, false, 2, false}, {Proficient, false, 4, false}, {Expertise, false, 7, false}, {None, true, 4, false}, {Half, true, 4, false}, {Proficient, true, 4, true}, {Expertise, true, 7, true}} {
		q := Request{Kind: SkillCheck, Skill: Perception, Rank: tc.rank, ToolTrained: tc.tool}
		r, e := Calculate(stats(), ability.Standard, 3, q)
		if e != nil || r.Total != tc.want || r.Advantage != tc.adv {
			t.Fatalf("%+v %v", r, e)
		}
	}
	q := Request{Kind: SkillCheck, Skill: Perception, Rank: Proficient, Advantage: true}
	r, e := Calculate(stats(), ability.Standard, 3, q)
	if e != nil || r.Passive == nil || *r.Passive != 19 {
		t.Fatalf("%+v %v", r, e)
	}
	q.Disadvantage = true
	r, e = Calculate(stats(), ability.Standard, 3, q)
	if e != nil || *r.Passive != 14 || r.Advantage || r.Disadvantage {
		t.Fatalf("%+v %v", r, e)
	}
	q.Advantage = false
	r, e = Calculate(stats(), ability.Standard, 3, q)
	if e != nil || *r.Passive != 9 {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestOtherChecks(t *testing.T) {
	for _, tc := range []struct {
		q       Request
		want    int64
		passive bool
	}{{Request{Kind: SavingThrow, Stat: DEX, Rank: Proficient}, 8, false}, {Request{Kind: AbilityCheck, Stat: CON}, 2, true}, {Request{Kind: AbilityCheck, Stat: CHA, ToolTrained: true}, 4, true}} {
		r, e := Calculate(stats(), ability.Standard, 4, tc.q)
		if e != nil || r.Total != tc.want || (r.Passive != nil) != tc.passive {
			t.Fatalf("%+v %v", r, e)
		}
	}
}
func TestInvalid(t *testing.T) {
	for _, q := range []Request{{}, {Kind: SkillCheck, Skill: "bad"}, {Kind: SkillCheck, Skill: Perception, Stat: "bad"}, {Kind: SavingThrow, Stat: DEX, ToolTrained: true}, {Kind: AbilityCheck, Stat: INT, Skill: Arcana}, {Kind: AbilityCheck, Stat: INT, Rank: "bad"}, {Kind: SkillCheck, Skill: Perception, Bonuses: []Bonus{{ID: "ability", Name: "x", Value: 1}}}, {Kind: SkillCheck, Skill: Perception, Bonuses: []Bonus{{ID: "x", Name: "x"}, {ID: "x", Name: "y"}}}, {Kind: SkillCheck, Skill: Perception, Bonuses: []Bonus{{ID: "x", Name: "", Value: 1}}}, {Kind: SkillCheck, Skill: Perception, Bonuses: []Bonus{{ID: "x", Name: "x", Value: 1000001}}}} {
		r, e := Calculate(stats(), ability.Standard, 4, q)
		if e == nil || !reflect.DeepEqual(r, Result{}) {
			t.Fatalf("accepted %+v %+v %v", q, r, e)
		}
	}
	q := Request{Kind: SkillCheck, Skill: Perception}
	if _, e := Calculate(stats(), ability.Standard, -1, q); e == nil {
		t.Fatal("negative PB")
	}
	s := stats()
	s.WIS = 0
	if _, e := Calculate(s, ability.Standard, 4, q); e == nil {
		t.Fatal("bad score")
	}
}

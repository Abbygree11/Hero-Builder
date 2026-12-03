package character

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestRageWeaponBonusByEdition(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeStarterDocument(t, edition)
		for _, tc := range []struct {
			level int
			want  int
		}{{1, 2}, {8, 2}, {9, 3}, {15, 3}, {16, 4}} {
			if got := starterRageWeaponBonus(d.Profile, true, tc.level, check.STR, true); got != tc.want {
				t.Fatal("rage damage", got, tc)
			}
			want := 0
			if edition == ruleset.DnD2024 {
				want = tc.want
			}
			if got := starterRageWeaponBonus(d.Profile, true, tc.level, check.STR, false); got != want {
				t.Fatal("ranged strength rage", got, tc)
			}
			if starterRageWeaponBonus(d.Profile, true, tc.level, check.DEX, true) != 0 || starterRageWeaponBonus(d.Profile, false, tc.level, check.STR, true) != 0 {
				t.Fatal("rage bonus leaked")
			}
		}
	}
}

func TestPrimalKnowledgeChoiceAndCheck(t *testing.T) {
	profile := completeStarterDocument(t, ruleset.DnD2024).Profile
	options, count, err := progression.AdditionalSkillChoices(profile, "barbarian", "berserker", 3, 3)
	if err != nil || count != 1 || !slices.Contains(options, check.Perception) || slices.Contains(options, check.Arcana) {
		t.Fatal(options, count, err)
	}
	snap := Snapshot{Proficiency: 2, Abilities: effect.Result{Scores: ability.Scores{STR: 18, DEX: 12, CON: 14, INT: 10, WIS: 10, CHA: 10}}}
	q := check.Request{Kind: check.SkillCheck, Skill: check.Stealth, Rank: check.Expertise}
	base, err := check.Calculate(snap.Abilities.Scores, ability.Standard, snap.Proficiency, q)
	if err != nil {
		t.Fatal(err)
	}
	r, err := starterPrimalKnowledgeCheck(snap, q, base)
	if err != nil || r.Stat != check.STR || r.Total != 8 || base.Total != 5 {
		t.Fatal(r, base, err)
	}
	p := ProgressionPreview{Progression: progression.Result{Profile: profile, Classes: []magic.ClassLevel{{ClassID: "barbarian", Level: 3}}}}
	s := &StarterState{}
	if starterPrimalKnowledgeAvailable(p, s, q) {
		t.Fatal("primal knowledge outside rage")
	}
	s.CustomEffects = map[string]StarterCustomEffect{starterRageEffectID: {}}
	if !starterPrimalKnowledgeAvailable(p, s, q) || starterPrimalKnowledgeAvailable(p, s, check.Request{Kind: check.SkillCheck, Skill: check.Arcana}) {
		t.Fatal("wrong primal knowledge gate")
	}
}

func TestMindlessRageConditionTerminationByEdition(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: edition}, Classes: []magic.ClassLevel{{ClassID: "barbarian", SubclassID: "berserker", Level: 6}}}}
		s := &StarterState{PersonalConditions: []string{"charmed", "frightened", "poisoned"}}
		if err := starterMindlessRageEndConditions(p, s); err != nil {
			t.Fatal(err)
		}
		want := 3
		if edition == ruleset.DnD2024 {
			want = 1
		}
		if len(s.PersonalConditions) != want || !slices.Contains(s.PersonalConditions, "poisoned") {
			t.Fatal(edition, s.PersonalConditions)
		}
	}
}

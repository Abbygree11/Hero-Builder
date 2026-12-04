package character

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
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

func TestIndomitableMightUsesClassLevelEditionAndResolvedStat(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: edition}, Classes: []magic.ClassLevel{{ClassID: "barbarian", Level: 17}, {ClassID: "fighter", Level: 2}}}, Snapshot: Snapshot{Abilities: effect.Result{Scores: ability.Scores{STR: 23}}}}
		s := &StarterState{}
		q := check.Request{Kind: check.SkillCheck, Skill: check.Athletics}
		r := check.Result{Stat: check.STR}
		if starterCatalogCheckTotalMinimum(p, s, q, r, false) != 0 {
			t.Fatal("character level must not unlock Indomitable Might")
		}
		p.Progression.Classes[0].Level = 18
		if starterCatalogCheckTotalMinimum(p, s, q, r, false) != 23 {
			t.Fatal("effective Strength floor missing")
		}
		q.Kind = check.SavingThrow
		want := 0
		if edition == ruleset.DnD2024 {
			want = 23
		}
		if starterCatalogCheckTotalMinimum(p, s, q, r, false) != want {
			t.Fatal("edition save gate")
		}
		q.Kind, q.Skill = check.SkillCheck, check.Stealth
		if starterCatalogCheckTotalMinimum(p, s, q, check.Result{Stat: check.DEX}, false) != 0 ||
			starterCatalogCheckTotalMinimum(p, s, q, r, true) != 0 {
			t.Fatal("wrong stat or initiative")
		}
	}
}

func TestInstinctivePounceAtomicWithRage(t *testing.T) {
	d := testBarbarianDocument(t, ruleset.DnD2024, 7)
	sheet, err := ProjectStarterSheet(d, 1)
	if err != nil {
		t.Fatal(err)
	}
	entry := findTestCatalogAbility(t, sheet, "barbarian-rage")
	if entry.PounceLimit != int(*sheet.EffectiveSpeed)/2 || entry.PounceLimit != 20 {
		t.Fatal("half effective speed", entry)
	}
	d, err = ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 1, d.ID, int(*sheet.EffectiveSpeed))
	if err != nil {
		t.Fatal(err)
	}
	before := d.Starter.Turn.MovementRemaining
	if _, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: entry.ID, PounceDistance: entry.PounceLimit + 1}, nil); err == nil {
		t.Fatal("excess pounce")
	}
	next, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: entry.ID, PounceDistance: entry.PounceLimit}, nil)
	if err != nil {
		t.Fatal(err)
	}
	last := next.Starter.RollHistory[len(next.Starter.RollHistory)-1].Free
	if last.ActionPhase != "feature_movement" || last.Result.Total != int64(entry.PounceLimit) ||
		next.Starter.Turn.MovementRemaining != before || next.Starter.Turn.BonusAvailable ||
		next.Starter.Remaining[entry.PoolID] != int64(entry.Remaining)-1 || starterRageActive(d.Starter) {
		t.Fatal("pounce and rage must share one bonus action", last)
	}
	if _, err := ApplyStarterCatalogAbility(next, StarterCatalogAbilityUse{ID: entry.ID, PounceDistance: 1}, nil); err == nil {
		t.Fatal("repeat pounce")
	}
	for _, tc := range []struct {
		edition ruleset.EditionID
		level   int
	}{{ruleset.DnD2014, 7}, {ruleset.DnD2024, 6}} {
		old := testBarbarianDocument(t, tc.edition, tc.level)
		if _, err := ApplyStarterCatalogAbility(old, StarterCatalogAbilityUse{ID: entry.ID, PounceDistance: 1}, nil); err == nil {
			t.Fatal("wrong edition or early pounce", tc)
		}
	}
}

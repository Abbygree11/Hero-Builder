package character

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestSkillFeatureChronology(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		profile := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
		o := origin.Result{Profile: profile}
		initial := []check.Skill{check.Athletics, check.Perception, check.Stealth}
		s := progression.Selection{Profile: profile, Steps: []progression.Step{
			{ClassID: "fighter"},
			{ClassID: "rogue", SkillGrants: []check.Skill{check.Acrobatics}, Expertise: []check.Skill{check.Acrobatics, check.Perception}},
		}}
		out, err := resolveStarterSkillFeatures(o, s, initial)
		if err != nil || out.MissingExpertise != 0 || out.MissingSkills != 0 || !slices.Contains(out.ClassSkills, check.Acrobatics) || len(out.Expertise) != 2 {
			t.Fatal("multiclass skill and expertise", out, err)
		}
		s.Steps[1].Expertise = []check.Skill{check.Acrobatics, check.Acrobatics}
		if _, err := resolveStarterSkillFeatures(o, s, initial); err == nil {
			t.Fatal("duplicate expertise")
		}
		s.Steps[1].Expertise = []check.Skill{check.Arcana, check.Perception}
		if _, err := resolveStarterSkillFeatures(o, s, initial); err == nil {
			t.Fatal("expertise without proficiency")
		}
		s.Steps[1].Expertise = nil
		out, err = resolveStarterSkillFeatures(o, s, initial)
		if err != nil || out.MissingExpertise != 2 {
			t.Fatal("missing choice diagnostics", out, err)
		}
		s.Steps[0].Expertise = []check.Skill{check.Athletics}
		if _, err := resolveStarterSkillFeatures(o, s, initial); err == nil {
			t.Fatal("fighter expertise not granted")
		}
	}
}

func TestReliableTalentByEditionAndProficiency(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: edition}, Classes: []magic.ClassLevel{{ClassID: "rogue", Level: 7}}}, Snapshot: Snapshot{Proficiency: 4}}
		q := check.Request{Kind: check.SkillCheck, Skill: check.Stealth}
		r := check.Result{Contributions: []check.Contribution{{ID: "proficiency", Value: 8}}}
		want := 10
		if edition == ruleset.DnD2014 {
			want = 0
		}
		if got := starterCatalogCheckMinimum(p, q, r, false); got != want {
			t.Fatal("edition gate", edition, got)
		}
		p.Progression.Classes[0].Level = 11
		if starterCatalogCheckMinimum(p, q, r, false) != 10 || starterCatalogCheckMinimum(p, q, r, true) != 0 {
			t.Fatal("eligible skill")
		}
		r.Contributions[0].Value = 2
		if starterCatalogCheckMinimum(p, q, r, false) != 0 {
			t.Fatal("half proficiency")
		}
		r.Contributions[0].Value = 4
		q.Kind = check.SavingThrow
		if starterCatalogCheckMinimum(p, q, r, false) != 0 {
			t.Fatal("saving throw")
		}
	}
}

func TestSkilledRepeatableTraining(t *testing.T) {
	profile := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2024, Version: ruleset.InitialVersion}
	o := origin.Result{Profile: profile}
	s := progression.Selection{Profile: profile, Steps: []progression.Step{
		{ClassID: "fighter"},
		{ClassID: "fighter", FeatID: "skilled", FeatTraining: []string{"skill:arcana", "tool:herbalism-kit", "tool:smiths-tools"}},
		{ClassID: "fighter", FeatID: "skilled", FeatTraining: []string{"skill:history", "skill:medicine", "tool:thieves-tools"}},
	}}
	out, err := resolveStarterSkillFeatures(o, s, []check.Skill{check.Athletics})
	if err != nil || len(out.FeatTools) != 3 || !slices.Contains(out.ClassSkills, check.Arcana) || !slices.Contains(out.ClassSkills, check.Medicine) {
		t.Fatal(out, err)
	}
	s.Steps[2].FeatTraining[1] = "skill:arcana"
	if _, err := resolveStarterSkillFeatures(o, s, nil); err == nil {
		t.Fatal("duplicate skill accepted")
	}
	s.Steps[2].FeatTraining[1] = "tool:unknown"
	if _, err := resolveStarterSkillFeatures(o, s, nil); err == nil {
		t.Fatal("unknown tool accepted")
	}
}

func TestOriginSkilledTraining(t *testing.T) {
	profile := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2024, Version: ruleset.InitialVersion}
	o := origin.Result{Profile: profile}
	s := progression.Selection{Profile: profile, Steps: []progression.Step{{ClassID: "fighter"}}}
	if _, err := resolveStarterSkillFeatures(o, s, nil, "skill:arcana"); err == nil {
		t.Fatal("origin feat not owned")
	}
	o.Entitlements = []origin.Entitlement{{SourceID: "human", Grant: origin.Grant{Kind: origin.Feat, Target: "skilled"}}}
	out, err := resolveStarterSkillFeatures(o, s, []check.Skill{check.Athletics}, "skill:arcana", "tool:herbalism-kit")
	if err != nil || out.MissingSkills != 1 || !slices.Contains(out.ClassSkills, check.Arcana) || len(out.FeatTools) != 1 {
		t.Fatal(out, err)
	}
	out, err = resolveStarterSkillFeatures(o, s, []check.Skill{check.Athletics}, "skill:arcana", "tool:herbalism-kit", "skill:history")
	if err != nil || out.MissingSkills != 0 || !slices.Contains(out.ClassSkills, check.History) {
		t.Fatal(out, err)
	}
	if _, err := resolveStarterSkillFeatures(o, s, []check.Skill{check.Athletics}, "skill:athletics"); err == nil {
		t.Fatal("duplicate initial skill")
	}
}

func TestFixedClassToolsByEntry(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		profile := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
		p := StarterChoicePreview{Starter: StarterSession{Preview: ProgressionPreview{
			Progression: progression.Result{Profile: profile, Classes: []magic.ClassLevel{{ClassID: "druid", Level: 1}, {ClassID: "rogue", Level: 1}}},
		}}}
		ids := starterTrainedTools(p)
		if len(ids) != 2 || ids[0].ID != "herbalism-kit" || ids[1].ID != "thieves-tools" {
			t.Fatal("initial druid, multiclass rogue", edition, ids)
		}
		p.Starter.Preview.Progression.Classes = []magic.ClassLevel{{ClassID: "fighter", Level: 1}, {ClassID: "druid", Level: 1}}
		if ids := starterTrainedTools(p); len(ids) != 0 {
			t.Fatal("multiclass druid does not grant a tool", edition, ids)
		}
	}
	profile := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2024, Version: ruleset.InitialVersion}
	o := origin.Result{Profile: profile, Entitlements: []origin.Entitlement{{SourceID: "human", Grant: origin.Grant{Kind: origin.Feat, Target: "skilled"}}}}
	s := progression.Selection{Profile: profile, Steps: []progression.Step{{ClassID: "druid"}}}
	if _, err := resolveStarterSkillFeatures(o, s, nil, "tool:herbalism-kit"); err == nil {
		t.Fatal("Skilled must not repeat initial class tool")
	}
}

func TestChosenClassToolsByEditionAndLevel(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		profile := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
		o := origin.Result{Profile: profile}
		s := progression.Selection{Profile: profile, Steps: []progression.Step{{ClassID: "bard", ToolGrants: []string{"lute", "flute", "drum"}}}}
		out, err := resolveStarterSkillFeatures(o, s, nil)
		if err != nil || out.MissingTools != 0 || len(out.ClassTools) != 3 {
			t.Fatal(edition, out, err)
		}
		s.Steps[0].ToolGrants = []string{"lute", "lute"}
		if _, err := resolveStarterSkillFeatures(o, s, nil); err == nil {
			t.Fatal("duplicate tool accepted")
		}
		s.Steps[0].ToolGrants = []string{"smiths-tools"}
		if _, err := resolveStarterSkillFeatures(o, s, nil); err == nil {
			t.Fatal("artisan tool accepted for bard")
		}
		s.Steps[0].ToolGrants = nil
		out, err = resolveStarterSkillFeatures(o, s, nil)
		if err != nil || out.MissingTools != 3 {
			t.Fatal("missing tool diagnostics", out, err)
		}
		s.Steps = []progression.Step{{ClassID: "monk", ToolGrants: []string{"smiths-tools"}}, {ClassID: "bard", ToolGrants: []string{"lute"}}}
		out, err = resolveStarterSkillFeatures(o, s, nil)
		if err != nil || out.MissingTools != 0 || len(out.ClassTools) != 2 || out.ClassTools[0].ClassID != "monk" {
			t.Fatal("class tool chronology", out, err)
		}
		s.Steps = []progression.Step{{ClassID: "fighter"}, {ClassID: "monk", ToolGrants: []string{"lute"}}}
		if _, err := resolveStarterSkillFeatures(o, s, nil); err == nil {
			t.Fatal("multiclass monk tool accepted")
		}
		s.Steps = []progression.Step{{ClassID: "bard", ToolGrants: []string{"lute", "flute", "drum"}}, {ClassID: "bard", ToolGrants: []string{"horn"}}}
		if _, err := resolveStarterSkillFeatures(o, s, nil); err == nil {
			t.Fatal("later bard tool accepted")
		}
	}
}

func TestLegacyRogueToolExpertise(t *testing.T) {
	profile := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2014, Version: ruleset.InitialVersion}
	o := origin.Result{Profile: profile}
	s := progression.Selection{Profile: profile, Steps: []progression.Step{{ClassID: "rogue", Expertise: []check.Skill{check.Stealth}, ToolExpertise: []string{"thieves-tools"}}}}
	out, err := resolveStarterSkillFeatures(o, s, []check.Skill{check.Stealth, check.Acrobatics})
	if err != nil || out.MissingExpertise != 0 || !slices.Contains(out.ExpertTools, "thieves-tools") {
		t.Fatal(out, err)
	}
	s.Steps[0].Expertise = append(s.Steps[0].Expertise, check.Acrobatics)
	if _, err := resolveStarterSkillFeatures(o, s, []check.Skill{check.Stealth, check.Acrobatics}); err == nil {
		t.Fatal("tool expertise must share the same count")
	}
	s.Steps[0].Expertise = []check.Skill{check.Stealth}
	s.Steps[0].ToolExpertise = []string{"lute"}
	if _, err := resolveStarterSkillFeatures(o, s, []check.Skill{check.Stealth}); err == nil {
		t.Fatal("wrong tool accepted")
	}
	s.Steps[0].ToolExpertise = []string{"thieves-tools"}
	s.Profile.Edition = ruleset.DnD2024
	if _, err := resolveStarterSkillFeatures(o, s, []check.Skill{check.Stealth}); err == nil {
		t.Fatal("2024 tool expertise accepted")
	}
}

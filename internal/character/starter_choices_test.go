package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterChoicesIntegrateSkillsAndSpells(t *testing.T) {
	in, d, s := starterSessionFixture(t, ruleset.DnD2024)
	in.Checks = append(in.Checks, check.Request{Kind: check.SkillCheck, Skill: check.Athletics})
	choices := StarterChoices{Skills: []check.Skill{check.Athletics, check.Perception}, Wizard: &magic.WizardChoices{CatalogID: "srd-spells", Version: "v1", Cantrips: []string{"fire-bolt"}, Book: []magic.LearnedWizardSpell{{SpellID: "shield", ClassLevel: 1}}, Prepared: []string{"shield"}}}
	r, err := PreviewStarterChoices(in, d, s, choices)
	if err != nil {
		t.Fatal(err)
	}
	base, err := InitialStarterSession(in, d, s)
	if err != nil {
		t.Fatal(err)
	}
	if r.MissingSkills != 0 || len(r.Spells) != 2 || len(r.Wizard.Missing) != 3 || r.Starter.Preview.Snapshot.Checks[2].Total != base.Preview.Snapshot.Checks[2].Total+3 || !reflect.DeepEqual(r.Starter.Session, base.Session) {
		t.Fatal(r)
	}
	again, err := PreviewStarterChoices(in, d, s, choices)
	if err != nil || !reflect.DeepEqual(r, again) || in.Checks[2].Rank != check.None {
		t.Fatal("nonrepeatable preview", err)
	}
	choices.Wizard.Prepared = nil
	changed, err := PreviewStarterChoices(in, d, s, choices)
	if err != nil || len(changed.Spells) != 1 || len(r.Spells) != 2 {
		t.Fatal(changed, err)
	}
	choices.Skills = []check.Skill{check.Arcana}
	if _, err := PreviewStarterChoices(in, d, s, choices); err == nil {
		t.Fatal("multiclass skills granted")
	}
}

func TestStarterChoicesMissingAndUnexpected(t *testing.T) {
	in, d, s := starterSessionFixture(t, ruleset.DnD2024)
	r, err := PreviewStarterChoices(in, d, s, StarterChoices{})
	if err != nil || r.MissingSkills != 2 || r.Wizard == nil || len(r.Wizard.Missing) != 3 {
		t.Fatal(r, err)
	}
	s.Steps = s.Steps[:1]
	if _, err := PreviewStarterChoices(in, d, s, StarterChoices{Wizard: &magic.WizardChoices{}}); err == nil {
		t.Fatal("wizard choices without wizard")
	}
	r, err = PreviewStarterChoices(in, d, s, StarterChoices{})
	if err != nil || r.Wizard != nil || len(r.Spells) != 0 {
		t.Fatal(r, err)
	}
}

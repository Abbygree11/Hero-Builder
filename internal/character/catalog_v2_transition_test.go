package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestSavedWizardCatalogCannotChangeAfterAcquisition(t *testing.T) {
	s := savedTransitionFixture(t, ruleset.DnD2024)
	mode := health.ClampCurrent
	policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode}}
	if _, err := AdvanceSavedStarterBuild(s, BuilderLevel{ClassID: "wizard", HPMode: health.Fixed}, WizardLevelAdditions{CatalogVersion: "v2"}, policies); err == nil {
		t.Fatal("catalog change accepted")
	}
	d := s.Draft
	d.Progression.Steps = d.Progression.Steps[:4]
	d.Choices.Wizard = nil
	p, err := PreviewBuilderDraft(d)
	if err != nil {
		t.Fatal(err)
	}
	s, err = CaptureStarterBuild(d, p.Starter.Session, Conditions{Status: health.ActiveLife})
	if err != nil {
		t.Fatal(err)
	}
	s.Remaining[progression.SecondWindPoolID] = 0
	policies.NewRemaining = map[string]int64{"hit-dice:wizard": 1, "magic:slot:1": 0}
	r, err := AdvanceSavedStarterBuild(s, BuilderLevel{ClassID: "wizard", HPMode: health.Fixed}, WizardLevelAdditions{CatalogVersion: "v2", Cantrips: []string{"mage-hand"}, Book: []string{"magic-missile"}}, policies)
	if err != nil || r.Draft.Choices.Wizard == nil || r.Draft.Choices.Wizard.Version != "v2" || r.Draft.Choices.Wizard.Book[0].ClassLevel != 1 || r.Remaining["magic:slot:1"] != 0 || r.Remaining[progression.SecondWindPoolID] != 0 {
		t.Fatal(r, err)
	}
}

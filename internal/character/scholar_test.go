package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestScholarAcquiredWithActualWizardLevel(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2024)
	d.Progression.Steps = append(d.Progression.Steps, BuilderLevel{ClassID: "wizard", HPMode: health.Fixed})
	before, err := PreviewBuilderDraft(d)
	if err != nil || !before.Starter.Preview.Progression.MissingScholar {
		t.Fatal(before, err)
	}
	d.Progression.Steps[5].Scholar = check.Religion
	after, err := PreviewBuilderDraft(d)
	if err != nil || after.Starter.Preview.Progression.MissingScholar || after.Starter.Preview.Progression.Scholar != check.Religion {
		t.Fatal(after, err)
	}
	// Religion is index 20 in the builder's fixed checks, from acolyte.
	if after.Starter.Preview.Snapshot.Checks[20].Total != before.Starter.Preview.Snapshot.Checks[20].Total+3 {
		t.Fatal("expertise not projected")
	}
	b, err := EncodeBuilderDraft(d)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeBuilderDraft(b)
	if err != nil || !reflect.DeepEqual(d, decoded) {
		t.Fatal(decoded, err)
	}
	for _, skill := range []check.Skill{check.Insight, check.Athletics, check.Arcana} {
		d.Progression.Steps[5].Scholar = skill
		if _, err := PreviewBuilderDraft(d); err == nil {
			t.Fatal("invalid or untrained scholar skill accepted", skill)
		}
	}
	d.Progression.Steps[5].Scholar = ""
	d.Progression.Steps[4].Scholar = check.Religion
	if _, err := PreviewBuilderDraft(d); err == nil {
		t.Fatal("scholar acquired at wizard level one")
	}
	d = builderDraftFixture(t, ruleset.DnD2014)
	d.Progression.Steps = append(d.Progression.Steps, BuilderLevel{ClassID: "wizard", HPMode: health.Fixed, SubclassID: "evocation", Scholar: check.Religion})
	if _, err := PreviewBuilderDraft(d); err == nil {
		t.Fatal("2024 scholar in 2014")
	}
}

func TestScholarSavedLevelUpPreservesBalances(t *testing.T) {
	s := savedTransitionFixture(t, ruleset.DnD2024)
	s.Remaining["magic:slot:1"] = 0
	mode := health.ClampCurrent
	policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{"hit-dice:wizard": resource.PreserveSpent, "magic:slot:1": resource.PreserveRemaining}}}
	step := BuilderLevel{ClassID: "wizard", HPMode: health.Fixed, Scholar: check.Religion}
	r, err := AdvanceSavedStarterBuild(s, step, WizardLevelAdditions{}, policies)
	if err != nil || r.CurrentHP != s.CurrentHP || r.Temporary != s.Temporary || r.Remaining["magic:slot:1"] != 0 || r.Draft.Progression.Steps[5].Scholar != check.Religion {
		t.Fatal(r, err)
	}
	v, err := RestoreStarterBuild(r)
	if err != nil || v.Preview.Starter.Preview.Progression.Scholar != check.Religion {
		t.Fatal(v, err)
	}
	step.Scholar = check.Arcana
	if r, err := AdvanceSavedStarterBuild(s, step, WizardLevelAdditions{}, policies); err == nil || !reflect.DeepEqual(r, SavedStarterBuild{}) {
		t.Fatal("untrained scholar accepted on level-up", r, err)
	}
}

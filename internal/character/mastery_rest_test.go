package character

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestSavedMasteryRestAndSubsequentAcquisition(t *testing.T) {
	s := preparationFixture(t, ruleset.DnD2024)
	s.Draft.Progression.Steps = s.Draft.Progression.Steps[:3]
	s.Draft.Choices.Wizard = nil
	s.Draft.Progression.Steps[0].WeaponMastery = []string{"dagger", "greatsword", "longbow"}
	p, err := PreviewBuilderDraft(s.Draft)
	if err != nil {
		t.Fatal(err)
	}
	session := copySession(p.Starter.Session)
	session.HP.Current -= 3
	session.Resources[0].Pool.State.Remaining = 0
	s, err = CaptureStarterBuild(s.Draft, session, Conditions{Status: health.ActiveLife})
	if err != nil {
		t.Fatal(err)
	}
	ordinary, err := CompleteSavedStarterRest(s, ConfirmedStarterRest{Event: resource.LongRest})
	if err != nil {
		t.Fatal(err)
	}
	r, err := CompleteSavedStarterRest(s, ConfirmedStarterRest{Event: resource.LongRest, Mastery: &WeaponMasteryReplacement{From: "dagger", To: "mace"}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Build.Draft.Progression.Steps, s.Draft.Progression.Steps) || len(s.Draft.Progression.MasteryChanges) != 0 || !reflect.DeepEqual(r.Build.Remaining, ordinary.Build.Remaining) || r.Build.CurrentHP != ordinary.Build.CurrentHP {
		t.Fatal("rest or history changed unexpectedly", r)
	}
	v, err := RestoreStarterBuild(r.Build)
	if err != nil || !v.Preview.Starter.Preview.Progression.WeaponMastery.Has("mace") || v.Preview.Starter.Preview.Progression.WeaponMastery.Has("dagger") {
		t.Fatal(v, err)
	}
	mode := health.ClampCurrent
	r.Build.Remaining[progression.SecondWindPoolID] = 0
	policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{"hit-dice:fighter": resource.PreserveSpent, progression.SecondWindPoolID: resource.PreserveRemaining}}}
	step := BuilderLevel{ClassID: "fighter", HPMode: health.Fixed, ASI: []BuilderIncrease{{Stat: effect.STR, Amount: 2}}, WeaponMastery: []string{"dagger"}}
	next, err := AdvanceSavedStarterBuild(r.Build, step, WizardLevelAdditions{}, policies)
	if err != nil || next.Remaining[progression.SecondWindPoolID] != 0 || !reflect.DeepEqual(next.Draft.Progression.MasteryChanges, r.Build.Draft.Progression.MasteryChanges) {
		t.Fatal(next, err)
	}
	b, err := EncodeSavedStarterBuild(next)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeSavedStarterBuild(b)
	if err != nil || !reflect.DeepEqual(next, decoded) {
		t.Fatal(decoded, err)
	}
	v, err = RestoreStarterBuild(decoded)
	if err != nil || !v.Preview.Starter.Preview.Progression.WeaponMastery.Has("dagger") || !v.Preview.Starter.Preview.Progression.WeaponMastery.Has("mace") {
		t.Fatal(v, err)
	}
}

func TestSavedMasteryRestAtomicWithPreparation(t *testing.T) {
	s := preparationFixture(t, ruleset.DnD2024)
	s.Draft.Progression.Steps[0].WeaponMastery = []string{"dagger", "greatsword", "longbow"}
	s.Draft.Progression.Steps[3].WeaponMastery = []string{"trident"}
	before, err := EncodeSavedStarterBuild(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, req := range []ConfirmedStarterRest{
		{Event: resource.ShortRest, Mastery: &WeaponMasteryReplacement{From: "dagger", To: "mace"}},
		{Event: resource.LongRest, Mastery: &WeaponMasteryReplacement{From: "dagger", To: "longbow"}},
		{Event: resource.LongRest, Mastery: &WeaponMasteryReplacement{From: "dagger", To: "unknown"}},
		{Event: resource.LongRest, Mastery: &WeaponMasteryReplacement{From: "mace", To: "sling"}},
		{Event: resource.LongRest, Mastery: &WeaponMasteryReplacement{From: "dagger", To: "mace"}, Allocation: map[string]int64{"unknown": 1}},
		{Event: resource.LongRest, Mastery: &WeaponMasteryReplacement{From: "dagger", To: "mace"}, Preparation: &magic.WizardPreparation{Prepared: []string{"unknown"}}},
	} {
		r, err := CompleteSavedStarterRest(s, req)
		if err == nil || !reflect.DeepEqual(r, SavedStarterRestResult{}) {
			t.Fatal("invalid rest accepted", r, err)
		}
		after, err := EncodeSavedStarterBuild(s)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("failed rest changed source", err)
		}
	}
	r, err := CompleteSavedStarterRest(s, ConfirmedStarterRest{
		Event: resource.LongRest, Mastery: &WeaponMasteryReplacement{From: "dagger", To: "mace"},
		Preparation: &magic.WizardPreparation{Prepared: []string{"burning-hands", "thunderwave", "magic-missile", "detect-magic"}},
	})
	if err != nil || r.Build.Draft.Choices.Wizard.Prepared[0] != "burning-hands" || len(r.Build.Draft.Progression.MasteryChanges) != 1 {
		t.Fatal(r, err)
	}
	old := savedTransitionFixture(t, ruleset.DnD2014)
	if _, err := CompleteSavedStarterRest(old, ConfirmedStarterRest{Event: resource.LongRest, Mastery: &WeaponMasteryReplacement{From: "dagger", To: "mace"}}); err == nil {
		t.Fatal("2014 rest allowed mastery change")
	}
}

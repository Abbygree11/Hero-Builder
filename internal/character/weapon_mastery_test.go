package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestSavedWeaponMasteryHistoryAndBalances(t *testing.T) {
	s := savedTransitionFixture(t, ruleset.DnD2024)
	s.Draft.Progression.Steps[0].WeaponMastery = []string{"dagger", "greatsword", "longbow"}
	s.Draft.Progression.Steps[3].WeaponMastery = []string{"trident"}
	s.Remaining["magic:slot:1"] = 0
	mode := health.ClampCurrent
	policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{"hit-dice:fighter": resource.PreserveSpent}}}
	step := BuilderLevel{ClassID: "fighter", HPMode: health.Fixed}
	r, err := AdvanceSavedStarterBuild(s, step, WizardLevelAdditions{}, policies)
	if err != nil || r.CurrentHP != s.CurrentHP || r.Temporary != s.Temporary || r.Remaining["magic:slot:1"] != 0 {
		t.Fatal(r, err)
	}
	b, err := EncodeSavedStarterBuild(r)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeSavedStarterBuild(b)
	if err != nil || !reflect.DeepEqual(r, decoded) {
		t.Fatal(decoded, err)
	}
	view, err := RestoreStarterBuild(decoded)
	if err != nil || view.Preview.Starter.Preview.Progression.WeaponMastery.Limit != 4 || !reflect.DeepEqual(view.Preview.Starter.Preview.Progression.WeaponMastery.Weapons, []string{"dagger", "greatsword", "longbow", "trident"}) {
		t.Fatal(view, err)
	}
	m, err := view.Preview.Starter.Preview.Progression.ActiveWeaponMastery("trident")
	if err != nil || m != weapon.Topple {
		t.Fatal(m, err)
	}
	step.WeaponMastery = []string{"mace"}
	if r, err := AdvanceSavedStarterBuild(s, step, WizardLevelAdditions{}, policies); err == nil || !reflect.DeepEqual(r, SavedStarterBuild{}) {
		t.Fatal("mastery at wrong fighter level", r, err)
	}
}

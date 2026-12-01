package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestDefenseUsesWornArmorOnly(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		in, d, s := starterSessionFixture(t, edition)
		item, err := inventory.NewCustom("armor", inventory.Details{Name: "Chain Mail", Kind: inventory.Armor, Armor: &inventory.ArmorSpec{Category: inventory.HeavyArmor, Formula: armor.Formula{Base: 16}}}, 1)
		if err != nil {
			t.Fatal(err)
		}
		in.Items = append(in.Items, item)
		s.Steps[0].FightingStyle = "defense"
		unarmored, err := PreviewProgression(in, d, s)
		if err != nil || unarmored.Snapshot.AC.AC != 13 {
			t.Fatal(unarmored, err)
		}
		in.Equipment.ArmorID = "armor"
		in.SelectedAC = "equipment:armor"
		armored, err := PreviewProgression(in, d, s)
		if err != nil || armored.Snapshot.AC.AC != 17 || len(in.ACBonuses) != 0 {
			t.Fatal(armored, err)
		}
		again, err := PreviewProgression(in, d, s)
		if err != nil || !reflect.DeepEqual(armored, again) {
			t.Fatal("defense accumulated", again, err)
		}
		s.Steps[0].FightingStyle = "archery"
		other, err := PreviewProgression(in, d, s)
		if err != nil || other.Snapshot.AC.AC != 16 {
			t.Fatal(other, err)
		}
	}
}

func TestFightingStyleSavedAdvancement(t *testing.T) {
	s := savedTransitionFixture(t, ruleset.DnD2024)
	s.Draft.Progression.Steps[0].FightingStyle = "defense"
	s.Remaining["magic:slot:1"] = 0
	mode := health.ClampCurrent
	policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{"hit-dice:fighter": resource.PreserveSpent}}}
	step := BuilderLevel{ClassID: "fighter", HPMode: health.Fixed, ReplaceFightingStyle: "archery"}
	r, err := AdvanceSavedStarterBuild(s, step, WizardLevelAdditions{}, policies)
	if err != nil {
		t.Fatal(r, err)
	}
	if r.CurrentHP != s.CurrentHP || r.Temporary != s.Temporary || r.Remaining["magic:slot:1"] != 0 || r.Draft.Progression.Steps[0].FightingStyle != "defense" || r.Draft.Progression.Steps[5].ReplaceFightingStyle != "archery" {
		t.Fatal(r)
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
	if err != nil || view.Preview.Starter.Preview.Progression.FightingStyles.Primary != "archery" {
		t.Fatal(view, err)
	}
}

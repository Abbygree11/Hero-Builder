package progression

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestClassTrainingByEditionAndEntry(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ruleset.Ref{Edition: edition}
		r := Result{Profile: p, Classes: []magic.ClassLevel{{ClassID: "wizard", Level: 1}, {ClassID: "fighter", Level: 1}}}
		fighter := []TrainingGrant{
			{ClassID: "fighter", Kind: WeaponGroup, Target: "martial"},
			{ClassID: "fighter", Kind: ArmorTraining, Target: "light"},
			{ClassID: "fighter", Kind: ArmorTraining, Target: "medium"},
			{ClassID: "fighter", Kind: ArmorTraining, Target: "shield"},
		}
		want := []TrainingGrant{{ClassID: "wizard", Kind: WeaponGroup, Target: "simple"}}
		if edition == ruleset.DnD2014 {
			want = nil
			for _, id := range []string{"dagger", "dart", "sling", "quarterstaff", "light-crossbow"} {
				want = append(want, TrainingGrant{ClassID: "wizard", Kind: SpecificWeapon, Target: id})
			}
			fighter = append([]TrainingGrant{{ClassID: "fighter", Kind: WeaponGroup, Target: "simple"}}, fighter...)
		}
		want = append(want, fighter...)
		got := classTraining(r)
		if !reflect.DeepEqual(got, want) {
			t.Fatal(got, want)
		}
		got[0].Target = "unknown"
		if !reflect.DeepEqual(classTraining(r), want) {
			t.Fatal("shared mutable catalog")
		}
		r.Classes[0], r.Classes[1] = r.Classes[1], r.Classes[0]
		got = classTraining(r)
		if len(got) != 6 || got[0].Target != "simple" || got[5].Target != "heavy" {
			t.Fatal("initial fighter or multiclass wizard", got)
		}
	}
}

func TestScholarChoiceTiming(t *testing.T) {
	// The profile must be the exact registered profile; the character tests
	// exercise valid choices against the real origin and level history.
	for _, skill := range []check.Skill{check.Insight, check.Athletics, check.Religion} {
		if err := validateScholar(ruleset.Ref{}, "wizard", 2, skill); err == nil {
			t.Fatal("unknown profile accepted")
		}
	}
}

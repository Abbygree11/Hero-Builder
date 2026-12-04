package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestTacticalMindSpendsOnlyOnSuccess(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeStarterDocument(t, edition)
		d.Draft.Progression.Steps = append(d.Draft.Progression.Steps, BuilderLevel{ClassID: "fighter", HPMode: health.Fixed})
		d, err := InitializeStarterDocument(d)
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.AbilityCheck, ID: "str", Faces: &roll.Faces{D20: []int{3}}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		prev := d.Starter.RollHistory[len(d.Starter.RollHistory)-1]
		dc := int(prev.Free.Result.Total) + 5
		for _, face := range []int{1, 5} {
			next, err := ApplyStarterTacticalMind(d, StarterTacticalMindUse{Sequence: prev.Sequence, DC: dc, Face: &face}, nil)
			if edition == ruleset.DnD2014 {
				if err == nil {
					t.Fatal("legacy Tactical Mind accepted")
				}
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			spent := int64(0)
			if face == 5 {
				spent = 1
			}
			if next.Starter.Remaining[progression.SecondWindPoolID] != d.Starter.Remaining[progression.SecondWindPoolID]-spent || next.Starter.CurrentHP != d.Starter.CurrentHP || next.Starter.RollHistory[len(next.Starter.RollHistory)-1].Free.Result.Total != prev.Free.Result.Total+int64(face) {
				t.Fatal("incorrect Tactical Mind transaction")
			}
			if _, err := ApplyStarterTacticalMind(next, StarterTacticalMindUse{Sequence: prev.Sequence + 1, DC: dc, Face: &face}, nil); err == nil {
				t.Fatal("duplicate Tactical Mind accepted")
			}
			b, err := EncodeDocument(next)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := DecodeDocument(b); err != nil {
				t.Fatal(err)
			}
		}
	}
}

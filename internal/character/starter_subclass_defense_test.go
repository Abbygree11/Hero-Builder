package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestChampionSurvivorAndPreserveLife(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: edition}, Classes: []magic.ClassLevel{{ClassID: "fighter", SubclassID: "champion", Level: 18}}}}
		p.Snapshot.Abilities.Scores.CON = 16
		if starterChampionRallyAmount(p, 50, 100) != 8 || starterChampionRallyAmount(p, 51, 100) != 0 || starterChampionRallyAmount(p, 0, 100) != 0 {
			t.Fatal("rally threshold")
		}
		if starterChampionDefyDeath(p) != (edition == ruleset.DnD2024) {
			t.Fatal("Defy Death edition")
		}
		if starterDeathSaveEffectiveNatural(18, true) != 20 || starterDeathSaveEffectiveNatural(17, true) != 17 || starterDeathSaveEffectiveNatural(18, false) != 18 {
			t.Fatal("effective natural without changing original")
		}
		p.Progression.Classes[0].Level = 17
		if starterChampionRallyAmount(p, 50, 100) != 0 || starterChampionDefyDeath(p) {
			t.Fatal("premature feature")
		}
	}
	for _, tc := range []struct {
		self, other int
		ok          bool
	}{{20, 10, true}, {21, 0, false}, {0, 30, true}, {0, 31, false}, {0, 0, false}} {
		if err := starterPreserveLifeAllocation(30, 100, 30, tc.self, tc.other); (err == nil) != tc.ok {
			t.Fatal(tc, err)
		}
	}
}

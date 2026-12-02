package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func starterChampionRallyAmount(p ProgressionPreview, current, maximum int64) int64 {
	if !starterCatalogSubclass(p, "fighter", "champion", 18) || current <= 0 || current > maximum/2 {
		return 0
	}
	con, err := ability.Modifier(p.Snapshot.Abilities.Scores.CON)
	if err != nil {
		return 0
	}
	return min(maximum-current, int64(max(0, 5+con)))
}

func applyStarterChampionRally(d Document) (Document, error) {
	v, err := ProjectStarterDocument(d)
	if err != nil {
		return Document{}, err
	}
	p := v.Build.Preview.Starter
	amount := starterChampionRallyAmount(p.Preview, p.Session.HP.Current, p.Session.HP.Maximum)
	if amount == 0 {
		return d, nil
	}
	return ApplyStarterLife(d, StarterLifeChange{Healing: &amount})
}

func starterChampionDefyDeath(p ProgressionPreview) bool {
	return p.Progression.Profile.Edition == ruleset.DnD2024 && starterCatalogSubclass(p, "fighter", "champion", 18)
}

func starterDeathSaveEffectiveNatural(natural int, defyDeath bool) int {
	if defyDeath && natural >= 18 {
		return 20
	}
	return natural
}

func starterPreserveLifeAllocation(current, maximum int64, limit, self, other int) error {
	if limit < 1 || limit > 100 || self < 0 || other < 0 || self > limit || other > limit-self || self+other == 0 {
		return fmt.Errorf("invalid Preserve Life allocation")
	}
	if self > 0 && int64(self) > max(0, maximum/2-current) {
		return fmt.Errorf("Preserve Life cannot heal above half maximum HP")
	}
	return nil
}

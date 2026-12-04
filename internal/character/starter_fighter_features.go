package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// The same creature, previous miss, and next-turn deadline are external
// facts. The explicit context is accepted only from an acquired feature.
func starterStudiedAttacksAcquired(p ProgressionPreview) bool {
	return p.Progression.Profile.Edition == ruleset.DnD2024 && starterClassLevels(p)["fighter"] >= 13
}

func starterUnarmedCriticalThreshold(p ProgressionPreview, unarmed bool) int {
	if unarmed && p.Progression.Profile.Edition == ruleset.DnD2024 {
		if starterCatalogSubclass(p, "fighter", "champion", 15) {
			return 18
		}
		if starterCatalogSubclass(p, "fighter", "champion", 3) {
			return 19
		}
	}
	return 20
}

func starterRemarkableAthleteModern(p ProgressionPreview) bool {
	return p.Progression.Profile.Edition == ruleset.DnD2024 && starterCatalogSubclass(p, "fighter", "champion", 3)
}

func validStarterChampionCriticalPending(s *StarterState) bool {
	if s.ChampionCriticalPending < 1 {
		return false
	}
	for i := len(s.RollHistory) - 1; i >= 0; i-- {
		e := s.RollHistory[i]
		if e.Weapon != nil || e.Free != nil && e.Free.ActionPhase == "attack" {
			return e.Sequence == s.ChampionCriticalPending && (e.Weapon != nil && e.Weapon.Outcome.Kind == inventory.AttackCritical || e.Free != nil && e.Free.ActionOutcome == "critical")
		}
	}
	return false
}

func starterChampionCriticalMoveLimit(d Document, v StarterDocumentView) int {
	if !starterRemarkableAthleteModern(v.Build.Preview.Starter.Preview) || !validStarterChampionCriticalPending(d.Starter) {
		return 0
	}
	return starterHalfSpeedMovement(d, v)
}

type StarterChampionCriticalMove struct {
	Sequence int64
	Distance int
}

func ApplyStarterChampionCriticalMove(d Document, c StarterChampionCriticalMove) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	if c.Sequence < 1 || c.Sequence != s.ChampionCriticalPending || c.Distance < 1 || c.Distance > starterChampionCriticalMoveLimit(next, v) {
		return Document{}, fmt.Errorf("Champion critical movement unavailable or exceeds half speed")
	}
	s.ChampionCriticalPending = 0
	q := roll.Request{Terms: []roll.Term{{ID: "feature-movement", Name: "Remarkable Athlete", Flat: int64(c.Distance)}}}
	if _, err := starterActionRoll(s, "Remarkable Athlete", "feature_movement", "", q, []int{}, nil); err != nil {
		return Document{}, err
	}
	s.RollHistory[len(s.RollHistory)-1].Free.CatalogAbilityID = "fighter-remarkable-athlete"
	return validatedStarterCandidate(next)
}

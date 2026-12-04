package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Returns a minimum balance, not an additional grant. A higher existing
// balance is left alone and the canonical pool capacity remains authoritative.
func starterInitiativeMinimum(profile ruleset.Ref, classID string, level int, remaining int64, metabolism bool) int64 {
	modern := profile.Edition == ruleset.DnD2024
	switch classID {
	case "bard":
		if modern && level >= 18 {
			return 2
		}
		if !modern && level >= 20 && remaining == 0 {
			return 1
		}
	case "druid":
		if modern && level >= 20 && remaining == 0 {
			return 1
		}
	case "monk":
		if modern && level >= 15 && !metabolism || !modern && level >= 20 && remaining == 0 {
			return 4
		}
	}
	return 0
}

func applyStarterInitiativeRecovery(d Document, c StarterCheckRoll, rng roll.RNG) (Document, error) {
	v, err := ProjectStarterDocument(d)
	if err != nil {
		return Document{}, err
	}
	s := d.Starter
	p := v.Build.Preview.Starter
	levels := starterClassLevels(p.Preview)
	modern := d.Profile.Edition == ruleset.DnD2024
	monkPool := "class:monk:ki"
	if modern {
		monkPool = "class:monk:focus"
	}
	capacity := map[string]int64{}
	for _, row := range p.Session.Resources {
		capacity[row.Pool.Definition.ID] = row.Pool.State.Capacity
	}
	for classID, pool := range map[string]string{"bard": "class:bard:bardic-inspiration", "monk": monkPool, "druid": starterWildShapePool} {
		if cap, ok := capacity[pool]; ok {
			s.Remaining[pool] = min(cap, max(s.Remaining[pool], starterInitiativeMinimum(d.Profile, classID, levels[classID], s.Remaining[pool], c.UseUncannyMetabolism)))
		}
	}
	if cap, ok := capacity[progression.BoonFatePoolID]; ok {
		s.Remaining[progression.BoonFatePoolID] = cap
	}
	if c.UsePersistentRage {
		if err := starterRecoverPersistentRage(d.Profile, levels["barbarian"], s, capacity); err != nil {
			return Document{}, err
		}
	}
	if !c.UseUncannyMetabolism {
		return validatedStarterCandidate(d)
	}
	const pool = "class:monk:uncanny-metabolism"
	level := levels["monk"]
	if !modern || level < 2 || s.Remaining[pool] < 1 || capacity[monkPool] == 0 {
		return Document{}, fmt.Errorf("Uncanny Metabolism unavailable")
	}
	q := roll.Request{Terms: []roll.Term{{ID: "feature-healing", Name: "Uncanny Metabolism", Flat: int64(level), Dice: &dice.Pool{Count: 1, Sides: starterMartialArtsDie(true, level)}}}}
	result, err := starterActionRoll(s, "Uncanny Metabolism", "healing", "", q, c.MetabolismFaces, rng)
	if err != nil {
		return Document{}, err
	}
	s.RollHistory[len(s.RollHistory)-1].Free.CatalogAbilityID = "monk-uncanny-metabolism"
	s.Remaining[pool]--
	s.Remaining[monkPool] = capacity[monkPool]
	amount := result.Total
	return ApplyStarterLife(d, StarterLifeChange{Healing: &amount})
}

// The separate once-per-long-rest entitlement refills the canonical Rage
// pool, never adds uses above capacity or starts a Rage effect.
func starterRecoverPersistentRage(profile ruleset.Ref, level int, s *StarterState, capacity map[string]int64) error {
	const feature = "class:barbarian:persistent-rage"
	const rage = "class:barbarian:rage"
	if profile.Edition != ruleset.DnD2024 || level < 15 || capacity[feature] != 1 || s.Remaining[feature] != 1 || capacity[rage] <= 0 {
		return fmt.Errorf("Persistent Rage unavailable")
	}
	s.Remaining[feature] = 0
	s.Remaining[rage] = capacity[rage]
	return nil
}

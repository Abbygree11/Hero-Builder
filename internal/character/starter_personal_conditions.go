package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func validStarterPersonalCondition(id string) bool {
	switch id {
	case "blinded", "charmed", "deafened", "frightened", "grappled", "invisible", "paralyzed", "petrified", "poisoned", "prone", "restrained", "stunned", "unconscious":
		return true
	default:
		return false
	}
}

func validateStarterPersonalConditions(ids []string) error {
	for i, id := range ids {
		if !validStarterPersonalCondition(id) || i > 0 && ids[i-1] >= id {
			return fmt.Errorf("invalid personal conditions")
		}
	}
	return nil
}

type StarterPersonalConditionChange struct {
	ID      string
	Enabled bool
}

func SetStarterPersonalCondition(d Document, c StarterPersonalConditionChange) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	i, found := slices.BinarySearch(s.PersonalConditions, c.ID)
	if !validStarterPersonalCondition(c.ID) || c.Enabled == found || s.Conditions.Status == health.TerminalLife {
		return Document{}, fmt.Errorf("invalid personal condition change")
	}
	if c.Enabled {
		v, err := ProjectStarterDocument(next)
		if err != nil {
			return Document{}, err
		}
		if starterConditionImmune(s, c.ID) || starterCatalogConditionImmune(v.Build.Preview.Starter.Preview, s, c.ID) {
			return Document{}, fmt.Errorf("character is immune to condition")
		}
		s.PersonalConditions = slices.Insert(s.PersonalConditions, i, c.ID)
		if c.ID == "unconscious" {
			addStarterProne(s)
		}
	} else {
		s.PersonalConditions = slices.Delete(s.PersonalConditions, i, i+1)
		if starterHasLifecycleTrigger(s, lifecycle.ConditionEnded, c.ID) {
			if err := advanceStarterEffect(s, lifecycle.ConditionEnded, c.ID, 0); err != nil {
				return Document{}, err
			}
		}
	}
	reconcileStarterWildShape(s)
	if err := reconcileStarterConcentration(s); err != nil {
		return Document{}, err
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

func starterConditionCheckDisadvantage(s *StarterState, q check.Request) bool {
	if q.Kind == check.SavingThrow {
		return q.Stat == check.DEX && slices.Contains(s.PersonalConditions, "restrained")
	}
	return starterHasCondition(s, "poisoned")
}

func starterConditionAttackDisadvantage(s *StarterState) bool {
	return starterHasCondition(s, "poisoned") || starterHasCondition(s, "restrained") || starterHasCondition(s, "blinded") || starterHasCondition(s, "prone")
}

// Mindless Rage 2014 suspends an existing condition without deleting it.
func starterLegacyRageSuppresses(s *StarterState, id string) bool {
	if s.Turn.Profile.Edition != ruleset.DnD2014 || id != "charmed" && id != "frightened" {
		return false
	}
	def, ok := s.CustomEffects[starterRageEffectID]
	return ok && slices.ContainsFunc(def.Modifiers, func(row StarterItemModifier) bool {
		return row.Target == "condition_immunity" && row.TargetID == id
	})
}

func starterHasCondition(s *StarterState, id string) bool {
	if starterLegacyRageSuppresses(s, id) {
		return false
	}
	if id == "poisoned" && slices.Contains(s.PersonalConditions, "petrified") {
		return false
	}
	if id == "invisible" && starterMonkDefenseActive(s, "monk-empty-body") {
		return true
	}
	if slices.Contains(s.PersonalConditions, id) {
		return true
	}
	switch id {
	case "unconscious":
		return s.Conditions.Status == health.UnstableLife || s.Conditions.Status == health.StableLife
	case "incapacitated":
		return s.Incapacitated || starterHasCondition(s, "unconscious") ||
			slices.Contains(s.PersonalConditions, "paralyzed") || slices.Contains(s.PersonalConditions, "petrified") ||
			slices.Contains(s.PersonalConditions, "stunned")
	case "prone":
		return starterHasCondition(s, "unconscious")
	}
	return false
}

func addStarterProne(s *StarterState) {
	i, found := slices.BinarySearch(s.PersonalConditions, "prone")
	if !found && !starterConditionImmune(s, "prone") {
		s.PersonalConditions = slices.Insert(s.PersonalConditions, i, "prone")
	}
}

func starterConditionForcedFailure(s *StarterState, q check.Request, sense string) string {
	if q.Kind == check.SavingThrow {
		if q.Stat == check.STR || q.Stat == check.DEX {
			for _, id := range []string{"paralyzed", "petrified", "stunned", "unconscious"} {
				if starterHasCondition(s, id) {
					return id
				}
			}
		}
		return ""
	}
	if sense == "sight" && starterHasCondition(s, "blinded") {
		return "blinded"
	}
	if sense == "hearing" && starterHasCondition(s, "deafened") {
		return "deafened"
	}
	return ""
}

func starterMonkSelfRestoration(p ProgressionPreview, s *StarterState, id string) error {
	if p.Progression.Profile.Edition != ruleset.DnD2024 || starterClassLevels(p)["monk"] < 10 ||
		!slices.Contains([]string{"charmed", "frightened", "poisoned"}, id) || !slices.Contains(s.PersonalConditions, id) || s.Conditions.Status == health.TerminalLife {
		return fmt.Errorf("self-restoration condition unavailable")
	}
	s.PersonalConditions = slices.DeleteFunc(s.PersonalConditions, func(c string) bool { return c == id })
	if starterHasLifecycleTrigger(s, lifecycle.ConditionEnded, id) {
		return advanceStarterEffect(s, lifecycle.ConditionEnded, id, 0)
	}
	return nil
}

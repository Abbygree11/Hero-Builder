package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func starterOwnTrackedTurn(s *StarterState) bool {
	return s.Turn.Mode == action.Tracked && s.Turn.Sequence > 0 && s.Turn.TurnOwner == s.Turn.Actor
}

func starterRecklessAvailable(p ProgressionPreview, s *StarterState) bool {
	return starterClassLevels(p)["barbarian"] >= 2 && starterCanAct(s) &&
		(s.Turn.Mode != action.Tracked || starterOwnTrackedTurn(s) && !s.FirstAttackRolled && !s.RecklessAttackActive)
}

// Only the independent candidate is changed. An untracked declaration is
// local to a roll; the table supplies timing and incoming attack context.
func starterRecklessChoice(p ProgressionPreview, s *StarterState, requested bool) (bool, error) {
	if requested {
		if !starterRecklessAvailable(p, s) {
			return false, fmt.Errorf("Reckless Attack requires the first attack roll of your turn")
		}
		if s.Turn.Mode != action.Tracked {
			return true, nil
		}
		s.RecklessAttackActive = true
		s.FrenzyReady = p.Progression.Profile.Edition == ruleset.DnD2024 && starterRageBenefits(s) && starterCatalogSubclass(p, "barbarian", "berserker", 3)
	}
	return s.RecklessAttackActive && (p.Progression.Profile.Edition == ruleset.DnD2024 || starterOwnTrackedTurn(s)), nil
}

func starterRecklessAttackEligible(edition ruleset.EditionID, stat check.Stat, melee bool) bool {
	return stat == check.STR && (edition == ruleset.DnD2024 || edition == ruleset.DnD2014 && melee)
}

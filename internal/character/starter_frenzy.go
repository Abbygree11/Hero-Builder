package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Frenzy is armed by declaring Reckless Attack during Rage, not by rolling
// advantage from an unrelated source. A miss does not consume the first hit.
func starterFrenzyDice(p ProgressionPreview, s *StarterState) int {
	if p.Progression.Profile.Edition != ruleset.DnD2024 || !s.FrenzyReady || !starterOwnTrackedTurn(s) || !starterRageBenefits(s) ||
		!starterCatalogSubclass(p, "barbarian", "berserker", 3) {
		return 0
	}
	return starterRageDamage(starterClassLevels(p)["barbarian"])
}

func appendStarterFrenzyDamage(formula damage.Formula, count int) damage.Formula {
	if len(formula) == 0 || count == 0 {
		return formula
	}
	return append(formula.Clone(), damage.Component{Type: formula[0].Type, Dice: &dice.Pool{Count: count, Sides: 6}})
}

func validStarterFrenzyEvidence(profile ruleset.Ref, formula damage.Formula, count int) bool {
	if profile.Edition != ruleset.DnD2024 || count < 2 || count > 4 || len(formula) < 2 {
		return false
	}
	c := formula[len(formula)-1]
	return c.Type == formula[0].Type && c.Dice != nil && c.Dice.Count == count && c.Dice.Sides == 6 && c.Flat == 0 && c.Ability == nil
}

// Untracked play requires an explicit first-hit declaration from the table.
func starterFrenzySelection(p ProgressionPreview, s *StarterState, confirmed, reckless bool) (int, error) {
	if !confirmed {
		return starterFrenzyDice(p, s), nil
	}
	if s.Turn.Mode != action.Untracked || !reckless || p.Progression.Profile.Edition != ruleset.DnD2024 ||
		!starterRageBenefits(s) || !starterCatalogSubclass(p, "barbarian", "berserker", 3) {
		return 0, fmt.Errorf("unavailable manual Frenzy declaration")
	}
	return starterRageDamage(starterClassLevels(p)["barbarian"]), nil
}

func starterFrenzyPotential(p ProgressionPreview, s *StarterState) int {
	if p.Progression.Profile.Edition != ruleset.DnD2024 || !starterRageBenefits(s) ||
		!starterCatalogSubclass(p, "barbarian", "berserker", 3) || !s.FrenzyReady && !starterRecklessAvailable(p, s) {
		return 0
	}
	return starterRageDamage(starterClassLevels(p)["barbarian"])
}

func pendingStarterFeatureAttack(s *StarterState) bool {
	return s.FeatureAttackPending != 0 || pendingStarterWeaponSequence(s) != 0 && s.LastWeaponAttack != nil &&
		(s.LastWeaponAttack.Input.SneakAttack || s.LastWeaponAttack.Evidence.FrenzyDice > 0 || s.LastWeaponAttack.Evidence.BrutalStrikeLevel > 0)
}

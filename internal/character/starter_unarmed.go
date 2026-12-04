package character

import (
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func starterMartialArtsDie(modern bool, level int) int {
	die := 4
	if modern {
		die = 6
	}
	for _, threshold := range []int{5, 11, 17} {
		if level >= threshold {
			die += 2
		}
	}
	return die
}

func starterUnarmedResolution(stat damage.Stat, die int) *StarterActionResolution {
	row := damage.Component{Type: damage.Bludgeoning, Flat: 1, Ability: &damage.AbilityTerm{Stat: stat, Coefficient: 1}}
	if die > 0 {
		row.Flat = 0
		row.Dice = &dice.Pool{Count: 1, Sides: die}
	}
	return &StarterActionResolution{Mode: "attack", Ability: stat, Proficiency: true, Damage: damage.Formula{row}}
}

func starterFlurryCount(modern bool, level int) int {
	if modern && level >= 10 {
		return 3
	}
	return 2
}

func starterFlurryStrike(id string) bool {
	id = strings.TrimSuffix(id, "-force")
	return id == "monk-flurry-str" || id == "monk-flurry-dex"
}

func starterUnarmedAction(id string) bool {
	id = strings.TrimSuffix(id, "-force")
	return id == "unarmed-str" || id == "barbarian-frenzy-unarmed" || id == "barbarian-retaliation-unarmed" || strings.HasPrefix(id, "monk-unarmed-") || strings.HasPrefix(id, "monk-bonus-") || starterFlurryStrike(id)
}

func starterMonkActionBlocked(p ProgressionPreview, s *StarterState, id string) bool {
	id = strings.TrimSuffix(id, "-force")
	modern := p.Progression.Profile.Edition == ruleset.DnD2024
	martial := s.ArmorID == "" && s.ShieldID == ""
	own := s.Turn.Mode == action.Tracked && s.Turn.TurnOwner == s.Turn.Actor
	afterAttack := s.Turn.AttackActionsStarted > 0 && s.Turn.AttacksRemaining == 0
	switch {
	case starterMonkManeuver(id):
		if !modern {
			return !strings.HasPrefix(id, "monk-maneuver-attack-") || !strings.HasSuffix(id, "-str")
		}
		if strings.HasSuffix(id, "-dex") && !martial || strings.HasPrefix(id, "monk-maneuver-bonus-") && !martial {
			return true
		}
		return starterMonkManeuverFlurry(id) && (s.Turn.FlurryRemaining == 0 || s.Turn.Mode == action.Tracked && !own)
	case id == "monk-tranquility-end":
		return !starterTranquilityActive(s)
	case strings.HasPrefix(id, "monk-open-hand-"):
		return !s.Turn.MonkOpenHandReady || s.Turn.Mode == action.Tracked && !own
	case id == "monk-palm-mark":
		return starterQuiveringPalmActive(s) || s.Turn.Mode == action.Tracked && (!own || !s.Turn.MonkPalmReady)
	case id == "monk-palm-end" || id == "monk-palm-attack" || id == "monk-palm-dismiss":
		return !starterQuiveringPalmActive(s)
	case id == "monk-fleet-step" || id == "monk-fleet-step-focus":
		return !modern || s.Turn.Mode == action.Tracked && (!own || s.Turn.BonusAvailable || s.Turn.MonkStepUsed)
	case id == "monk-superior-defense":
		return !modern || starterMonkDefenseActive(s, id) || s.Turn.Mode == action.Tracked && (!own || s.Turn.MonkSuperiorDefenseUsed || !s.Turn.MainAvailable || !s.Turn.BonusAvailable || !s.Turn.ReactionAvailable || s.Movement != nil && (s.Movement.Spent != 0 || s.Movement.DashCount != 0))
	case id == "monk-empty-body":
		return modern || starterMonkDefenseActive(s, id)
	case id == "monk-astral-projection":
		return modern || s.Turn.Mode == action.Tracked
	case id == "monk-stunning-strike":
		return modern && s.Turn.StunningStrikeUsed
	case id == "monk-flurry":
		return s.Turn.FlurryRemaining != 0 || s.Turn.Mode == action.Tracked && (!own || !modern && !afterAttack)
	case id == "monk-flurry-end":
		return s.Turn.FlurryRemaining == 0 && !s.Turn.MonkOpenHandReady
	case starterFlurryStrike(id):
		return s.Turn.Mode == action.Tracked && !own || s.Turn.FlurryRemaining == 0 || id == "monk-flurry-dex" && !martial
	case strings.HasPrefix(id, "monk-unarmed-"):
		return !martial
	case strings.HasPrefix(id, "monk-bonus-"):
		return !martial || !modern && s.Turn.Mode == action.Tracked && (!afterAttack || !s.Turn.MonkMartialAttackUsed)
	}
	return false
}

// Both the projected formula and actual roll use current armor/shield facts
// and the same active Strength-based Rage damage rule.
func starterAdjustUnarmed(p ProgressionPreview, s *StarterState, a *SheetCatalogAbility) {
	if !starterUnarmedAction(a.ID) {
		return
	}
	a.MagicalDamage = p.Progression.Profile.Edition == ruleset.DnD2014 && starterClassLevels(p)["monk"] >= 6
	res := cloneStarterActionResolution(a.Action.Resolution)
	if strings.TrimSuffix(a.ID, "-force") == "monk-flurry-str" && (s.ArmorID != "" || s.ShieldID != "") {
		res = starterUnarmedResolution(damage.STR, 0)
	}
	if strings.HasSuffix(a.ID, "-force") {
		res.Damage[0].Type = damage.Force
	}
	if res.Ability == damage.STR && starterRageBenefits(s) {
		res.Damage[0].Flat += starterRageDamage(starterClassLevels(p)["barbarian"])
	}
	a.Action.Resolution = res
}

// Grapple and shove replace a strike, but are not attack-roll hits.
func starterMonkManeuver(id string) bool {
	for _, source := range []string{"attack", "bonus", "flurry"} {
		for _, kind := range []string{"grapple", "shove"} {
			for _, stat := range []string{"str", "dex"} {
				if id == "monk-maneuver-"+source+"-"+kind+"-"+stat {
					return true
				}
			}
		}
	}
	return false
}

func starterMonkManeuverFlurry(id string) bool {
	return starterMonkManeuver(id) && strings.HasPrefix(id, "monk-maneuver-flurry-")
}

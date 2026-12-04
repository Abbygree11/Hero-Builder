package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterMovement struct {
	Base                  int  `json:"base"`
	Spent                 int  `json:"spent"`
	DashBase              int  `json:"dashBase,omitempty"`
	DashCount             int  `json:"dashCount,omitempty"`
	AttackReplacementUsed bool `json:"attackReplacementUsed,omitempty"`
	SteadyAimLocked       bool `json:"steadyAimLocked,omitempty"`
	SteadyAimReady        bool `json:"steadyAimReady,omitempty"`
	SupremeSneakLimit     *int `json:"supremeSneakLimit,omitempty"`
}

func starterWalkingSpeed(p ProgressionPreview) (int, bool) {
	var speed int
	found := false
	for _, entitlement := range p.Origin.Entitlements {
		g := entitlement.Grant
		if g.Kind == origin.Movement && g.Target == "walk" {
			speed, found = max(speed, g.Value), true
		}
	}
	return speed, found
}

// Class speed bonuses are derived from the actual level history and current
// equipment, rather than stored as editable copies of the grant.
func starterClassMovementBonus(d Document) int {
	if d.Draft == nil || d.Starter == nil {
		return 0
	}
	levels := map[string]int{}
	for _, step := range d.Draft.Progression.Steps {
		levels[step.ClassID]++
	}
	s := d.Starter
	bonus := 0
	if !starterHeavyArmor(s) {
		if levels["barbarian"] >= 5 {
			bonus += 10
		}
		if d.Profile.Edition == ruleset.DnD2024 && levels["ranger"] >= 6 {
			bonus += 10
		}
	}
	if level := levels["monk"]; level >= 2 && s.ArmorID == "" && s.ShieldID == "" {
		bonus += 10 + 5*((level-2)/4)
	}
	return bonus
}

func starterMovementBonus(d Document) int {
	s := d.Starter
	bonus := starterClassMovementBonus(d)
	if starterSelfSpellActive(s, "longstrider") {
		bonus += 10
	}
	for _, row := range activeStarterProperties(s, "") {
		if row.Target == "walking_speed" {
			bonus += row.Amount
		}
	}
	return bonus
}

func starterSpeedBlocked(s *StarterState) bool {
	return s.Movement != nil && s.Movement.SteadyAimLocked || s.Conditions.Status != health.ActiveLife ||
		starterHasCondition(s, "grappled") || starterHasCondition(s, "restrained") ||
		starterHasCondition(s, "paralyzed") || starterHasCondition(s, "petrified") || starterHasCondition(s, "unconscious") ||
		s.Turn.Profile.Edition == "2014" && starterHasCondition(s, "stunned")
}

// Exhaustion modifies each movement grant, not the distance already spent.
func starterExhaustedSpeed(d Document, speed int) int {
	speed = max(0, speed)
	if d.Starter.Conditions.Exhaustion == 0 {
		return speed
	}
	x, err := starterExhaustion(d.Profile, d.Starter.Conditions)
	if err != nil {
		return 0
	}
	reduced, err := x.SpeedAfterExhaustion(int64(speed))
	if err != nil {
		return 0
	}
	return int(reduced)
}

func starterRemainingMovement(d Document) int {
	s := d.Starter
	if starterSpeedBlocked(s) {
		return 0
	}
	if s.Movement == nil {
		return s.Turn.MovementRemaining
	}
	bonus := starterMovementBonus(d)
	base := starterExhaustedSpeed(d, s.Movement.Base+bonus)
	dash := starterExhaustedSpeed(d, s.Movement.DashBase+bonus)
	budget := min(1000000, base+s.Movement.DashCount*dash)
	if s.Movement.SupremeSneakLimit != nil {
		budget = min(budget, *s.Movement.SupremeSneakLimit)
	}
	return max(0, budget-s.Movement.Spent)
}

func reconcileStarterMovement(d Document) {
	if s := d.Starter; s != nil && s.Movement != nil {
		s.Turn.MovementRemaining = starterRemainingMovement(d)
	}
}

func validateStarterMovement(d Document) error {
	s := d.Starter
	if m := s.Movement; m != nil {
		if s.Turn.TurnOwner != d.ID || m.Base < -1000000 || m.Base > 1000000 || m.Spent < 0 || m.Spent > 1000000 || m.DashBase < 0 || m.DashBase > 1000000 || m.DashCount < 0 || m.DashCount > 3 || m.DashCount == 3 && !s.Turn.SurgeGranted || m.SupremeSneakLimit != nil && (d.Profile.Edition != ruleset.DnD2014 || *m.SupremeSneakLimit < m.Spent || *m.SupremeSneakLimit > 1000000) || m.SteadyAimReady && !m.SteadyAimLocked || m.SteadyAimLocked && (d.Profile.Edition != ruleset.DnD2024 || m.Spent != 0 || s.Turn.BonusAvailable) || m.DashCount == 0 && m.DashBase != 0 ||
			s.Turn.MovementRemaining != starterRemainingMovement(d) {
			return fmt.Errorf("invalid personal movement ledger")
		}
	}
	return nil
}

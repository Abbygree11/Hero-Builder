package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
)

type StarterMovement struct {
	Base                  int  `json:"base"`
	Spent                 int  `json:"spent"`
	DashBase              int  `json:"dashBase,omitempty"`
	DashCount             int  `json:"dashCount,omitempty"`
	AttackReplacementUsed bool `json:"attackReplacementUsed,omitempty"`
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

func starterMovementBonus(s *StarterState) int {
	bonus := 0
	if starterSelfSpellActive(s, "longstrider") {
		bonus = 10
	}
	for _, row := range activeStarterProperties(s, "") {
		if row.Target == "walking_speed" {
			bonus += row.Amount
		}
	}
	return bonus
}

func starterSpeedBlocked(s *StarterState) bool {
	return s.Conditions.Status != health.ActiveLife ||
		starterHasCondition(s, "grappled") || starterHasCondition(s, "restrained") ||
		starterHasCondition(s, "paralyzed") || starterHasCondition(s, "petrified") || starterHasCondition(s, "unconscious") ||
		s.Turn.Profile.Edition == "2014" && starterHasCondition(s, "stunned")
}

func starterRemainingMovement(s *StarterState) int {
	if starterSpeedBlocked(s) {
		return 0
	}
	if s.Movement == nil {
		return s.Turn.MovementRemaining
	}
	return max(0, min(1000000, s.Movement.Base+starterMovementBonus(s)+s.Movement.DashCount*max(0, s.Movement.DashBase+starterMovementBonus(s)))-s.Movement.Spent)
}

func reconcileStarterMovement(s *StarterState) {
	if s != nil && s.Movement != nil {
		s.Turn.MovementRemaining = starterRemainingMovement(s)
	}
}

func validateStarterMovement(d Document) error {
	s := d.Starter
	if m := s.Movement; m != nil {
		if s.Turn.TurnOwner != d.ID || m.Base < -1000000 || m.Base > 1000000 || m.Spent < 0 || m.Spent > 1000000 || m.DashBase < 0 || m.DashBase > 1000000 || m.DashCount < 0 || m.DashCount > 1 || m.DashCount == 0 && m.DashBase != 0 ||
			s.Turn.MovementRemaining != starterRemainingMovement(s) {
			return fmt.Errorf("invalid personal movement ledger")
		}
	}
	return nil
}

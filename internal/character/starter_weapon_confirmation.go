package character

import (
	"fmt"
	"reflect"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterWeaponConfirmation struct {
	Sequence int64
	Hit      bool
}

// Only the most recent weapon attack in the current personal turn can be
// confirmed. No new dice, inventory mutations or attack costs are authorized.
func pendingStarterWeaponSequence(s *StarterState) int64 {
	if s != nil && s.FrenzyPending != 0 {
		return s.FrenzyPending
	}
	if s == nil || s.LastWeaponAttack == nil {
		return 0
	}
	w := s.LastWeaponAttack
	if w.ConfirmedOutcome != "" || w.Outcome.Kind != inventory.AttackUnresolved || w.TurnSequence != s.Turn.Sequence ||
		s.Turn.Mode == action.Tracked && s.Turn.TurnOwner != s.Turn.Actor {
		return 0
	}
	for i := len(s.RollHistory) - 1; i >= 0; i-- {
		e := s.RollHistory[i]
		if e.Weapon != nil {
			if reflect.DeepEqual(e.Weapon, w) {
				return e.Sequence
			}
			break
		}
	}
	return 0
}

func ApplyStarterWeaponConfirmation(d Document, c StarterWeaponConfirmation) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	if c.Sequence < 1 || pendingStarterWeaponSequence(s) != c.Sequence {
		return Document{}, fmt.Errorf("weapon confirmation is stale or already resolved")
	}
	if s.FrenzyPending != 0 {
		for i := range s.RollHistory {
			if s.RollHistory[i].Sequence == c.Sequence {
				f := *s.RollHistory[i].Free
				f.ActionOutcome = "miss"
				if c.Hit {
					f.ActionOutcome = "hit"
					s.FrenzyReady = false
				}
				s.RollHistory[i].Free = &f
				s.FrenzyPending = 0
				return validatedStarterCandidate(next)
			}
		}
		return Document{}, fmt.Errorf("missing pending Frenzy attack")
	}
	w := *s.LastWeaponAttack
	w.ConfirmedOutcome = inventory.AttackMiss
	if c.Hit {
		w.ConfirmedOutcome = inventory.AttackHit
		if (w.Input.SneakAttack || w.Evidence.FrenzyDice > 0) && w.Outcome.Damage == nil {
			return Document{}, fmt.Errorf("feature attack damage missing")
		}
		if w.Outcome.Damage != nil {
			w.ConfirmedCunningStrikes, err = starterCunningStrikeCandidates(next.Profile, w.Evidence.CunningRogueLevel, w.Evidence.CharacterPB, w.Evidence.CunningDexModifier, w.Input.CunningStrikes, w.Input.SneakAttack, w.Input.CunningPoisonKit, w.Input.CunningTripEligible)
			if err != nil {
				return Document{}, err
			}
		}
		if w.Evidence.FrenzyDice > 0 {
			s.FrenzyReady = false
		}
		if w.Input.SneakAttack {
			s.Turn, err = action.MarkSneakAttack(s.Turn)
			if err != nil {
				return Document{}, err
			}
		}
	}
	for i := range s.RollHistory {
		if s.RollHistory[i].Sequence == c.Sequence {
			s.RollHistory[i].Weapon = &w
			break
		}
	}
	s.LastWeaponAttack = &w
	return validatedStarterCandidate(next)
}

func validStarterFrenzyPending(profile ruleset.Ref, s *StarterState) bool {
	if profile.Edition != ruleset.DnD2024 || s.FrenzyPending < 1 ||
		s.Turn.Mode == action.Tracked && (!starterOwnTrackedTurn(s) || !s.FrenzyReady) {
		return false
	}
	for i, e := range s.RollHistory {
		if e.Sequence != s.FrenzyPending {
			continue
		}
		return e.Free != nil && e.Free.FrenzyDice >= 2 && e.Free.FrenzyDice <= 4 &&
			e.Free.ActionPhase == "attack" && e.Free.ActionOutcome == "unresolved" &&
			i+1 < len(s.RollHistory) && s.RollHistory[i+1].Free != nil && s.RollHistory[i+1].Free.ActionPhase == "damage"
	}
	return false
}

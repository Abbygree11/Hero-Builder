package character

import (
	"fmt"
	"reflect"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
)

type StarterWeaponConfirmation struct {
	Sequence int64
	Hit      bool
}

// Only the most recent weapon attack in the current personal turn can be
// confirmed. No new dice, inventory mutations or attack costs are authorized.
func pendingStarterWeaponSequence(s *StarterState) int64 {
	if s != nil && s.FeatureAttackPending != 0 {
		return s.FeatureAttackPending
	}
	if s == nil || s.LastWeaponAttack == nil {
		return 0
	}
	w := s.LastWeaponAttack
	if w.ConfirmedOutcome != "" || w.Outcome.Kind != inventory.AttackUnresolved || w.TurnSequence != s.Turn.Sequence ||
		s.Turn.Mode == action.Tracked && s.Turn.TurnOwner != s.Turn.Actor && !(w.Input.ReactionAttack || w.Input.Retaliation) {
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
	if s.FeatureAttackPending != 0 {
		for i := range s.RollHistory {
			if s.RollHistory[i].Sequence == c.Sequence {
				f := *s.RollHistory[i].Free
				f.ActionOutcome = "miss"
				if c.Hit {
					f.ActionOutcome = "hit"
					if f.FrenzyDice > 0 {
						s.FrenzyReady = false
					}
				}
				s.RollHistory[i].Free = &f
				s.FeatureAttackPending = 0
				return validatedStarterCandidate(next)
			}
		}
		return Document{}, fmt.Errorf("missing pending Frenzy attack")
	}
	w := *s.LastWeaponAttack
	w.ConfirmedOutcome = inventory.AttackMiss
	if c.Hit {
		w.ConfirmedOutcome = inventory.AttackHit
		if (w.Input.SneakAttack || w.Evidence.FrenzyDice > 0 || w.Evidence.BrutalStrikeLevel > 0) && w.Outcome.Damage == nil {
			return Document{}, fmt.Errorf("feature attack damage missing")
		}
		if w.Outcome.Damage != nil {
			w.ConfirmedCunningStrikes, err = starterCunningStrikeCandidates(next.Profile, w.Evidence.CunningRogueLevel, w.Evidence.CharacterPB, w.Evidence.CunningDexModifier, w.Input.CunningStrikes, w.Input.SneakAttack, w.Input.CunningPoisonKit, w.Input.CunningTripEligible, w.Evidence.CunningThief)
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

func validStarterFeaturePending(p ProgressionPreview, s *StarterState) bool {
	if s.FeatureAttackPending < 1 || s.Turn.Mode == action.Tracked && !starterOwnTrackedTurn(s) {
		return false
	}
	for i, e := range s.RollHistory {
		if e.Sequence != s.FeatureAttackPending {
			continue
		}
		f := e.Free
		if f == nil || f.ActionPhase != "attack" || f.ActionOutcome != "unresolved" ||
			i+1 >= len(s.RollHistory) || s.RollHistory[i+1].Free == nil || s.RollHistory[i+1].Free.ActionPhase != "damage" {
			return false
		}
		frenzy := f.FrenzyDice >= 2 && f.FrenzyDice <= 4 && starterCatalogSubclass(p, "barbarian", "berserker", 3) &&
			(s.Turn.Mode != action.Tracked || s.FrenzyReady)
		brutal := f.BrutalStrikeLevel >= 9 && f.BrutalStrikeLevel <= starterClassLevels(p)["barbarian"] &&
			(s.Turn.Mode != action.Tracked || s.BrutalStrikeUsed)
		return frenzy || brutal
	}
	return false
}

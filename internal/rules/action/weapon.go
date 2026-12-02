package action

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// WeaponAttackRecord is a trusted own-turn ledger entry, not an item grant.
// Light and Loading are derived by the character layer from pinned items.
// OtherItemID records a different weapon held in the other hand.
type WeaponAttackRecord struct {
	ItemID       string
	OtherItemID  string
	Light        bool
	MeleeWeapon  bool
	Loading      bool
	Thrown       bool
	Extra        bool
	Nick         bool
	AttackAction int
}

type WeaponAttackUse struct {
	Record   WeaponAttackRecord
	Eligible bool
}

func (r WeaponAttackRecord) validate(profile ruleset.Ref) error {
	if !validID(r.ItemID) || (r.OtherItemID != "" && (!validID(r.OtherItemID) || r.OtherItemID == r.ItemID)) ||
		(r.Extra && !r.Light) || (r.Nick && (!r.Extra || profile.Edition != ruleset.DnD2024)) {
		return fmt.Errorf("invalid weapon attack record")
	}
	if r.Extra && profile.Edition == ruleset.DnD2014 && !r.MeleeWeapon {
		return fmt.Errorf("2014 extra attack requires held light melee weapons")
	}
	return nil
}

func extraSource(profile ruleset.Ref, previous []WeaponAttackRecord, r WeaponAttackRecord) bool {
	for _, a := range previous {
		if a.Extra || !a.Light || a.ItemID == r.ItemID {
			continue
		}
		if profile.Edition == ruleset.DnD2014 && (!a.MeleeWeapon || a.OtherItemID != r.ItemID || (r.OtherItemID != a.ItemID && !(a.Thrown && r.OtherItemID == ""))) {
			continue
		}
		return true
	}
	return false
}

// A loading weapon can fire once per Attack action, and separately as a
// Light bonus attack. Reaction attacks and Loading overrides remain manual.
func loadingUsed(previous []WeaponAttackRecord, r WeaponAttackRecord) bool {
	if !r.Loading {
		return false
	}
	bonus := r.Extra && !r.Nick
	for _, a := range previous {
		if a.ItemID == r.ItemID && (a.Extra && !a.Nick) == bonus && (bonus || a.AttackAction == r.AttackAction) {
			return true
		}
	}
	return false
}

func validateWeaponHistory(s State) error {
	if len(s.WeaponAttacks) == 0 {
		return nil
	}
	if s.Mode != Tracked || s.Sequence == 0 || s.TurnOwner != s.Actor || s.MainAvailable || len(s.WeaponAttacks) > s.AttacksPerAction*s.AttackActionsStarted+1 {
		return fmt.Errorf("weapon history outside an Attack action")
	}
	normal, extra := map[int]int{}, false
	for i, r := range s.WeaponAttacks {
		if err := r.validate(s.Profile); err != nil {
			return err
		}
		if r.AttackAction < 1 || r.AttackAction > s.AttackActionsStarted || i > 0 && r.AttackAction < s.WeaponAttacks[i-1].AttackAction {
			return fmt.Errorf("invalid attack action identity")
		}
		if loadingUsed(s.WeaponAttacks[:i], r) {
			return fmt.Errorf("loading weapon already fired in this action")
		}
		if r.Extra {
			if extra || !extraSource(s.Profile, s.WeaponAttacks[:i], r) || !r.Nick && s.BonusAvailable {
				return fmt.Errorf("invalid Light extra attack history")
			}
			extra = true
		} else {
			normal[r.AttackAction]++
		}
	}
	for index, count := range normal {
		limit := s.AttacksPerAction
		if index == s.AttackActionsStarted {
			limit -= s.AttacksRemaining
		}
		if count > limit {
			return fmt.Errorf("weapon history exceeds attack budget spent")
		}
	}
	return nil
}

// ApplyWeaponAttack spends the ordinary Attack action/part, or one
// Light extra attack. Nick consumes neither another normal attack part nor
// the bonus action. Eligibility and mastery are resolved by trusted callers.
// The candidate is atomic: failed checks return no state or pools.
func ApplyWeaponAttack(s State, pools []resource.Recoverable, u WeaponAttackUse) (State, []resource.Recoverable, error) {
	if err := s.Validate(); err != nil {
		return State{}, nil, err
	}
	r := u.Record
	if err := r.validate(s.Profile); err != nil {
		return State{}, nil, err
	}
	if s.Mode != Tracked {
		if !u.Eligible || r.Extra || r.Nick || r.AttackAction != 0 {
			return State{}, nil, BlockTracking
		}
		return s, slices.Clone(pools), nil
	}
	if !u.Eligible || s.TurnOwner != s.Actor || s.Sequence == 0 {
		return State{}, nil, BlockIneligible
	}
	if r.AttackAction != 0 {
		return State{}, nil, fmt.Errorf("attack action identity is server derived")
	}
	r.AttackAction = s.AttackActionsStarted
	if !r.Extra && s.CanBeginMain() {
		r.AttackAction++
	}
	if loadingUsed(s.WeaponAttacks, r) {
		return State{}, nil, BlockLoading
	}
	next := s
	var balances []resource.Recoverable
	var err error
	cost := AttackPart
	if r.Extra {
		if slices.ContainsFunc(s.WeaponAttacks, func(a WeaponAttackRecord) bool { return a.Extra }) || !extraSource(s.Profile, s.WeaponAttacks, r) {
			return State{}, nil, BlockLightExtra
		}
		cost = Bonus
		if r.Nick {
			cost = Free
		}
	} else if s.CanBeginMain() {
		next, balances, err = Apply(next, pools, Use{Cost: BeginAttack, Eligible: true})
		if err != nil {
			return State{}, nil, err
		}
		pools = balances
	}
	next, balances, err = Apply(next, pools, Use{Cost: cost, Eligible: true})
	if err != nil {
		return State{}, nil, err
	}
	next.WeaponAttacks = append(slices.Clone(next.WeaponAttacks), r)
	if err := next.Validate(); err != nil {
		return State{}, nil, err
	}
	return next, balances, nil
}

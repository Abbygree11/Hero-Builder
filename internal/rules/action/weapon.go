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
	ItemID      string
	OtherItemID string
	Light       bool
	MeleeWeapon bool
	Loading     bool
	Extra       bool
	Nick        bool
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
	if r.Extra && profile.Edition == ruleset.DnD2014 && (!r.MeleeWeapon || r.OtherItemID == "") {
		return fmt.Errorf("2014 extra attack requires held light melee weapons")
	}
	return nil
}

func extraSource(profile ruleset.Ref, previous []WeaponAttackRecord, r WeaponAttackRecord) bool {
	for _, a := range previous {
		if a.Extra || !a.Light || a.ItemID == r.ItemID {
			continue
		}
		if profile.Edition == ruleset.DnD2014 && (!a.MeleeWeapon || a.OtherItemID != r.ItemID || r.OtherItemID != a.ItemID) {
			continue
		}
		return true
	}
	return false
}

// A loading weapon can fire once per Attack action. This starter ledger
// supports a single Attack action, and a separate Light bonus attack.
// Action Surge, reaction weapon attacks and Loading overrides are not here.
func loadingUsed(previous []WeaponAttackRecord, r WeaponAttackRecord) bool {
	if !r.Loading {
		return false
	}
	bonus := r.Extra && !r.Nick
	for _, a := range previous {
		if a.ItemID == r.ItemID && (a.Extra && !a.Nick) == bonus {
			return true
		}
	}
	return false
}

func validateWeaponHistory(s State) error {
	if len(s.WeaponAttacks) == 0 {
		return nil
	}
	if s.Mode != Tracked || s.Sequence == 0 || s.TurnOwner != s.Actor || s.MainAvailable || len(s.WeaponAttacks) > s.AttacksPerAction+1 {
		return fmt.Errorf("weapon history outside an Attack action")
	}
	normal, extra := 0, false
	for i, r := range s.WeaponAttacks {
		if err := r.validate(s.Profile); err != nil {
			return err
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
			normal++
		}
	}
	if normal > s.AttacksPerAction-s.AttacksRemaining {
		return fmt.Errorf("weapon history exceeds attack budget spent")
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
		return State{}, nil, BlockTracking
	}
	if !u.Eligible || s.TurnOwner != s.Actor || s.Sequence == 0 {
		return State{}, nil, BlockIneligible
	}
	if loadingUsed(s.WeaponAttacks, r) {
		return State{}, nil, fmt.Errorf("loading weapon already fired in this action")
	}
	next := s
	var balances []resource.Recoverable
	var err error
	cost := AttackPart
	if r.Extra {
		if slices.ContainsFunc(s.WeaponAttacks, func(a WeaponAttackRecord) bool { return a.Extra }) || !extraSource(s.Profile, s.WeaponAttacks, r) {
			return State{}, nil, fmt.Errorf("Light extra attack unavailable")
		}
		cost = Bonus
		if r.Nick {
			cost = Free
		}
	} else if s.MainAvailable {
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

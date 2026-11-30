package inventory

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
)

type DamageMode string

const (
	InheritDamage  DamageMode = "inherit"
	OverrideDamage DamageMode = "override"
	NoDamage       DamageMode = "none"
	MaxAttacks                = 100
)

// Attack is a stored definition, not an executed attack. IDs are local to an item.
type Attack struct {
	ID                 string         `json:"id"`
	Name               string         `json:"name"`
	Mode               DamageMode     `json:"damageMode"`
	Damage             damage.Formula `json:"damage,omitempty"`
	Description        string         `json:"description,omitempty"`
	Notes              string         `json:"notes,omitempty"`
	InheritDescription bool           `json:"inheritDescription,omitempty"`
	Spec               *ActionSpec    `json:"spec,omitempty"`
}

func cloneDamage(f damage.Formula) damage.Formula {
	return f.Clone()
}

func validateAttacks(attacks []Attack, base damage.Formula) error {
	if len(attacks) > MaxAttacks {
		return fmt.Errorf("too many attacks")
	}
	seen := make(map[string]bool, len(attacks))
	for _, a := range attacks {
		if !validText(a.ID, 256) || !validText(a.Name, 512) || seen[a.ID] {
			return fmt.Errorf("invalid or duplicate attack ID/name: %q", a.ID)
		}
		seen[a.ID] = true
		if err := a.validateText(); err != nil {
			return err
		}
		if a.Spec != nil {
			if err := a.Spec.Validate(); err != nil {
				return err
			}
		}
		switch a.Mode {
		case InheritDamage:
			if len(base) == 0 || len(a.Damage) != 0 {
				return fmt.Errorf("attack %s: inherit requires a base formula and no override", a.ID)
			}
		case OverrideDamage:
			if err := a.Damage.Validate(); err != nil {
				return fmt.Errorf("attack %s: %w", a.ID, err)
			}
		case NoDamage:
			if len(a.Damage) != 0 {
				return fmt.Errorf("attack %s: unexpected damage", a.ID)
			}
		default:
			return fmt.Errorf("attack %s: invalid damage mode %q", a.ID, a.Mode)
		}
	}
	return nil
}

// AttackDamage selects the stored expression against the current item's base.
// It returns an independent copy, without evaluating ability terms.
// Nil with no error denotes an explicitly non-damaging action.
func (d Details) AttackDamage(id string) (damage.Formula, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}
	for _, a := range d.Attacks {
		if a.ID == id {
			switch a.Mode {
			case InheritDamage:
				return cloneDamage(d.Damage), nil
			case OverrideDamage:
				return cloneDamage(a.Damage), nil
			case NoDamage:
				return nil, nil
			}
		}
	}
	return nil, fmt.Errorf("unknown attack: %q", id)
}

func (i Instance) AddAttack(a Attack) (Instance, error) {
	d := i.Details.Clone()
	d.Attacks = append(d.Attacks, a)
	return i.Edit(d)
}

// EditAttack identifies the existing attack by its stable ID.
func (i Instance) EditAttack(a Attack) (Instance, error) {
	d := i.Details.Clone()
	for n := range d.Attacks {
		if d.Attacks[n].ID == a.ID {
			d.Attacks[n] = a
			return i.Edit(d)
		}
	}
	return Instance{}, fmt.Errorf("unknown attack: %q", a.ID)
}

func (i Instance) RemoveAttack(id string) (Instance, error) {
	d := i.Details.Clone()
	for n := range d.Attacks {
		if d.Attacks[n].ID == id {
			d.Attacks = slices.Delete(d.Attacks, n, n+1)
			return i.Edit(d)
		}
	}
	return Instance{}, fmt.Errorf("unknown attack: %q", id)
}

// ResolveAttackDamage selects the expression and evaluates its ability terms.
func (d Details) ResolveAttackDamage(id string, scores *ability.Scores, policy ability.ScorePolicy) (damage.Formula, error) {
	f, err := d.AttackDamage(id)
	if err != nil || f == nil {
		return nil, err
	}
	return f.Resolve(scores, policy)
}

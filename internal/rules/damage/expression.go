package damage

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
)

type Stat string

const (
	STR            Stat = "str"
	DEX            Stat = "dex"
	CON            Stat = "con"
	INT            Stat = "int"
	WIS            Stat = "wis"
	CHA            Stat = "cha"
	MaxCoefficient      = 1000
)

// AbilityTerm adds Coefficient times the effective ability modifier to one component.
// Several terms can be represented as separate components with the same damage type.
type AbilityTerm struct {
	Stat        Stat `json:"stat"`
	Coefficient int  `json:"coefficient"`
}

func (t AbilityTerm) modifier(m ability.Modifiers) (int, error) {
	switch t.Stat {
	case STR:
		return m.STR, nil
	case DEX:
		return m.DEX, nil
	case CON:
		return m.CON, nil
	case INT:
		return m.INT, nil
	case WIS:
		return m.WIS, nil
	case CHA:
		return m.CHA, nil
	default:
		return 0, fmt.Errorf("unknown ability: %q", t.Stat)
	}
}

// Validate checks structure without requiring a character context.
func (f Formula) Validate() error {
	if len(f) < 1 || len(f) > MaxComponents {
		return fmt.Errorf("invalid damage component count: %d", len(f))
	}
	for i, c := range f {
		if !c.Type.valid() || c.Flat < -MaxFlat || c.Flat > MaxFlat {
			return fmt.Errorf("invalid damage component %d", i)
		}
		if c.Dice != nil {
			if _, err := c.Dice.Bounds(); err != nil {
				return fmt.Errorf("damage component %d: %w", i, err)
			}
		}
		if t := c.Ability; t != nil {
			if t.Coefficient == 0 || t.Coefficient < -MaxCoefficient || t.Coefficient > MaxCoefficient {
				return fmt.Errorf("damage component %d: invalid coefficient", i)
			}
			if _, err := t.modifier(ability.Modifiers{}); err != nil {
				return fmt.Errorf("damage component %d: %w", i, err)
			}
		}
	}
	return nil
}

// Clone copies all nested values, canonicalizing an empty formula to nil.
func (f Formula) Clone() Formula {
	if len(f) == 0 {
		return nil
	}
	out := slices.Clone(f)
	for i := range out {
		if out[i].Dice != nil {
			p := *out[i].Dice
			out[i].Dice = &p
		}
		if out[i].Ability != nil {
			t := *out[i].Ability
			out[i].Ability = &t
		}
	}
	return out
}

// Resolve evaluates dynamic terms using effective scores supplied by the caller.
// Static formulas need no context. The returned rows preserve the input order
// and type, with dynamic terms folded into Flat. Original expressions are unchanged.
func (f Formula) Resolve(scores *ability.Scores, policy ability.ScorePolicy) (Formula, error) {
	if err := f.Validate(); err != nil {
		return nil, err
	}
	out := f.Clone()
	var mods ability.Modifiers
	loaded := false
	for i := range out {
		c := &out[i]
		t := c.Ability
		if t == nil {
			continue
		}
		if !loaded {
			if scores == nil {
				return nil, fmt.Errorf("ability scores required")
			}
			var err error
			mods, err = scores.Modifiers(policy)
			if err != nil {
				return nil, err
			}
			loaded = true
		}
		m, _ := t.modifier(mods) // Validated stat.
		// A nonzero integer coefficient cannot yield an in-range flat value if
		// the modifier exceeds twice MaxFlat, even with cancellation by Flat.
		if m < -2*MaxFlat || m > 2*MaxFlat {
			return nil, fmt.Errorf("damage component %d: modifier out of range", i)
		}
		flat := int64(c.Flat) + int64(m)*int64(t.Coefficient)
		if flat < -MaxFlat || flat > MaxFlat {
			return nil, fmt.Errorf("damage component %d: resolved flat out of range", i)
		}
		c.Flat = int(flat)
		c.Ability = nil
	}
	return out, nil
}

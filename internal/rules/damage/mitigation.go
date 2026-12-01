package damage

import (
	"fmt"
	"math"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type DefenseKind string

const (
	Resistance    DefenseKind = "resistance"
	Vulnerability DefenseKind = "vulnerability"
	Immunity      DefenseKind = "immunity"
)

// Defense is an already applicable trait, not a catalog definition or a
// statement about whether a particular magical/conditional attack qualifies.
type Defense struct {
	Type Type
	Kind DefenseKind
}

type Mitigated struct {
	Type       Type
	Before     int64
	After      int64
	Resistant  bool
	Vulnerable bool
	Immune     bool
}

func ValidateDefenses(defenses []Defense) error {
	if len(defenses) > 1000 {
		return fmt.Errorf("too many damage defenses")
	}
	for _, d := range defenses {
		if !d.Type.valid() || (d.Kind != Resistance && d.Kind != Vulnerability && d.Kind != Immunity) {
			return fmt.Errorf("invalid damage defense")
		}
	}
	return nil
}

// Mitigate applies applicable typed defenses to one nonnegative damage
// amount, after any contextual adjustments have already been resolved.
// Both current D&D profiles halve (round down) before doubling. Duplicate
// defenses never stack; immunity yields zero regardless of other traits.
func Mitigate(profile ruleset.Ref, kind Type, amount int64, defenses []Defense) (Mitigated, error) {
	if _, err := ruleset.Resolve(profile); err != nil {
		return Mitigated{}, err
	}
	switch profile.Edition {
	case ruleset.DnD2014, ruleset.DnD2024:
	default:
		return Mitigated{}, ruleset.ErrUnavailable
	}
	if !kind.valid() || amount < 0 {
		return Mitigated{}, fmt.Errorf("invalid typed damage")
	}
	if err := ValidateDefenses(defenses); err != nil {
		return Mitigated{}, err
	}
	out := Mitigated{Type: kind, Before: amount, After: amount}
	for _, d := range defenses {
		if d.Type != kind {
			continue
		}
		switch d.Kind {
		case Resistance:
			out.Resistant = true
		case Vulnerability:
			out.Vulnerable = true
		case Immunity:
			out.Immune = true
		}
	}
	if out.Immune {
		out.After = 0
		return out, nil
	}
	if out.Resistant {
		out.After /= 2
	}
	if out.Vulnerable {
		if out.After > math.MaxInt64/2 {
			return Mitigated{}, fmt.Errorf("damage vulnerability overflow")
		}
		out.After *= 2
	}
	return out, nil
}

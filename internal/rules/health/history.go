// Package health contains deterministic character hit point calculations.
package health

import (
	"fmt"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
)

type GainMode string

const (
	First  GainMode = "first"
	Fixed  GainMode = "fixed"
	Rolled GainMode = "rolled"
	Manual GainMode = "manual"
	// MaxInput bounds numeric inputs to keep all arithmetic portable.
	MaxInput = 1000000
)

// Level records the inputs at one character level, before later CON changes.
// Raw is the original die face (Rolled) or pre-CON base (Manual); otherwise zero.
type Level struct {
	ClassID      string   `json:"classId"`
	HitDie       int      `json:"hitDie"`
	Mode         GainMode `json:"mode"`
	Raw          int      `json:"raw"`
	Constitution int      `json:"constitution"`
}

// History is ordered by total character level, starting at level one.
type History []Level

type LevelResult struct {
	CharacterLevel    int    `json:"characterLevel"`
	ClassID           string `json:"classId"`
	ClassLevel        int    `json:"classLevel"`
	Base              int64  `json:"base"`
	GainAtLevel       int64  `json:"gainAtLevel"`
	ConstitutionDelta int64  `json:"constitutionDelta"`
}

type Summary struct {
	Maximum    int64         `json:"maximum"`
	Adjustment int64         `json:"adjustment"`
	Levels     []LevelResult `json:"levels"`
}

func conModifier(score int, policy ability.ScorePolicy) (int64, error) {
	if policy != ability.Standard && policy != ability.Homebrew {
		return 0, fmt.Errorf("unknown score policy: %d", policy)
	}
	if score > MaxInput || (policy == ability.Standard && score > 30) {
		return 0, fmt.Errorf("constitution out of range: %d", score)
	}
	mod, err := ability.Modifier(score)
	return int64(mod), err
}

func (l Level) base(index int, policy ability.ScorePolicy) (int64, error) {
	if strings.TrimSpace(l.ClassID) == "" || strings.TrimSpace(l.ClassID) != l.ClassID || len(l.ClassID) > 128 {
		return 0, fmt.Errorf("invalid class ID")
	}
	if policy == ability.Standard && l.HitDie != 6 && l.HitDie != 8 && l.HitDie != 10 && l.HitDie != 12 {
		return 0, fmt.Errorf("invalid standard hit die: %d", l.HitDie)
	}
	if _, err := (dice.Pool{Count: 1, Sides: l.HitDie}).Bounds(); err != nil {
		return 0, err
	}
	if (index == 0 && l.Mode != First && l.Mode != Manual) || (index > 0 && l.Mode == First) {
		return 0, fmt.Errorf("first-level mode does not match total level")
	}
	switch l.Mode {
	case First, Fixed:
		if l.Raw != 0 {
			return 0, fmt.Errorf("unexpected raw value for %s", l.Mode)
		}
		if l.Mode == First {
			return int64(l.HitDie), nil
		}
		return int64(l.HitDie/2 + 1), nil
	case Rolled:
		if l.Raw < 1 || l.Raw > l.HitDie {
			return 0, fmt.Errorf("roll outside hit die")
		}
	case Manual:
		if l.Raw < 1 || l.Raw > MaxInput {
			return 0, fmt.Errorf("manual base out of range")
		}
	default:
		return 0, fmt.Errorf("unknown gain mode: %s", l.Mode)
	}
	return int64(l.Raw), nil
}

// Maximum calculates the historic gains (minimum one at acquisition), then
// applies later Constitution differences and a separate resolved adjustment.
// A nonpositive final maximum is rejected; special HP-loss effects are separate.
// It never mutates the history or returns a partial result on failure.
func (h History) Maximum(currentCon int, policy ability.ScorePolicy, adjustment int) (Summary, error) {
	if len(h) < 1 || len(h) > 20 {
		return Summary{}, fmt.Errorf("history must contain 1–20 levels")
	}
	if adjustment < -MaxInput || adjustment > MaxInput {
		return Summary{}, fmt.Errorf("maximum HP adjustment out of range")
	}
	current, err := conModifier(currentCon, policy)
	if err != nil {
		return Summary{}, err
	}
	result := Summary{Maximum: int64(adjustment), Adjustment: int64(adjustment), Levels: make([]LevelResult, 0, len(h))}
	counts := make(map[string]int)
	hitDice := make(map[string]int)
	for i, l := range h {
		base, err := l.base(i, policy)
		if err != nil {
			return Summary{}, fmt.Errorf("level %d: %w", i+1, err)
		}
		historic, err := conModifier(l.Constitution, policy)
		if err != nil {
			return Summary{}, fmt.Errorf("level %d: %w", i+1, err)
		}
		if previous, ok := hitDice[l.ClassID]; ok && previous != l.HitDie {
			return Summary{}, fmt.Errorf("level %d: inconsistent class hit die", i+1)
		}
		hitDice[l.ClassID] = l.HitDie
		counts[l.ClassID]++
		gain := max(int64(1), base+historic)
		delta := current - historic
		result.Maximum += gain + delta
		result.Levels = append(result.Levels, LevelResult{CharacterLevel: i + 1, ClassID: l.ClassID, ClassLevel: counts[l.ClassID], Base: base, GainAtLevel: gain, ConstitutionDelta: delta})
	}
	if result.Maximum < 1 {
		return Summary{}, fmt.Errorf("maximum HP must be positive")
	}
	return result, nil
}

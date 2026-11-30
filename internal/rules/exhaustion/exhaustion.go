// Package exhaustion resolves the D&D exhaustion condition independently
// of persistent character state, rolls, and the rest transaction.
package exhaustion

import (
	"fmt"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type SpeedMode string

const (
	SpeedUnchanged SpeedMode = "unchanged"
	SpeedHalf      SpeedMode = "half"
	SpeedZero      SpeedMode = "zero"
)

// Impact describes modifiers, not a mutation of the character's base values.
// D20Penalty applies to actual d20 tests, not automatically to passive scores.
type Impact struct {
	CheckDisadvantage  bool
	AttackDisadvantage bool
	SaveDisadvantage   bool
	D20Penalty         int64
	Speed              SpeedMode
	SpeedPenalty       int64
	HalveMaximumHP     bool
	Terminal           bool
}

// Rule contains cumulative effects for levels 0 through 6, and the
// prerequisites for reducing exhaustion after a completed long rest.
type Rule struct {
	Levels                [7]Impact
	RestRequiresFoodDrink bool
}

type Policy struct {
	profile ruleset.Ref
	rule    Rule
	source  string
}

type Result struct {
	Profile ruleset.Ref
	Source  string
	Level   int
	Impact  Impact
}

func (p Policy) Profile() ruleset.Ref { return p.profile }
func (p Policy) Source() string       { return p.source }
func (p Policy) Rule() Rule           { return p.rule }

func PolicyForProfile(ref ruleset.Ref) (Policy, error) {
	if _, err := ruleset.Resolve(ref); err != nil {
		return Policy{}, err
	}
	var rule Rule
	switch ref.Edition {
	case ruleset.DnD2014:
		rule.RestRequiresFoodDrink = true
		for i := range rule.Levels {
			x := Impact{Speed: SpeedUnchanged}
			x.CheckDisadvantage = i >= 1
			x.AttackDisadvantage = i >= 3
			x.SaveDisadvantage = i >= 3
			x.HalveMaximumHP = i >= 4
			if i >= 5 {
				x.Speed = SpeedZero
			} else if i >= 2 {
				x.Speed = SpeedHalf
			}
			x.Terminal = i == 6
			rule.Levels[i] = x
		}
	case ruleset.DnD2024:
		for i := range rule.Levels {
			rule.Levels[i] = Impact{D20Penalty: -2 * int64(i), Speed: SpeedUnchanged, SpeedPenalty: 5 * int64(i), Terminal: i == 6}
		}
	default:
		// The development engine has no exhaustion semantics.
		return Policy{}, ruleset.ErrUnavailable
	}
	return Policy{profile: ref, rule: rule, source: "base"}, nil
}

func validateRule(rule Rule) error {
	if rule.Levels[0] != (Impact{Speed: SpeedUnchanged}) {
		return fmt.Errorf("level zero must have no exhaustion effects")
	}
	for i, x := range rule.Levels {
		if x.D20Penalty > 0 || x.D20Penalty < -1000000 || x.SpeedPenalty < 0 || x.SpeedPenalty > 1000000 {
			return fmt.Errorf("invalid exhaustion penalty at level %d", i)
		}
		switch x.Speed {
		case SpeedUnchanged, SpeedHalf, SpeedZero:
		default:
			return fmt.Errorf("unknown speed mode at level %d", i)
		}
		if x.Terminal != (i == 6) {
			return fmt.Errorf("invalid terminal level")
		}
	}
	return nil
}

func (p Policy) validate() error {
	base, err := PolicyForProfile(p.profile)
	if err != nil {
		return err
	}
	if strings.TrimSpace(p.source) != p.source || p.source == "" || len(p.source) > 256 {
		return fmt.Errorf("invalid exhaustion policy source")
	}
	if p.source == "base" && p.rule != base.rule {
		return fmt.Errorf("modified base exhaustion policy")
	}
	return validateRule(p.rule)
}

// WithRule allows a trusted caller to replace this bounded rule table.
// A second incompatible override is rejected rather than silently winning.
func (p Policy) WithRule(rule Rule, source string) (Policy, error) {
	if err := p.validate(); err != nil {
		return Policy{}, err
	}
	if source == "base" || (p.source != "base" && (p.source != source || p.rule != rule)) {
		return Policy{}, fmt.Errorf("conflicting exhaustion override")
	}
	next := Policy{profile: p.profile, rule: rule, source: source}
	if err := next.validate(); err != nil {
		return Policy{}, err
	}
	return next, nil
}

func Resolve(p Policy, level int) (Result, error) {
	if err := p.validate(); err != nil {
		return Result{}, err
	}
	if level < 0 || level >= len(p.rule.Levels) {
		return Result{}, fmt.Errorf("invalid exhaustion level")
	}
	return Result{Profile: p.profile, Source: p.source, Level: level, Impact: p.rule.Levels[level]}, nil
}

// SpeedAfterExhaustion transforms an already resolved nonnegative speed
// in feet. The caller must handle interactions with other movement rules.
func (r Result) SpeedAfterExhaustion(speed int64) (int64, error) {
	if speed < 0 || r.Impact.SpeedPenalty < 0 {
		return 0, fmt.Errorf("invalid speed")
	}
	switch r.Impact.Speed {
	case SpeedHalf:
		speed /= 2
	case SpeedZero:
		speed = 0
	case SpeedUnchanged:
	default:
		return 0, fmt.Errorf("unknown speed mode")
	}
	return max(int64(0), speed-r.Impact.SpeedPenalty), nil
}

// AfterLongRest only evaluates the exhaustion recovery rule. The trusted
// caller confirms a living creature and an eligible, completed long rest.
// It does not resolve other effects of rest or change persistent state.
func AfterLongRest(p Policy, level int, ate, drank bool) (Result, error) {
	before, err := Resolve(p, level)
	if err != nil {
		return Result{}, err
	}
	if before.Impact.Terminal {
		return Result{}, fmt.Errorf("terminal exhaustion requires life-state resolution")
	}
	if p.rule.RestRequiresFoodDrink && (!ate || !drank) {
		return before, nil
	}
	return Resolve(p, max(0, level-1))
}

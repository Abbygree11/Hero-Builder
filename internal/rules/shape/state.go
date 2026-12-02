package shape

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// State stores only the acquired 2024 forms and the active transformation.
// All maxima and statistics are derived from the edition-specific catalog.
type State struct {
	Known          []string `json:"known,omitempty"`
	ReplaceAllowed bool     `json:"replaceAllowed,omitempty"`
	Active         string   `json:"active,omitempty"`
	LegacyHP       int      `json:"legacyHp,omitempty"`
	Seconds        int64    `json:"seconds,omitempty"`
}

func Duration(level int) int64 {
	return int64(level/2) * 3600
}

func (s State) Validate(profile ruleset.Ref, level int) error {
	if len(s.Known) > KnownLimit(profile, level) || !slices.IsSorted(s.Known) {
		return fmt.Errorf("invalid known forms")
	}
	if s.ReplaceAllowed && (profile.Edition != ruleset.DnD2024 || level < 2) {
		return fmt.Errorf("form replacement unavailable")
	}
	for i, id := range s.Known {
		b, err := Lookup(profile, id)
		if err != nil || !Eligible(profile, level, b) || i > 0 && s.Known[i-1] == id {
			return fmt.Errorf("invalid known form %q", id)
		}
	}
	if s.Active == "" {
		if s.LegacyHP != 0 || s.Seconds != 0 {
			return fmt.Errorf("inactive form has runtime state")
		}
		return nil
	}
	b, err := Lookup(profile, s.Active)
	if err != nil || !Eligible(profile, level, b) || s.Seconds <= 0 || s.Seconds > Duration(level) {
		return fmt.Errorf("invalid active form")
	}
	if profile.Edition == ruleset.DnD2024 {
		if s.LegacyHP != 0 || !slices.Contains(s.Known, s.Active) {
			return fmt.Errorf("invalid modern active form")
		}
	} else if s.LegacyHP <= 0 || s.LegacyHP > b.HP {
		return fmt.Errorf("invalid legacy beast HP")
	}
	return nil
}

// Learn fills a newly acquired slot; replacement consumes the opportunity
// granted by a confirmed long rest. No pool or HP is modified here.
func (s State) Learn(profile ruleset.Ref, level int, id, replace string) (State, error) {
	if err := s.Validate(profile, level); err != nil {
		return State{}, err
	}
	b, err := Lookup(profile, id)
	if err != nil || !Eligible(profile, level, b) || KnownLimit(profile, level) == 0 || slices.Contains(s.Known, id) {
		return State{}, fmt.Errorf("form cannot be learned")
	}
	if s.Active != "" {
		return State{}, fmt.Errorf("revert before changing known forms")
	}
	s.Known = slices.Clone(s.Known)
	if replace != "" {
		i := slices.Index(s.Known, replace)
		if !s.ReplaceAllowed || i < 0 {
			return State{}, fmt.Errorf("replacement unavailable")
		}
		s.Known[i] = id
		s.ReplaceAllowed = false
	} else {
		if len(s.Known) >= KnownLimit(profile, level) {
			return State{}, fmt.Errorf("known form limit")
		}
		s.Known = append(s.Known, id)
	}
	slices.Sort(s.Known)
	return s, s.Validate(profile, level)
}

// Enter resolves a single form and returns the temporary HP grant (2024).
// The caller spends the edition's action and resource atomically.
func (s State) Enter(profile ruleset.Ref, level int, id string) (State, int, error) {
	if err := s.Validate(profile, level); err != nil {
		return State{}, 0, err
	}
	b, err := Lookup(profile, id)
	if err != nil || !Eligible(profile, level, b) || profile.Edition == ruleset.DnD2024 && !slices.Contains(s.Known, id) {
		return State{}, 0, fmt.Errorf("form unavailable")
	}
	s.Active, s.Seconds, s.LegacyHP = id, Duration(level), 0
	temporary := 0
	if profile.Edition == ruleset.DnD2014 {
		s.LegacyHP = b.HP
	} else {
		temporary = level
	}
	return s, temporary, s.Validate(profile, level)
}

func (s State) Revert() State {
	s.Active, s.Seconds, s.LegacyHP = "", 0, 0
	return s
}

func (s State) Advance(seconds int64) (State, error) {
	if seconds < 0 {
		return State{}, fmt.Errorf("invalid elapsed time")
	}
	if s.Active == "" {
		return s, nil
	}
	if seconds >= s.Seconds {
		return s.Revert(), nil
	}
	s.Seconds -= seconds
	return s, nil
}

// LegacyDamage assumes typed defenses and temporary HP have already been
// resolved. Only overflow reaches the original creature's HP.
func (s State) LegacyDamage(amount int64) (State, int64, error) {
	if amount < 0 || s.Active == "" || s.LegacyHP <= 0 {
		return State{}, 0, fmt.Errorf("invalid legacy form damage")
	}
	if amount < int64(s.LegacyHP) {
		s.LegacyHP -= int(amount)
		return s, 0, nil
	}
	return s.Revert(), amount - int64(s.LegacyHP), nil
}

func (s State) EffectiveScores(profile ruleset.Ref, original [6]int) ([6]int, error) {
	if s.Active == "" {
		return original, nil
	}
	b, err := Lookup(profile, s.Active)
	if err != nil {
		return [6]int{}, err
	}
	copy(original[:3], b.Scores[:3])
	return original, nil
}

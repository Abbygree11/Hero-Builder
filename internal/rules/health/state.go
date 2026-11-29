package health

import "fmt"

// State holds hit points during play. Temporary points are independent of Maximum.
type State struct {
	Maximum   int64 `json:"maximum"`
	Current   int64 `json:"current"`
	Temporary int64 `json:"temporary"`
}

func (s State) Validate() error {
	if s.Maximum < 1 || s.Current < 0 || s.Current > s.Maximum || s.Temporary < 0 {
		return fmt.Errorf("invalid hit point state: %+v", s)
	}
	return nil
}

// DamageResult preserves unabsorbed damage for later zero-HP rules.
type DamageResult struct {
	State         State `json:"state"`
	TemporaryLost int64 `json:"temporaryLost"`
	CurrentLost   int64 `json:"currentLost"`
	Excess        int64 `json:"excess"`
}

// Damage accepts an already resolved nonnegative damage amount.
func (s State) Damage(amount int64) (DamageResult, error) {
	if err := s.Validate(); err != nil {
		return DamageResult{}, err
	}
	if amount < 0 {
		return DamageResult{}, fmt.Errorf("negative damage: %d", amount)
	}
	temporary := min(amount, s.Temporary)
	remaining := amount - temporary
	current := min(remaining, s.Current)
	s.Temporary -= temporary
	s.Current -= current
	return DamageResult{State: s, TemporaryLost: temporary, CurrentLost: current, Excess: remaining - current}, nil
}

// Heal restores only current hit points, capped at Maximum.
func (s State) Heal(amount int64) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	if amount < 0 {
		return State{}, fmt.Errorf("negative healing: %d", amount)
	}
	s.Current += min(amount, s.Maximum-s.Current)
	return s, nil
}

type TemporaryChoice uint8

const (
	KeepTemporary TemporaryChoice = iota
	ReplaceTemporary
)

// GrantTemporary explicitly keeps or replaces existing temporary hit points.
func (s State) GrantTemporary(amount int64, choice TemporaryChoice) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	if amount < 0 {
		return State{}, fmt.Errorf("negative temporary HP: %d", amount)
	}
	switch choice {
	case KeepTemporary:
	case ReplaceTemporary:
		s.Temporary = amount
	default:
		return State{}, fmt.Errorf("unknown temporary HP choice: %d", choice)
	}
	return s, nil
}

type ResizeMode uint8

const (
	// ClampCurrent keeps current HP unless the new maximum is lower.
	ClampCurrent ResizeMode = iota
	// PreserveMissing explicitly preserves the number of missing HP, where possible.
	PreserveMissing
)

// Resize requires the caller to choose how the source affects current HP.
// It does not automatically infer a rule from a change in maximum.
func (s State) Resize(maximum int64, mode ResizeMode) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	if maximum < 1 {
		return State{}, fmt.Errorf("maximum HP must be positive")
	}
	switch mode {
	case ClampCurrent:
		s.Current = min(s.Current, maximum)
	case PreserveMissing:
		s.Current = max(int64(0), maximum-(s.Maximum-s.Current))
	default:
		return State{}, fmt.Errorf("unknown HP resize mode: %d", mode)
	}
	s.Maximum = maximum
	return s, nil
}

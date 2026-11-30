package health

import "fmt"

// LifeStatus represents a player character's abstract zero-HP game state.
// Other sources of the Unconscious condition are outside this model.
type LifeStatus string

const (
	ActiveLife   LifeStatus = "active"
	UnstableLife LifeStatus = "unstable"
	StableLife   LifeStatus = "stable"
	TerminalLife LifeStatus = "terminal"
)

type LifeState struct {
	HP        State
	Status    LifeStatus
	Successes int
	Failures  int
}

func (s LifeState) Validate() error {
	if err := s.HP.Validate(); err != nil {
		return err
	}
	if s.Successes < 0 || s.Successes > 2 || s.Failures < 0 || s.Failures > 2 {
		return fmt.Errorf("invalid death save counters")
	}
	if s.Status != UnstableLife && (s.Successes != 0 || s.Failures != 0) {
		return fmt.Errorf("unexpected death save counters")
	}
	switch s.Status {
	case ActiveLife:
		if s.HP.Current > 0 {
			return nil
		}
	case UnstableLife, StableLife, TerminalLife:
		if s.HP.Current == 0 {
			return nil
		}
	}
	return fmt.Errorf("inconsistent life status and hit points")
}

// BeginLifeState requires the caller to identify an already resolved status.
// No automatic inference is made from zero HP.
func BeginLifeState(hp State, status LifeStatus) (LifeState, error) {
	s := LifeState{HP: hp, Status: status}
	if err := s.Validate(); err != nil {
		return LifeState{}, err
	}
	return s, nil
}

// ResolveDeathSave uses a selected natural d20 and its resolved total.
// Advantage, bonuses, penalties and turn eligibility are determined upstream.
// The natural-face exceptions are independent of the modified total.
func (s LifeState) ResolveDeathSave(face int, total int64) (LifeState, error) {
	if err := s.Validate(); err != nil {
		return LifeState{}, err
	}
	if s.Status != UnstableLife || face < 1 || face > 20 {
		return LifeState{}, fmt.Errorf("death save not available or invalid d20")
	}
	switch {
	case face == 20:
		s.HP.Current = 1
		s.Status = ActiveLife
	case face == 1:
		s.Failures += 2
	case total >= 10:
		s.Successes++
	default:
		s.Failures++
	}
	if s.Failures >= 3 {
		s.Status = TerminalLife
	} else if s.Successes >= 3 {
		s.Status = StableLife
	}
	if s.Status != UnstableLife {
		s.Successes, s.Failures = 0, 0
	}
	return s, nil
}

// Stabilize applies a confirmed stabilization outcome, not a skill check.
func (s LifeState) Stabilize() (LifeState, error) {
	if err := s.Validate(); err != nil {
		return LifeState{}, err
	}
	if s.Status != UnstableLife && s.Status != StableLife {
		return LifeState{}, fmt.Errorf("stabilization not available")
	}
	s.Status = StableLife
	s.Successes, s.Failures = 0, 0
	return s, nil
}

// HealLife applies ordinary permitted healing. Resurrection is a separate rule.
func (s LifeState) HealLife(amount int64) (LifeState, error) {
	if err := s.Validate(); err != nil {
		return LifeState{}, err
	}
	if s.Status == TerminalLife {
		return LifeState{}, fmt.Errorf("ordinary healing not available")
	}
	hp, err := s.HP.Heal(amount)
	if err != nil {
		return LifeState{}, err
	}
	s.HP = hp
	if hp.Current > 0 {
		s.Status = ActiveLife
		s.Successes, s.Failures = 0, 0
	}
	return s, nil
}

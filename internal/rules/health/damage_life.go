package health

import "fmt"

type ZeroHPPolicy string

const (
	DeathSavesAtZero ZeroHPPolicy = "death_saves"
	DeathAtZero      ZeroHPPolicy = "death"
)

type LifeDamageResult struct {
	Life   LifeState
	Damage DamageResult
}

func (p ZeroHPPolicy) Validate() error {
	if p != DeathSavesAtZero && p != DeathAtZero {
		return fmt.Errorf("unknown zero HP policy")
	}
	return nil
}

// DamageLife applies the ordinary D&D zero-HP rules shared by the currently
// implemented editions. The caller chooses character-like death saves or
// ordinary monster death. It is not a nonlethal knockout or special survival
// feature. At zero HP with temporary HP the interaction is left to explicit
// adjudication rather than silently choosing a death-save interpretation.
func (s LifeState) DamageLife(amount int64, critical bool, policy ZeroHPPolicy) (LifeDamageResult, error) {
	if err := s.Validate(); err != nil {
		return LifeDamageResult{}, err
	}
	if err := policy.Validate(); err != nil {
		return LifeDamageResult{}, err
	}
	if amount < 0 || s.Status == TerminalLife || (policy == DeathAtZero && s.Status != ActiveLife) {
		return LifeDamageResult{}, fmt.Errorf("damage unavailable in this life state")
	}
	if amount > 0 && s.HP.Current == 0 && s.HP.Temporary > 0 {
		return LifeDamageResult{}, fmt.Errorf("damage at zero HP with temporary HP requires adjudication")
	}
	d, err := s.HP.Damage(amount)
	if err != nil {
		return LifeDamageResult{}, err
	}
	next := s
	next.HP = d.State
	switch {
	case amount == 0 || next.HP.Current > 0:
	case policy == DeathAtZero || d.Excess >= s.HP.Maximum:
		next.Status = TerminalLife
		next.Successes, next.Failures = 0, 0
	case s.HP.Current > 0:
		next.Status = UnstableLife
		next.Successes, next.Failures = 0, 0
	default:
		next.Status = UnstableLife
		next.Failures++
		if critical {
			next.Failures++
		}
		if next.Failures >= 3 {
			next.Status = TerminalLife
			next.Successes, next.Failures = 0, 0
		}
	}
	if err := next.Validate(); err != nil {
		return LifeDamageResult{}, err
	}
	return LifeDamageResult{Life: next, Damage: d}, nil
}

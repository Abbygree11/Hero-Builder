package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
)

// Conditions stores only condition metadata. HP remains canonical in Session.
type Conditions struct {
	Status     health.LifeStatus `json:"status"`
	Successes  int               `json:"successes"`
	Failures   int               `json:"failures"`
	Exhaustion int               `json:"exhaustion"`
}

func (c Conditions) Life(hp health.State) health.LifeState {
	return health.LifeState{HP: hp, Status: c.Status, Successes: c.Successes, Failures: c.Failures}
}

func (c Conditions) Validate(hp health.State) error {
	if c.Exhaustion < 0 || c.Exhaustion > 6 {
		return fmt.Errorf("invalid exhaustion level")
	}
	return c.Life(hp).Validate()
}

func (d *Document) applyLife(life health.LifeState) error {
	if err := life.Validate(); err != nil {
		return err
	}
	d.Session.HP = life.HP
	d.Conditions.Status = life.Status
	d.Conditions.Successes = life.Successes
	d.Conditions.Failures = life.Failures
	return nil
}

// SetManualHP records an owner-confirmed ordinary HP adjustment. An explicit
// transition to zero enters the unstable game state, not an inferred damage
// outcome. Terminal recovery and special zero-HP mechanics require other rules.
func (d *Document) SetManualHP(value int64) error {
	life, err := manualLifeHP(d.Conditions.Life(d.Session.HP), value)
	if err != nil {
		return err
	}
	return d.applyLife(life)
}

func manualLifeHP(life health.LifeState, value int64) (health.LifeState, error) {
	if err := life.Validate(); err != nil {
		return health.LifeState{}, err
	}
	if life.Status == health.TerminalLife {
		return health.LifeState{}, fmt.Errorf("ordinary HP edit unavailable in terminal state")
	}
	if value < 0 || value > life.HP.Maximum {
		return health.LifeState{}, fmt.Errorf("invalid current HP")
	}
	if value > 0 {
		life.Status = health.ActiveLife
		life.Successes, life.Failures = 0, 0
	} else if life.HP.Current > 0 {
		life.Status = health.UnstableLife
		life.Successes, life.Failures = 0, 0
	}
	life.HP.Current = value
	if err := life.Validate(); err != nil {
		return health.LifeState{}, err
	}
	return life, nil
}

func (d *Document) ConfirmDeathSave(face int, total int64) error {
	next, err := d.Conditions.Life(d.Session.HP).ResolveDeathSave(face, total)
	if err != nil {
		return err
	}
	return d.applyLife(next)
}

func (d *Document) ConfirmStabilization() error {
	next, err := d.Conditions.Life(d.Session.HP).Stabilize()
	if err != nil {
		return err
	}
	return d.applyLife(next)
}

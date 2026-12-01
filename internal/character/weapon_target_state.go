package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// WeaponTargetState is a trusted snapshot of one creature for the bounded
// attack transition. It does not create a durable NPC or character record.
// Defenses and the Constitution save request must already be resolved
// for this target and attack by the caller.
type WeaponTargetState struct {
	Profile     ruleset.Ref
	ID          string
	Target      WeaponTarget
	Life        health.LifeState
	ZeroHP      health.ZeroHPPolicy
	Speed       int
	Prone       bool
	ProneImmune bool
	Defenses    []damage.Defense
	ConSave     *roll.Request
}

func (s WeaponTargetState) Validate() error {
	if _, err := ruleset.Resolve(s.Profile); err != nil {
		return err
	}
	if s.Profile.Edition != ruleset.DnD2014 && s.Profile.Edition != ruleset.DnD2024 {
		return ruleset.ErrUnavailable
	}
	if !lifecycleID(s.ID) || !s.Target.Creature || s.Speed < 0 || s.Speed > 1000000 || s.Prone && s.ProneImmune {
		return fmt.Errorf("invalid creature target")
	}
	if err := s.Target.validate(); err != nil {
		return err
	}
	if err := s.Life.Validate(); err != nil {
		return err
	}
	if err := s.ZeroHP.Validate(); err != nil {
		return err
	}
	if s.ZeroHP == health.DeathAtZero && s.Life.Status != health.ActiveLife && s.Life.Status != health.TerminalLife {
		return fmt.Errorf("inconsistent monster zero-HP policy")
	}
	if err := damage.ValidateDefenses(s.Defenses); err != nil {
		return err
	}
	if s.ConSave != nil {
		if !s.ConSave.D20 {
			return fmt.Errorf("Constitution save requires a d20")
		}
		return s.ConSave.Validate()
	}
	return nil
}

func (s WeaponTargetState) clone() WeaponTargetState {
	s.Defenses = slices.Clone(s.Defenses)
	if s.ConSave != nil {
		q := *s.ConSave
		q.Terms = slices.Clone(q.Terms)
		for i := range q.Terms {
			if q.Terms[i].Dice != nil {
				p := *q.Terms[i].Dice
				q.Terms[i].Dice = &p
			}
		}
		s.ConSave = &q
	}
	return s
}

// TargetMasteryChoice is trusted contextual confirmation. PushFeet is a
// previously checked movement straight away from the attacker, not a map
// coordinate. The caller must commit that movement with the candidate.
type TargetMasteryChoice struct {
	EffectID      string
	AttackerProne bool
	PushFeet      int
	PushConfirmed bool
	ToppleFaces   *roll.Faces
}

type TargetWeaponResult struct {
	Attack         OwnedWeaponAttackResult
	Target         WeaponTargetState
	Timeline       MasteryTimeline
	Mitigation     *damage.Mitigated
	LifeDamage     *health.LifeDamageResult
	ToppleSave     *roll.Result
	PushFeet       int
	EffectiveSpeed int
}

// ExecuteOwnedWeaponAgainstTarget composes the existing trusted owned attack
// candidate, typed damage, life state and temporary effects. No state is
// committed here. In particular, failures never return a spent action or ammo.
// This ordinary own-turn slice accepts an initially active creature; attacks
// against unconscious creatures, reactions and map placement require a
// richer encounter context rather than silently using ordinary attack rules.
func ExecuteOwnedWeaponAgainstTarget(s SavedStarterBuild, turn action.State, c OwnedWeaponContext, t WeaponTargetState, timeline MasteryTimeline, choice WeaponResolutionChoice, dice WeaponResolutionDice, targetChoice TargetMasteryChoice) (TargetWeaponResult, error) {
	if err := t.Validate(); err != nil {
		return TargetWeaponResult{}, err
	}
	if err := timeline.Validate(); err != nil {
		return TargetWeaponResult{}, err
	}
	if t.Profile != turn.Profile || timeline.Profile != turn.Profile || s.Draft.Progression.Profile != turn.Profile || t.ID == turn.Actor || t.Life.Status != health.ActiveLife {
		return TargetWeaponResult{}, fmt.Errorf("incompatible target profile, identity or life state")
	}
	if targetChoice.PushFeet < 0 || targetChoice.PushFeet > 10 || (targetChoice.PushFeet > 0) != targetChoice.PushConfirmed || dice.RNG != nil && targetChoice.ToppleFaces != nil {
		return TargetWeaponResult{}, fmt.Errorf("invalid target effect confirmation")
	}
	factors, err := MasteryFactors(timeline, turn.Actor, t.ID)
	if err != nil {
		return TargetWeaponResult{}, err
	}
	c.Advantage = c.Advantage || factors.Advantage || t.Prone && c.Distance <= 5
	c.Disadvantage = c.Disadvantage || factors.Disadvantage || targetChoice.AttackerProne || t.Prone && c.Distance > 5
	attack, err := ExecuteSavedOwnedWeaponAttack(s, turn, c, t.Target, choice, dice)
	if err != nil {
		return TargetWeaponResult{}, err
	}
	next, err := ConsumeMasteryAttack(timeline, turn.Actor, t.ID)
	if err != nil {
		return TargetWeaponResult{}, err
	}
	out := TargetWeaponResult{Attack: attack, Target: t.clone(), Timeline: next}
	m := attack.Outcome.Mastery
	hit := attack.Outcome.Kind != inventory.AttackMiss
	amount, kind := int64(0), damage.Type("")
	if attack.Outcome.Damage != nil {
		amount, kind = attack.Outcome.Damage.Total, attack.Outcome.Damage.Type
	} else if m.Property == weapon.Graze {
		amount, kind = m.GrazeDamage, m.DamageType
	}
	if kind != "" {
		mitigated, err := damage.Mitigate(t.Profile, kind, amount, t.Defenses)
		if err != nil {
			return TargetWeaponResult{}, err
		}
		life, err := t.Life.DamageLife(mitigated.After, attack.Outcome.Kind == inventory.AttackCritical, t.ZeroHP)
		if err != nil {
			return TargetWeaponResult{}, err
		}
		out.Mitigation, out.LifeDamage, out.Target.Life = &mitigated, &life, life.Life
		amount = mitigated.After
	}
	// The zero-HP transition is already resolved. Do not start new ordinary
	// target effects against a creature now dead or unconscious in this slice.
	active := out.Target.Life.Status == health.ActiveLife
	topple := active && m.Property == weapon.Topple && !t.ProneImmune
	if !topple && targetChoice.ToppleFaces != nil {
		return TargetWeaponResult{}, fmt.Errorf("unexpected Topple saving throw")
	}
	if hit && active && targetChoice.PushFeet > m.PushMaxFeet {
		return TargetWeaponResult{}, fmt.Errorf("unavailable Push movement")
	}
	if active {
		switch m.Property {
		case weapon.Push:
			out.PushFeet = targetChoice.PushFeet
		case weapon.Topple:
			if topple {
				if t.ConSave == nil {
					return TargetWeaponResult{}, fmt.Errorf("target Constitution save is unresolved")
				}
				var save roll.Result
				if dice.RNG != nil {
					save, err = roll.Digital(*t.ConSave, dice.RNG)
				} else if targetChoice.ToppleFaces != nil {
					save, err = roll.Manual(*t.ConSave, *targetChoice.ToppleFaces)
				} else {
					return TargetWeaponResult{}, fmt.Errorf("Topple saving throw faces required")
				}
				if err != nil {
					return TargetWeaponResult{}, err
				}
				out.ToppleSave = &save
				if save.Total < int64(m.SaveDC) {
					out.Target.Prone = true
				}
			}
		case weapon.Sap, weapon.Slow, weapon.Vex:
			if !m.RequiresDamage || amount > 0 {
				out.Timeline, err = applyTimedMastery(out.Timeline, targetChoice.EffectID, turn.Actor, t.ID, m.Property)
				if err != nil {
					return TargetWeaponResult{}, err
				}
			}
		}
	}
	out.EffectiveSpeed, err = MasterySpeed(out.Timeline, t.ID, t.Speed)
	if err != nil {
		return TargetWeaponResult{}, err
	}
	if !active {
		out.EffectiveSpeed = 0
	}
	return out, nil
}

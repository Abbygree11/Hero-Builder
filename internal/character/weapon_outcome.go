package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/critical"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// WeaponTarget describes a trusted, hypothetical target. Size is required
// for a creature so Push never assumes an unknown size. UnknownAC permits a
// personal roll without target context, not a creature-state transition.
type WeaponTarget struct {
	AC        int64
	Creature  bool
	Size      string
	UnknownAC bool `json:"UnknownAC,omitempty"`
}

type WeaponResolutionChoice struct {
	ApplyStyle      bool
	UseMastery      bool
	TacticalReplace weapon.Mastery
}

type WeaponResolutionDice struct {
	Attack *roll.Faces
	Damage *WeaponDamageFaces
	RNG    roll.RNG
}

// MasteryCandidate is a typed consequence of a resolved weapon roll. It
// contains the information needed by a future target/turn transition, not
// an assertion that the target has already been moved, damaged or affected.
// RequiresDamage means positive damage actually dealt after mitigation.
type MasteryCandidate struct {
	Property               weapon.Mastery
	GrazeDamage            int64
	DamageType             damage.Type
	PushMaxFeet            int
	SpeedReduction         int
	NextAttackDisadvantage bool
	NextAttackAdvantage    bool
	SaveStat               check.Stat
	SaveDC                 int
	ConditionOnFailure     string
	RequiresDamage         bool
	Expires                string
}

type WeaponOutcome struct {
	Kind           inventory.AttackOutcomeKind
	Roll           roll.Result
	Damage         *WeaponDamageResult
	Mastery        MasteryCandidate
	Critical       critical.Result
	CunningStrikes []CunningStrikeCandidate    `json:",omitempty"`
}

func (t WeaponTarget) validate() error {
	if t.UnknownAC && (t.AC != 0 || t.Creature || t.Size != "") {
		return fmt.Errorf("unknown AC cannot include target details")
	}
	if t.AC < 0 || t.AC > 1000 || (t.Creature && !slices.Contains([]string{"tiny", "small", "medium", "large", "huge", "gargantuan"}, t.Size)) || (!t.Creature && t.Size != "") {
		return fmt.Errorf("invalid weapon target context")
	}
	return nil
}

func selectedMastery(p WeaponAttackPreview, c WeaponResolutionChoice) (weapon.Mastery, error) {
	if !c.UseMastery {
		if c.TacticalReplace != "" {
			return "", fmt.Errorf("replacement requires active mastery")
		}
		return "", nil
	}
	if p.Profile.Edition != ruleset.DnD2024 || p.Mastery == "" {
		return "", fmt.Errorf("weapon mastery is not acquired")
	}
	if c.TacticalReplace != "" {
		if !p.TacticalMaster || !slices.Contains([]weapon.Mastery{weapon.Push, weapon.Sap, weapon.Slow}, c.TacticalReplace) {
			return "", fmt.Errorf("invalid Tactical Master replacement")
		}
		return c.TacticalReplace, nil
	}
	return p.Mastery, nil
}

func masteryCandidate(p WeaponAttackPreview, m weapon.Mastery, t WeaponTarget, hit bool) MasteryCandidate {
	if !t.Creature || m == "" || m == weapon.Nick {
		return MasteryCandidate{}
	}
	if !hit {
		if m == weapon.Graze {
			return MasteryCandidate{Property: m, GrazeDamage: int64(max(0, p.AbilityModifier)), DamageType: p.Damage[0].Type}
		}
		return MasteryCandidate{}
	}
	out := MasteryCandidate{Property: m}
	switch m {
	case weapon.Push:
		if t.Size == "huge" || t.Size == "gargantuan" {
			return MasteryCandidate{}
		}
		out.PushMaxFeet = 10
	case weapon.Sap:
		out.NextAttackDisadvantage = true
		out.Expires = "start-of-attacker-next-turn"
	case weapon.Slow:
		out.SpeedReduction = 10
		out.RequiresDamage = true
		out.Expires = "start-of-attacker-next-turn"
	case weapon.Topple:
		out.SaveStat = check.CON
		out.SaveDC = 8 + p.CharacterPB + p.AbilityModifier
		out.ConditionOnFailure = "prone"
	case weapon.Vex:
		out.NextAttackAdvantage = true
		out.RequiresDamage = true
		out.Expires = "end-of-attacker-next-turn"
	default:
		return MasteryCandidate{}
	}
	return out
}

// ResolveBuilderWeaponAttack and ResolveSavedWeaponAttack derive the formula
// from pinned choices, never from a caller's editable preview. No target or
// turn state is changed by these numerical resolution functions.
func ResolveBuilderWeaponAttack(d BuilderDraft, q WeaponAttackRequest, t WeaponTarget, c WeaponResolutionChoice, input WeaponResolutionDice) (WeaponOutcome, error) {
	p, err := PreviewBuilderWeaponAttack(d, q)
	if err != nil {
		return WeaponOutcome{}, err
	}
	return resolveWeaponOutcome(p, t, c, input)
}

func ResolveSavedWeaponAttack(s SavedStarterBuild, q WeaponAttackRequest, t WeaponTarget, c WeaponResolutionChoice, input WeaponResolutionDice) (WeaponOutcome, error) {
	p, err := PreviewSavedWeaponAttack(s, q)
	if err != nil {
		return WeaponOutcome{}, err
	}
	return resolveWeaponOutcome(p, t, c, input)
}

func resolveWeaponOutcome(p WeaponAttackPreview, t WeaponTarget, c WeaponResolutionChoice, input WeaponResolutionDice) (WeaponOutcome, error) {
	if err := t.validate(); err != nil {
		return WeaponOutcome{}, err
	}
	m, err := selectedMastery(p, c)
	if err != nil {
		return WeaponOutcome{}, err
	}
	if (input.Attack == nil) == (input.RNG == nil) || input.RNG != nil && input.Damage != nil {
		return WeaponOutcome{}, fmt.Errorf("choose manual or digital weapon dice")
	}
	normal, err := NewWeaponDamagePlan(p, false, c.ApplyStyle)
	if err != nil {
		return WeaponOutcome{}, err
	}
	extra, err := NewWeaponDamagePlan(p, true, c.ApplyStyle)
	if err != nil {
		return WeaponOutcome{}, err
	}
	threshold, err := critical.Resolve(p.CriticalThreshold, nil, critical.Context{}, nil)
	if err != nil {
		return WeaponOutcome{}, err
	}
	out := WeaponOutcome{Kind: inventory.AttackMiss, Critical: threshold}
	if input.Attack != nil {
		out.Roll, err = roll.Manual(p.Roll, *input.Attack)
	} else {
		out.Roll, err = roll.Digital(p.Roll, input.RNG)
	}
	if err != nil {
		return WeaponOutcome{}, err
	}
	crit, err := threshold.IsCritical(out.Roll.Natural)
	if err != nil {
		return WeaponOutcome{}, err
	}
	plan := normal
	switch {
	case out.Roll.Natural == 1:
	case crit:
		out.Kind = inventory.AttackCritical
		plan = extra
	case t.UnknownAC:
		out.Kind = inventory.AttackUnresolved
	case out.Roll.Total >= t.AC:
		out.Kind = inventory.AttackHit
	}
	hit := out.Kind == inventory.AttackHit || out.Kind == inventory.AttackCritical
	// For a targetless roll, damage is hypothetical until the table resolves
	// the hit. Manual attack-only rolls may omit damage, even on a critical.
	if (hit || out.Kind == inventory.AttackUnresolved) && (!t.UnknownAC || input.RNG != nil || input.Damage != nil) {
		var d WeaponDamageResult
		if input.RNG != nil {
			d, err = plan.Digital(input.RNG)
		} else if input.Damage != nil {
			d, err = plan.Manual(*input.Damage)
		} else {
			return WeaponOutcome{}, fmt.Errorf("damage faces required on hit")
		}
		if err != nil {
			return WeaponOutcome{}, err
		}
		out.Damage = &d
	} else if input.Damage != nil {
		return WeaponOutcome{}, fmt.Errorf("unexpected weapon damage dice on miss")
	}
	out.Mastery = masteryCandidate(p, m, t, hit)
	if hit && out.Damage != nil {
		out.CunningStrikes = slices.Clone(p.CunningStrikes)
	}
	return out, nil
}

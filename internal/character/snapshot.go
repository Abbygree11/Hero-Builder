// Package character combines pure rules into a derived character snapshot.
package character

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/proficiency"
)

type Input struct {
	Base           ability.Scores
	Policy         ability.ScorePolicy
	History        health.History
	HPAdjustment   int
	Sources        []effect.Source
	External       map[string]bool
	Derived        []effect.DerivedFact
	Items          []inventory.Instance
	Equipment      inventory.Equipment
	ACBases        []armor.Base
	SelectedAC     string
	ACBonuses      []armor.Bonus
	Checks         []check.Request
	BaseCapacities map[string]int64
}
type AttackResult struct {
	ItemID   string
	AttackID string
	Formula  damage.Formula
}
type Snapshot struct {
	Level       int
	Proficiency int
	Facts       effect.FactResult
	Abilities   effect.Result
	Numeric     effect.NumericResult
	HP          health.Summary
	AC          armor.Result
	Checks      []check.Result
	Capacities  map[string]int64
	Attacks     []AttackResult
	itemDamage  starterItemDamage
}

// Stable IDs are scoped to an exact source/effect pair, without ambiguous separators.
func bonusID(c effect.NumericContribution) string {
	return fmt.Sprintf("effect:%x", sha256.Sum256([]byte(fmt.Sprintf("%d:%s%s", len(c.SourceID), c.SourceID, c.EffectID))))
}
func matches(q check.Request, stat check.Stat, t effect.Target) bool {
	switch q.Kind {
	case check.SkillCheck:
		return t == (effect.Target{Kind: effect.SkillBonus, ID: string(q.Skill)}) || t == (effect.Target{Kind: effect.AbilityCheckBonus, ID: string(stat)})
	case check.AbilityCheck:
		return t == (effect.Target{Kind: effect.AbilityCheckBonus, ID: string(stat)})
	case check.SavingThrow:
		return t == (effect.Target{Kind: effect.SaveBonus, ID: string(stat)})
	}
	return false
}

// Calculate never changes current HP or remaining uses, nor writes derived values
// into Input. Every error discards the entire snapshot.
func Calculate(in Input) (Snapshot, error) {
	level := len(in.History)
	pb, err := proficiency.Bonus(level)
	if err != nil {
		return Snapshot{}, err
	}
	facts, err := effect.ResolveFacts(in.External, in.Derived, in.Sources)
	if err != nil {
		return Snapshot{}, err
	}
	a, err := effect.ResolveAbilities(in.Base, in.Policy, in.Sources, facts.Values)
	if err != nil {
		return Snapshot{}, err
	}
	n, err := effect.ResolveNumeric(level, in.Sources, facts.Values)
	if err != nil {
		return Snapshot{}, err
	}
	out := Snapshot{Level: level, Proficiency: pb, Facts: facts, Abilities: a, Numeric: n, Capacities: make(map[string]int64, len(in.BaseCapacities))}
	if in.HPAdjustment < -health.MaxInput || in.HPAdjustment > health.MaxInput {
		return Snapshot{}, fmt.Errorf("invalid manual HP adjustment")
	}
	adj := int64(in.HPAdjustment) + n.Total(effect.Target{Kind: effect.MaximumHP})
	if adj < -health.MaxInput || adj > health.MaxInput {
		return Snapshot{}, fmt.Errorf("resolved HP adjustment out of range")
	}
	out.HP, err = in.History.Maximum(a.Scores.CON, in.Policy, int(adj))
	if err != nil {
		return Snapshot{}, err
	}
	ab := slices.Clone(in.ACBonuses)
	for _, c := range n.Contributions {
		if c.Target.Kind == effect.ArmorClass {
			ab = append(ab, armor.Bonus{ID: bonusID(c), Value: int(c.Value), Requirement: armor.AnyArmor})
		}
	}
	out.AC, err = in.Equipment.CalculateAC(in.Items, a.Scores, in.Policy, in.ACBases, in.SelectedAC, ab)
	if err != nil {
		return Snapshot{}, err
	}
	for _, q := range in.Checks {
		stat := q.Stat
		if q.Kind == check.SkillCheck && stat == "" {
			stat, err = check.DefaultStat(q.Skill)
			if err != nil {
				return Snapshot{}, err
			}
		}
		q.Bonuses = slices.Clone(q.Bonuses)
		for _, c := range n.Contributions {
			if matches(q, stat, c.Target) {
				q.Bonuses = append(q.Bonuses, check.Bonus{ID: bonusID(c), Name: c.SourceName, Value: int(c.Value)})
			}
		}
		r, e := check.Calculate(a.Scores, in.Policy, pb, q)
		if e != nil {
			return Snapshot{}, e
		}
		out.Checks = append(out.Checks, r)
	}
	for id, base := range in.BaseCapacities {
		if id == "" || strings.TrimSpace(id) != id || len(id) > 256 || base < 0 || base > 1000000000 {
			return Snapshot{}, fmt.Errorf("invalid base resource: %q", id)
		}
		capacity := base + n.Total(effect.Target{Kind: effect.ResourceCapacity, ID: id})
		if capacity < 0 {
			return Snapshot{}, fmt.Errorf("negative capacity: %q", id)
		}
		out.Capacities[id] = capacity
	}
	for _, c := range n.Contributions {
		if c.Target.Kind == effect.ResourceCapacity {
			if _, ok := out.Capacities[c.Target.ID]; !ok {
				return Snapshot{}, fmt.Errorf("unknown resource: %q", c.Target.ID)
			}
		}
	}
	for _, i := range in.Items {
		for _, attack := range i.Details.Attacks {
			f, e := i.Details.ResolveAttackDamage(attack.ID, &a.Scores, in.Policy)
			if e != nil {
				return Snapshot{}, e
			}
			out.Attacks = append(out.Attacks, AttackResult{ItemID: i.ID, AttackID: attack.ID, Formula: f})
		}
	}
	return out, nil
}

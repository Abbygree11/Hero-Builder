package effect

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
)

type TargetKind string

const (
	MaximumHP         TargetKind = "maximum_hp"
	ArmorClass        TargetKind = "armor_class"
	SkillBonus        TargetKind = "skill_bonus"
	SaveBonus         TargetKind = "save_bonus"
	AbilityCheckBonus TargetKind = "ability_check_bonus"
	ResourceCapacity  TargetKind = "resource_capacity"
	WeaponAttack      TargetKind = "weapon_attack"
	WeaponDamage      TargetKind = "weapon_damage"
	SpellAttack       TargetKind = "spell_attack"
	SpellDamage       TargetKind = "spell_damage"
	SpellSaveDC       TargetKind = "spell_save_dc"
	Initiative        TargetKind = "initiative"
)

// Target identifies exactly one numerical field. ID is local to the target kind.
type Target struct {
	Kind TargetKind `json:"kind"`
	ID   string     `json:"id,omitempty"`
}

func (t Target) validate() error {
	switch t.Kind {
	case MaximumHP, ArmorClass, WeaponAttack, WeaponDamage, SpellAttack, SpellDamage, SpellSaveDC, Initiative:
		if t.ID == "" {
			return nil
		}
	case SkillBonus:
		if _, err := check.DefaultStat(check.Skill(t.ID)); err == nil {
			return nil
		}
	case SaveBonus, AbilityCheckBonus:
		switch Stat(t.ID) {
		case STR, DEX, CON, INT, WIS, CHA:
			return nil
		}
	case ResourceCapacity:
		if validID(t.ID) {
			return nil
		}
	}
	return fmt.Errorf("invalid numeric target: %s/%s", t.Kind, t.ID)
}

// NumericEffect is an additive expression Fixed + PerLevel * total character level.
type NumericEffect struct {
	ID        string         `json:"id"`
	Target    Target         `json:"target"`
	Fixed     int            `json:"fixed,omitempty"`
	PerLevel  int            `json:"perLevel,omitempty"`
	Condition string         `json:"condition,omitempty"`
	Group     string         `json:"group,omitempty"`
	When      *FactCondition `json:"when,omitempty"`
}

func (e NumericEffect) validate() error {
	if !validID(e.ID) || (e.Fixed == 0 && e.PerLevel == 0) || e.Fixed < -1000 || e.Fixed > 1000 || e.PerLevel < -1000 || e.PerLevel > 1000 || (e.Condition != "" && !validID(e.Condition)) {
		return fmt.Errorf("invalid numeric effect: %q", e.ID)
	}
	if err := validateActivation(e.Group, e.When); err != nil {
		return err
	}
	return e.Target.validate()
}

// Validate all fields even when a source or effect is currently inactive.
func validateSources(sources []Source) error {
	if len(sources) > 100 {
		return fmt.Errorf("too many sources")
	}
	seen := map[string]bool{}
	for _, s := range sources {
		if !validID(s.ID) || seen[s.ID] || strings.TrimSpace(s.Name) == "" || len(s.Name) > 512 || !s.Kind.valid() || len(s.Effects) > 100 || len(s.Bonuses) > 100 || len(s.Effects)+len(s.Bonuses) > 100 {
			return fmt.Errorf("invalid or duplicate source: %q", s.ID)
		}
		seen[s.ID] = true
		ids := map[string]bool{}
		for _, e := range s.Effects {
			if err := e.validate(); err != nil {
				return err
			}
			if ids[e.ID] {
				return fmt.Errorf("duplicate effect: %s/%s", s.ID, e.ID)
			}
			ids[e.ID] = true
		}
		for _, e := range s.Bonuses {
			if err := e.validate(); err != nil {
				return err
			}
			if ids[e.ID] {
				return fmt.Errorf("duplicate effect: %s/%s", s.ID, e.ID)
			}
			ids[e.ID] = true
		}
	}
	return nil
}

type NumericContribution struct {
	SourceID   string `json:"sourceId"`
	SourceName string `json:"sourceName"`
	EffectID   string `json:"effectId"`
	Target     Target `json:"target"`
	Fixed      int    `json:"fixed"`
	PerLevel   int    `json:"perLevel"`
	Value      int64  `json:"value"`
}
type NumericResult struct {
	Level         int                   `json:"level"`
	Contributions []NumericContribution `json:"contributions"`
}

// Total returns the signed adjustment to a specific target, not its final value.
func (r NumericResult) Total(target Target) int64 {
	var total int64
	for _, c := range r.Contributions {
		if c.Target == target {
			total += c.Value
		}
	}
	return total
}

// ResolveNumeric recomputes independent additions from owned sources. Conditions
// are caller-provided facts. Explicit exclusive groups reject active conflicts.
func ResolveNumeric(level int, sources []Source, facts map[string]bool) (NumericResult, error) {
	if level < 1 || level > 20 {
		return NumericResult{}, fmt.Errorf("character level must be 1–20")
	}
	if err := validateSources(sources); err != nil {
		return NumericResult{}, err
	}
	out := NumericResult{Level: level, Contributions: make([]NumericContribution, 0)}
	groups := map[groupKey[Target]]string{}
	for _, s := range sources {
		for _, e := range s.Bonuses {
			if !activeCondition(e.Condition, e.When, facts) {
				continue
			}
			if err := claimGroup(groups, e.Target, e.Group, s.ID+"/"+e.ID); err != nil {
				return NumericResult{}, err
			}
			out.Contributions = append(out.Contributions, NumericContribution{SourceID: s.ID, SourceName: s.Name, EffectID: e.ID, Target: e.Target, Fixed: e.Fixed, PerLevel: e.PerLevel, Value: int64(e.Fixed) + int64(e.PerLevel)*int64(level)})
		}
	}
	sort.Slice(out.Contributions, func(i, j int) bool {
		a, b := out.Contributions[i], out.Contributions[j]
		if a.SourceID != b.SourceID {
			return a.SourceID < b.SourceID
		}
		return a.EffectID < b.EffectID
	})
	return out, nil
}

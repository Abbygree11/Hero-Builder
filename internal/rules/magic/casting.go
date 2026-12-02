package magic

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Quantity is one simple scalable result (dice count, target count, etc.).
// Zero means no numeric quantity; complex formulas belong to later families.
// Tier increments apply only to cantrips, and slot increments only to leveled spells.
type Quantity struct {
	Base    int
	PerSlot int
	At5     int
	At11    int
	At17    int
}

// Grant identifies one trusted acquired/prepared class spell. The caller must
// establish actual spell-list membership, availability, and definition version.
// Two grants of the same spell may have different class abilities.
type Grant struct {
	ID        string
	SpellID   string
	ClassID   string
	Profile   ruleset.Ref
	BaseLevel int
	Quantity  Quantity
}

type Option struct {
	PoolID    string
	CastLevel int
	Remaining int64
	Quantity  int
}

type Preview struct {
	GrantID string
	SpellID string
	Ability check.Stat
	Options []Option
}

func validID(s string) bool {
	return s != "" && strings.TrimSpace(s) == s && len(s) <= 256
}

func (q Quantity) validate(baseLevel int) error {
	for _, v := range []int{q.Base, q.PerSlot, q.At5, q.At11, q.At17} {
		if v < 0 || v > 1000 {
			return fmt.Errorf("invalid spell quantity")
		}
	}
	if baseLevel == 0 && q.PerSlot != 0 || baseLevel > 0 && (q.At5 != 0 || q.At11 != 0 || q.At17 != 0) {
		return fmt.Errorf("incompatible spell scaling")
	}
	return nil
}

func (q Quantity) resolve(baseLevel, castLevel, characterLevel int) int {
	if baseLevel > 0 {
		return q.Base + (castLevel-baseLevel)*q.PerSlot
	}
	out := q.Base
	if characterLevel >= 5 {
		out += q.At5
	}
	if characterLevel >= 11 {
		out += q.At11
	}
	if characterLevel >= 17 {
		out += q.At17
	}
	return out
}

// validatePools compares only the magic subset: other resources remain outside
// this API. Capacity and recovery rules cannot be supplied by an untrusted client.
func validatePools(layout Layout, pools []resource.Recoverable) (map[string]resource.State, error) {
	expected := InitialPools(layout)
	if len(expected) != len(pools) {
		return nil, fmt.Errorf("magic pool set differs from class progression")
	}
	want := make(map[string]resource.Recoverable, len(expected))
	for _, p := range expected {
		want[p.Pool.Definition.ID] = p
	}
	states := make(map[string]resource.State, len(pools))
	for _, p := range pools {
		id := p.Pool.Definition.ID
		e, ok := want[id]
		if !ok || p.Pool.Definition != e.Pool.Definition || p.Pool.State.Capacity != e.Pool.State.Capacity || !reflect.DeepEqual(p.Rules, e.Rules) {
			return nil, fmt.Errorf("unexpected magic pool definition: %q", id)
		}
		if _, exists := states[id]; exists {
			return nil, fmt.Errorf("duplicate magic pool")
		}
		if err := p.Pool.Validate(); err != nil {
			return nil, err
		}
		states[id] = p.Pool.State
	}
	return states, nil
}

// PreviewCast returns eligible available pool choices, or an empty list if no
// compatible slot remains. It never mutates balances, or grants higher-level
// spell access solely because multiclass slots exist.
func PreviewCast(profile ruleset.Ref, classes []ClassLevel, rounding RoundingPolicy, grant Grant, pools []resource.Recoverable) (Preview, error) {
	layout, err := ResolveSlots(profile, classes, rounding)
	if err != nil {
		return Preview{}, err
	}
	if grant.Profile != profile || !validID(grant.ID) || !validID(grant.SpellID) || !validID(grant.ClassID) || grant.BaseLevel < 0 || grant.BaseLevel > 9 {
		return Preview{}, fmt.Errorf("invalid spell grant")
	}
	if err := grant.Quantity.validate(grant.BaseLevel); err != nil {
		return Preview{}, err
	}
	var access *ClassAccess
	for _, c := range layout.Classes {
		if c.ClassID == grant.ClassID {
			copy := c
			access = &copy
			break
		}
	}
	if access == nil || grant.BaseLevel > access.MaxSpellLevel {
		return Preview{}, fmt.Errorf("spell not available at source class level")
	}
	layout, err = layoutWithCreatedSlots(layout, classes, pools)
	if err != nil {
		return Preview{}, err
	}
	states, err := validatePools(layout, pools)
	if err != nil {
		return Preview{}, err
	}
	out := Preview{GrantID: grant.ID, SpellID: grant.SpellID, Ability: access.Ability}
	if grant.BaseLevel == 0 {
		out.Options = []Option{{Quantity: grant.Quantity.resolve(0, 0, layout.CharacterLevel)}}
		return out, nil
	}
	for _, p := range layout.Pools {
		if p.Level >= grant.BaseLevel && states[p.ID].Remaining > 0 {
			out.Options = append(out.Options, Option{PoolID: p.ID, CastLevel: p.Level, Remaining: states[p.ID].Remaining, Quantity: grant.Quantity.resolve(grant.BaseLevel, p.Level, layout.CharacterLevel)})
		}
	}
	return out, nil
}

// SpendCast recomputes availability and consumes exactly one selected slot (or
// none for a cantrip). It returns independent balances, not a transaction.
// Action economy, components, targets and revision checks remain upstream.
func SpendCast(profile ruleset.Ref, classes []ClassLevel, rounding RoundingPolicy, grant Grant, pools []resource.Recoverable, poolID string) ([]resource.Recoverable, Option, error) {
	preview, err := PreviewCast(profile, classes, rounding, grant, pools)
	if err != nil {
		return nil, Option{}, err
	}
	for _, option := range preview.Options {
		if option.PoolID != poolID {
			continue
		}
		next := slices.Clone(pools)
		for i := range next {
			next[i].Rules = slices.Clone(next[i].Rules)
			if poolID != "" && next[i].Pool.Definition.ID == poolID {
				next[i].Pool.State, err = next[i].Pool.State.Spend(1)
				if err != nil {
					return nil, Option{}, err
				}
			}
		}
		return next, option, nil
	}
	return nil, Option{}, fmt.Errorf("selected spell slot not available")
}

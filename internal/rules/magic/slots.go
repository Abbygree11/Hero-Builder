// Package magic calculates the ordinary spellcasting and Pact Magic pools.
// It implements a bounded subset for planned D&D profiles, not an enabled engine.
package magic

import (
	"fmt"
	"strconv"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type ClassLevel struct {
	ClassID    string
	Level      int
	SubclassID string
}

// RoundingPolicy resolves the ambiguous interpretation when several classes
// of the same fractional progression have nonzero remainders.
type RoundingPolicy string

const (
	ByGroup RoundingPolicy = "by_group"
	ByClass RoundingPolicy = "by_class"
)

type ClassAccess struct {
	ClassID       string
	Ability       check.Stat
	MaxSpellLevel int
	Pact          bool
}

type PoolSpec struct {
	ID       string
	Kind     resource.Kind
	Level    int
	Capacity int64
}

type Layout struct {
	Profile              ruleset.Ref
	CharacterLevel       int
	EffectiveCasterLevel int
	Classes              []ClassAccess
	Pools                []PoolSpec
}

// Rows are indexed by effective full-caster level, including zero.
var slots = [21][9]int64{
	{},
	{2},
	{3},
	{4, 2},
	{4, 3},
	{4, 3, 2},
	{4, 3, 3},
	{4, 3, 3, 1},
	{4, 3, 3, 2},
	{4, 3, 3, 3, 1},
	{4, 3, 3, 3, 2},
	{4, 3, 3, 3, 2, 1},
	{4, 3, 3, 3, 2, 1},
	{4, 3, 3, 3, 2, 1, 1},
	{4, 3, 3, 3, 2, 1, 1},
	{4, 3, 3, 3, 2, 1, 1, 1},
	{4, 3, 3, 3, 2, 1, 1, 1},
	{4, 3, 3, 3, 2, 1, 1, 1, 1},
	{4, 3, 3, 3, 3, 1, 1, 1, 1},
	{4, 3, 3, 3, 3, 2, 1, 1, 1},
	{4, 3, 3, 3, 3, 2, 2, 1, 1},
}

// progression returns the denominator of a class's Spellcasting progression,
// or zero for noncasters and Pact Magic. It does not validate class selection.
func progression(c ClassLevel, modern bool) (int, check.Stat, error) {
	switch c.ClassID {
	case "bard", "sorcerer":
		return 1, check.CHA, nil
	case "cleric", "druid":
		return 1, check.WIS, nil
	case "wizard":
		return 1, check.INT, nil
	case "paladin", "ranger":
		if c.Level < 2 && !modern {
			return 0, "", nil
		}
		if c.ClassID == "paladin" {
			return 2, check.CHA, nil
		}
		return 2, check.WIS, nil
	case "fighter":
		if c.SubclassID == "eldritch-knight" {
			if c.Level < 3 {
				return 0, "", fmt.Errorf("subclass not yet available")
			}
			return 3, check.INT, nil
		}
	case "rogue":
		if c.SubclassID == "arcane-trickster" {
			if c.Level < 3 {
				return 0, "", fmt.Errorf("subclass not yet available")
			}
			return 3, check.INT, nil
		}
	case "warlock", "barbarian", "monk":
	default:
		return 0, "", fmt.Errorf("unsupported class: %q", c.ClassID)
	}
	if c.SubclassID == "eldritch-knight" || c.SubclassID == "arcane-trickster" {
		return 0, "", fmt.Errorf("subclass belongs to another class")
	}
	return 0, "", nil
}

func highest(row [9]int64) int {
	for i := len(row) - 1; i >= 0; i-- {
		if row[i] > 0 {
			return i + 1
		}
	}
	return 0
}

func pact(level int) PoolSpec {
	count := int64(2)
	switch {
	case level == 1:
		count = 1
	case level >= 17:
		count = 4
	case level >= 11:
		count = 3
	}
	return PoolSpec{ID: "magic:pact", Kind: resource.PactSlot, Level: min(5, (level+1)/2), Capacity: count}
}

// ResolveSlots derives capacities from actual class levels. Rounding may be
// omitted only if both interpretations produce the same multiclass result.
// One Spellcasting feature uses its single-class progression, even alongside Pact Magic.
func ResolveSlots(profile ruleset.Ref, classes []ClassLevel, rounding RoundingPolicy) (Layout, error) {
	if _, err := ruleset.Resolve(profile); err != nil {
		return Layout{}, err
	}
	if profile.Edition != ruleset.DnD2014 && profile.Edition != ruleset.DnD2024 {
		return Layout{}, ruleset.ErrUnavailable
	}
	if len(classes) == 0 || len(classes) > 20 || rounding != "" && rounding != ByGroup && rounding != ByClass {
		return Layout{}, fmt.Errorf("invalid class progression or rounding policy")
	}
	modern := profile.Edition == ruleset.DnD2024
	out := Layout{Profile: profile}
	seen := map[string]bool{}
	full, half, third, perClass, casters, single := 0, 0, 0, 0, 0, 0
	var pactPool *PoolSpec
	for _, c := range classes {
		if c.Level < 1 || c.Level > 20 || seen[c.ClassID] || out.CharacterLevel+c.Level > 20 {
			return Layout{}, fmt.Errorf("invalid or duplicate class level")
		}
		seen[c.ClassID] = true
		out.CharacterLevel += c.Level
		if c.SubclassID == "eldritch-knight" && c.ClassID != "fighter" || c.SubclassID == "arcane-trickster" && c.ClassID != "rogue" {
			return Layout{}, fmt.Errorf("subclass belongs to another class")
		}
		denominator, ability, err := progression(c, modern)
		if err != nil {
			return Layout{}, err
		}
		if c.ClassID == "warlock" {
			p := pact(c.Level)
			pactPool = &p
			out.Classes = append(out.Classes, ClassAccess{ClassID: c.ClassID, Ability: check.CHA, MaxSpellLevel: p.Level, Pact: true})
		}
		if denominator == 0 {
			continue
		}
		casters++
		single = (c.Level + denominator - 1) / denominator
		out.Classes = append(out.Classes, ClassAccess{ClassID: c.ClassID, Ability: ability, MaxSpellLevel: highest(slots[single])})
		switch denominator {
		case 1:
			full += c.Level
			perClass += c.Level
		case 2:
			half += c.Level
			if modern {
				perClass += (c.Level + 1) / 2
			} else {
				perClass += c.Level / 2
			}
		case 3:
			third += c.Level
			perClass += c.Level / 3
		}
	}
	group := full + half/2 + third/3
	if modern {
		group = full + (half+1)/2 + third/3
	}
	switch casters {
	case 0:
	case 1:
		out.EffectiveCasterLevel = single
	default:
		if group != perClass && rounding == "" {
			return Layout{}, fmt.Errorf("fractional multiclass rounding policy required")
		}
		out.EffectiveCasterLevel = group
		if rounding == ByClass {
			out.EffectiveCasterLevel = perClass
		}
	}
	for i, cap := range slots[out.EffectiveCasterLevel] {
		if cap > 0 {
			out.Pools = append(out.Pools, PoolSpec{ID: "magic:slot:" + strconv.Itoa(i+1), Kind: resource.SpellSlot, Level: i + 1, Capacity: cap})
		}
	}
	if pactPool != nil {
		out.Pools = append(out.Pools, *pactPool)
	}
	return out, nil
}

// InitialPools creates independent ordinary/pact resources with existing
// resource recovery semantics. It is for new state, never a refill on load.
func InitialPools(layout Layout) []resource.Recoverable {
	out := make([]resource.Recoverable, 0, len(layout.Pools))
	for _, p := range layout.Pools {
		if level := CreatedSlotLevel(p.ID); level > 0 {
			out = append(out, CreatedSlotPool(level, p.Capacity))
			continue
		}
		source := "spellcasting"
		rules := []resource.RecoveryRule{{Event: resource.LongRest, Mode: resource.FullRecovery}}
		if p.Kind == resource.PactSlot {
			source = "pact-magic"
			rules = append(rules, resource.RecoveryRule{Event: resource.ShortRest, Mode: resource.FullRecovery})
		}
		out = append(out, resource.Recoverable{
			Pool: resource.Pool{
				Definition: resource.Definition{ID: p.ID, SourceID: source, Name: "Slot " + strconv.Itoa(p.Level), Kind: p.Kind},
				State:      resource.State{Capacity: p.Capacity, Remaining: p.Capacity},
			},
			Rules: rules,
		})
	}
	return out
}

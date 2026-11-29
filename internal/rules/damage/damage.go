// Package damage describes typed, resolved additive damage formulas.
package damage

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
)

type Type string

const (
	Acid          Type = "acid"
	Bludgeoning   Type = "bludgeoning"
	Cold          Type = "cold"
	Fire          Type = "fire"
	Force         Type = "force"
	Lightning     Type = "lightning"
	Necrotic      Type = "necrotic"
	Piercing      Type = "piercing"
	Poison        Type = "poison"
	Psychic       Type = "psychic"
	Radiant       Type = "radiant"
	Slashing      Type = "slashing"
	Thunder       Type = "thunder"
	MaxComponents      = 100
	MaxFlat            = 1000000
)

func (t Type) valid() bool {
	switch t {
	case Acid, Bludgeoning, Cold, Fire, Force, Lightning, Necrotic, Piercing, Poison, Psychic, Radiant, Slashing, Thunder:
		return true
	default:
		return false
	}
}

// Component contains a dice pool (optional) and a resolved flat modifier.
// A flat modifier belongs to exactly one damage type.
type Component struct {
	Type Type       `json:"type"`
	Dice *dice.Pool `json:"dice,omitempty"`
	Flat int        `json:"flat"`
}

type Formula []Component

// Summary holds raw arithmetic bounds before damage floors or target effects.
type Summary struct {
	Total  dice.Bounds          `json:"total"`
	ByType map[Type]dice.Bounds `json:"byType"`
}

func add(a, b dice.Bounds) dice.Bounds {
	return dice.Bounds{Min: a.Min + b.Min, Max: a.Max + b.Max, MeanTwice: a.MeanTwice + b.MeanTwice}
}

// Summarize validates every component and returns no partial result on error.
// It does not roll dice or apply critical hits, resistances or damage floors.
func (f Formula) Summarize() (Summary, error) {
	if len(f) < 1 || len(f) > MaxComponents {
		return Summary{}, fmt.Errorf("invalid damage component count: %d", len(f))
	}
	result := Summary{ByType: make(map[Type]dice.Bounds)}
	for i, c := range f {
		if !c.Type.valid() || c.Flat < -MaxFlat || c.Flat > MaxFlat {
			return Summary{}, fmt.Errorf("invalid damage component %d", i)
		}
		var b dice.Bounds
		if c.Dice != nil {
			var err error
			b, err = c.Dice.Bounds()
			if err != nil {
				return Summary{}, fmt.Errorf("damage component %d: %w", i, err)
			}
		}
		flat := int64(c.Flat)
		b = add(b, dice.Bounds{Min: flat, Max: flat, MeanTwice: 2 * flat})
		result.Total = add(result.Total, b)
		result.ByType[c.Type] = add(result.ByType[c.Type], b)
	}
	return result, nil
}

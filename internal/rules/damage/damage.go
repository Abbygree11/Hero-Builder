// Package damage describes typed additive damage formulas.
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

// Component contains optional dice, a flat modifier and an optional ability term.
// A flat modifier belongs to exactly one damage type.
type Component struct {
	Type    Type         `json:"type"`
	Dice    *dice.Pool   `json:"dice,omitempty"`
	Flat    int          `json:"flat"`
	Ability *AbilityTerm `json:"ability,omitempty"`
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
	if err := f.Validate(); err != nil {
		return Summary{}, err
	}
	result := Summary{ByType: make(map[Type]dice.Bounds)}
	for i, c := range f {
		if c.Ability != nil {
			return Summary{}, fmt.Errorf("damage component %d requires resolution", i)
		}
		var b dice.Bounds
		if c.Dice != nil {
			b, _ = c.Dice.Bounds() // Validated above.
		}
		flat := int64(c.Flat)
		b = add(b, dice.Bounds{Min: flat, Max: flat, MeanTwice: 2 * flat})
		result.Total = add(result.Total, b)
		result.ByType[c.Type] = add(result.ByType[c.Type], b)
	}
	return result, nil
}

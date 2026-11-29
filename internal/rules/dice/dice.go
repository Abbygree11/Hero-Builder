// Package dice calculates exact bounds for independent fair dice.
package dice

import "fmt"

// MaxCount and MaxSides are technical limits, not campaign rules.
const (
	MaxCount = 1000
	MaxSides = 1000
)

// Pool describes Count independent uniform dice with Sides faces.
type Pool struct {
	Count int `json:"count"`
	Sides int `json:"sides"`
}

// Bounds describes the raw sum, with twice the mean stored exactly.
type Bounds struct {
	Min       int64 `json:"min"`
	Max       int64 `json:"max"`
	MeanTwice int64 `json:"meanTwice"`
}

func (p Pool) Bounds() (Bounds, error) {
	if p.Count < 1 || p.Count > MaxCount || p.Sides < 2 || p.Sides > MaxSides {
		return Bounds{}, fmt.Errorf("invalid dice pool: %dd%d", p.Count, p.Sides)
	}
	n, s := int64(p.Count), int64(p.Sides)
	return Bounds{Min: n, Max: n * s, MeanTwice: n * (s + 1)}, nil
}

// Package roll resolves manual and digital dice using identical arithmetic.
package roll

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
)

type Source string

const (
	ManualSource  Source = "manual"
	DigitalSource Source = "digital"
	MaxTerms             = 128
	MaxDice              = 10000
	MaxFlat              = 1000000
)

type RNG func(sides int) (int, error)
type Term struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Flat     int64      `json:"flat"`
	Dice     *dice.Pool `json:"dice,omitempty"`
	Subtract bool       `json:"subtract,omitempty"`
}
type Request struct {
	D20          bool   `json:"d20"`
	Advantage    bool   `json:"advantage"`
	Disadvantage bool   `json:"disadvantage"`
	Terms        []Term `json:"terms,omitempty"`
	MinimumD20   int    `json:"minimumD20,omitempty"`
	MinimumTotal int    `json:"minimumTotal,omitempty"`
}
type Faces struct {
	D20   []int            `json:"d20,omitempty"`
	Terms map[string][]int `json:"terms,omitempty"`
}
type TermResult struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Flat     int64  `json:"flat"`
	Sides    int    `json:"sides,omitempty"`
	Faces    []int  `json:"faces,omitempty"`
	Subtract bool   `json:"subtract,omitempty"`
	Value    int64  `json:"value"`
}
type Result struct {
	Source                 Source       `json:"source"`
	Advantage              bool         `json:"advantage"`
	Disadvantage           bool         `json:"disadvantage"`
	D20                    []int        `json:"d20,omitempty"`
	Selected               int          `json:"selected"`
	Natural                int          `json:"natural,omitempty"`
	EffectiveD20           int          `json:"effectiveD20,omitempty"`
	MinimumTotalAdjustment int64        `json:"minimumTotalAdjustment,omitempty"`
	Terms                  []TermResult `json:"terms,omitempty"`
	Total                  int64        `json:"total"`
}

func (q Request) d20Count() int {
	if !q.D20 {
		return 0
	}
	if q.Advantage != q.Disadvantage {
		return 2
	}
	return 1
}
func (q Request) Validate() error {
	if q.MinimumD20 < 0 || q.MinimumD20 > 20 || q.MinimumD20 != 0 && !q.D20 {
		return fmt.Errorf("invalid d20 minimum")
	}
	if q.MinimumTotal < 0 || q.MinimumTotal > MaxFlat || q.MinimumTotal != 0 && !q.D20 {
		return fmt.Errorf("invalid total minimum")
	}
	if (!q.D20 && (q.Advantage || q.Disadvantage || len(q.Terms) == 0)) || len(q.Terms) > MaxTerms {
		return fmt.Errorf("invalid roll request")
	}
	seen := map[string]bool{}
	count := q.d20Count()
	for _, t := range q.Terms {
		if t.ID == "" || strings.TrimSpace(t.ID) != t.ID || len(t.ID) > 256 || seen[t.ID] || strings.TrimSpace(t.Name) == "" || len(t.Name) > 512 || t.Flat < -MaxFlat || t.Flat > MaxFlat || (t.Subtract && t.Dice == nil) {
			return fmt.Errorf("invalid roll term: %q", t.ID)
		}
		seen[t.ID] = true
		if t.Dice != nil {
			if _, e := t.Dice.Bounds(); e != nil {
				return e
			}
			count += t.Dice.Count
		}
	}
	if count > MaxDice {
		return fmt.Errorf("too many dice")
	}
	return nil
}

// FromCheck preserves each fixed contribution; extra terms are already applicable.
func FromCheck(c check.Result, extra []Term) (Request, error) {
	q := Request{D20: true, Advantage: c.Advantage, Disadvantage: c.Disadvantage}
	for _, v := range c.Contributions {
		q.Terms = append(q.Terms, Term{ID: v.ID, Name: v.Name, Flat: v.Value})
	}
	q.Terms = append(q.Terms, extra...)
	if e := q.Validate(); e != nil {
		return Request{}, e
	}
	var total int64
	for _, v := range c.Contributions {
		total += v.Value
	}
	if total != c.Total {
		return Request{}, fmt.Errorf("inconsistent check total")
	}
	for i := range q.Terms {
		if q.Terms[i].Dice != nil {
			p := *q.Terms[i].Dice
			q.Terms[i].Dice = &p
		}
	}
	return q, nil
}
func validateFaces(f []int, count, sides int) error {
	if len(f) != count {
		return fmt.Errorf("expected %d dice, got %d", count, len(f))
	}
	for _, v := range f {
		if v < 1 || v > sides {
			return fmt.Errorf("invalid d%d face: %d", sides, v)
		}
	}
	return nil
}
func resolve(q Request, f Faces, source Source) (Result, error) {
	if e := q.Validate(); e != nil {
		return Result{}, e
	}
	if e := validateFaces(f.D20, q.d20Count(), 20); e != nil {
		return Result{}, e
	}
	r := Result{Source: source, Advantage: q.Advantage && !q.Disadvantage, Disadvantage: q.Disadvantage && !q.Advantage, D20: slices.Clone(f.D20), Selected: -1}
	if q.D20 {
		r.Selected = 0
		if len(f.D20) == 2 && ((r.Advantage && f.D20[1] > f.D20[0]) || (r.Disadvantage && f.D20[1] < f.D20[0])) {
			r.Selected = 1
		}
		r.Natural = f.D20[r.Selected]
		r.Total = int64(r.Natural)
		if q.MinimumD20 > r.Natural {
			r.EffectiveD20 = q.MinimumD20
			r.Total = int64(r.EffectiveD20)
		}
	}
	used := 0
	for _, t := range q.Terms {
		v := TermResult{ID: t.ID, Name: t.Name, Flat: t.Flat, Subtract: t.Subtract, Value: t.Flat}
		faces, ok := f.Terms[t.ID]
		if t.Dice != nil {
			if e := validateFaces(faces, t.Dice.Count, t.Dice.Sides); e != nil {
				return Result{}, fmt.Errorf("term %s: %w", t.ID, e)
			}
			used++
			v.Sides = t.Dice.Sides
			v.Faces = slices.Clone(faces)
			for _, face := range faces {
				if t.Subtract {
					v.Value -= int64(face)
				} else {
					v.Value += int64(face)
				}
			}
		} else if ok {
			return Result{}, fmt.Errorf("unexpected faces for %s", t.ID)
		}
		r.Terms = append(r.Terms, v)
		r.Total += v.Value
	}
	if used != len(f.Terms) {
		return Result{}, fmt.Errorf("unexpected dice term")
	}
	if q.MinimumTotal > 0 && r.Total < int64(q.MinimumTotal) {
		r.MinimumTotalAdjustment = int64(q.MinimumTotal) - r.Total
		r.Total = int64(q.MinimumTotal)
	}
	return r, nil
}
func Manual(q Request, f Faces) (Result, error) { return resolve(q, f, ManualSource) }

// RecordedFaces extracts independent evidence for a resolved roll. Replay
// never calls an RNG and uses the original source for display.
func RecordedFaces(r Result) Faces {
	f := Faces{D20: slices.Clone(r.D20)}
	for _, t := range r.Terms {
		if t.Sides != 0 {
			if f.Terms == nil {
				f.Terms = make(map[string][]int)
			}
			f.Terms[t.ID] = slices.Clone(t.Faces)
		}
	}
	return f
}

func Replay(q Request, f Faces, source Source) (Result, error) {
	if source != ManualSource && source != DigitalSource {
		return Result{}, fmt.Errorf("unknown roll source")
	}
	return resolve(q, f, source)
}

// RandomFace returns a uniform 1-based face using the standard library RNG.
func RandomFace(sides int) (int, error) {
	if sides < 2 || sides > dice.MaxSides {
		return 0, fmt.Errorf("invalid die size")
	}
	n, e := rand.Int(rand.Reader, big.NewInt(int64(sides)))
	if e != nil {
		return 0, e
	}
	return int(n.Int64()) + 1, nil
}
func Digital(q Request, rng RNG) (Result, error) {
	if e := q.Validate(); e != nil {
		return Result{}, e
	}
	if rng == nil {
		return Result{}, fmt.Errorf("missing RNG")
	}
	draw := func(count, sides int) ([]int, error) {
		var f []int
		for i := 0; i < count; i++ {
			v, e := rng(sides)
			if e != nil {
				return nil, e
			}
			if v < 1 || v > sides {
				return nil, fmt.Errorf("invalid RNG face")
			}
			f = append(f, v)
		}
		return f, nil
	}
	d, e := draw(q.d20Count(), 20)
	if e != nil {
		return Result{}, e
	}
	f := Faces{D20: d, Terms: map[string][]int{}}
	for _, t := range q.Terms {
		if t.Dice != nil {
			v, e := draw(t.Dice.Count, t.Dice.Sides)
			if e != nil {
				return Result{}, e
			}
			f.Terms[t.ID] = v
		}
	}
	return resolve(q, f, DigitalSource)
}

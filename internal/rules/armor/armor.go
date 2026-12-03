// Package armor computes one explicitly selected base AC plus applicable bonuses.
package armor

import (
	"fmt"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
)

type Stat string

const (
	STR Stat = "str"
	DEX Stat = "dex"
	CON Stat = "con"
	INT Stat = "int"
	WIS Stat = "wis"
	CHA Stat = "cha"
)

type Term struct {
	Stat Stat `json:"stat"`
	Cap  *int `json:"cap,omitempty"`
}

// Formula is an alternative base AC calculation, never an additive bonus.
type Formula struct {
	Base  int    `json:"base"`
	Terms []Term `json:"terms,omitempty"`
}

func (f Formula) Validate() error {
	if f.Base < 0 || f.Base > 1000 || len(f.Terms) > 6 {
		return fmt.Errorf("invalid base AC")
	}
	seen := map[Stat]bool{}
	for _, t := range f.Terms {
		switch t.Stat {
		case STR, DEX, CON, INT, WIS, CHA:
		default:
			return fmt.Errorf("invalid AC stat: %q", t.Stat)
		}
		if seen[t.Stat] || (t.Cap != nil && (*t.Cap < -1000 || *t.Cap > 1000)) {
			return fmt.Errorf("invalid or duplicate AC term")
		}
		seen[t.Stat] = true
	}
	return nil
}
func (f Formula) Evaluate(scores ability.Scores, policy ability.ScorePolicy) (int64, error) {
	if err := f.Validate(); err != nil {
		return 0, err
	}
	m, err := scores.Modifiers(policy)
	if err != nil {
		return 0, err
	}
	vals := map[Stat]int{STR: m.STR, DEX: m.DEX, CON: m.CON, INT: m.INT, WIS: m.WIS, CHA: m.CHA}
	result := int64(f.Base)
	for _, t := range f.Terms {
		v := vals[t.Stat]
		if t.Cap != nil {
			v = min(v, *t.Cap)
		}
		if v < -1000000 || v > 1000000 {
			return 0, fmt.Errorf("AC modifier out of range")
		}
		result += int64(v)
	}
	return result, nil
}
func Unarmored() Formula { return Formula{Base: 10, Terms: []Term{{Stat: DEX}}} }

type Requirement string

const (
	AnyArmor     Requirement = "any"
	NoArmor      Requirement = "unarmored"
	WearingArmor Requirement = "armored"
)

// Base is a candidate formula from an already available source.
type Base struct {
	ID          string      `json:"id"`
	Formula     Formula     `json:"formula"`
	Requirement Requirement `json:"requirement"`
	NoShield    bool        `json:"noShield"`
}
type Bonus struct {
	ID          string      `json:"id"`
	Value       int         `json:"value"`
	Requirement Requirement `json:"requirement"`
	NoShield    bool        `json:"noShield"`
}
type Context struct {
	WearingArmor  bool `json:"wearingArmor"`
	ShieldBonus   *int `json:"shieldBonus,omitempty"`
	ShieldTrained bool `json:"shieldTrained"`
}
type Contribution struct {
	ID    string `json:"id"`
	Value int64  `json:"value"`
}
type Result struct {
	Base    Contribution   `json:"base"`
	Bonuses []Contribution `json:"bonuses"`
	AC      int64          `json:"ac"`
}

func validID(s string) bool       { return s != "" && strings.TrimSpace(s) == s && len(s) <= 256 }
func validReq(r Requirement) bool { return r == AnyArmor || r == NoArmor || r == WearingArmor }
func applies(r Requirement, noShield bool, c Context) bool {
	return (!noShield || c.ShieldBonus == nil) && (r == AnyArmor || (r == NoArmor && !c.WearingArmor) || (r == WearingArmor && c.WearingArmor))
}

// Calculate selects exactly one base. Bonuses must already be deduplicated by source.
func Calculate(scores ability.Scores, policy ability.ScorePolicy, c Context, bases []Base, selected string, bonuses []Bonus) (Result, error) {
	if len(bases) > 100 || len(bonuses) > 100 {
		return Result{}, fmt.Errorf("too many AC sources")
	}
	seen := map[string]bool{"shield": true}
	var chosen *Base
	for i := range bases {
		b := &bases[i]
		if !validID(b.ID) || seen[b.ID] || !validReq(b.Requirement) {
			return Result{}, fmt.Errorf("invalid or duplicate AC source")
		}
		if err := b.Formula.Validate(); err != nil {
			return Result{}, err
		}
		seen[b.ID] = true
		if b.ID == selected {
			chosen = b
		}
	}
	if chosen == nil || !applies(chosen.Requirement, chosen.NoShield, c) {
		return Result{}, fmt.Errorf("selected base AC unavailable")
	}
	v, err := chosen.Formula.Evaluate(scores, policy)
	if err != nil {
		return Result{}, err
	}
	out := Result{Base: Contribution{ID: chosen.ID, Value: v}, AC: v}
	if c.ShieldBonus != nil {
		if *c.ShieldBonus < 0 || *c.ShieldBonus > 1000 {
			return Result{}, fmt.Errorf("invalid shield bonus")
		}
		if c.ShieldTrained {
			out.Bonuses = append(out.Bonuses, Contribution{ID: "shield", Value: int64(*c.ShieldBonus)})
			out.AC += int64(*c.ShieldBonus)
		}
	}
	for _, b := range bonuses {
		if !validID(b.ID) || seen[b.ID] || !validReq(b.Requirement) || b.Value < -1000 || b.Value > 1000 {
			return Result{}, fmt.Errorf("invalid or duplicate AC bonus")
		}
		seen[b.ID] = true
		if applies(b.Requirement, b.NoShield, c) {
			out.Bonuses = append(out.Bonuses, Contribution{ID: b.ID, Value: int64(b.Value)})
			out.AC += int64(b.Value)
		}
	}
	return out, nil
}

// WithCappedBonus adds a nonnegative bonus without raising the total above
// maximum. An already higher AC is never reduced. The returned contributions
// are independent of the original result.
func (r Result) WithCappedBonus(id string, value, maximum int64) (Result, error) {
	if !validID(id) || value < 0 || value > 1000 || maximum < 0 || maximum > 1000 || r.Base.ID == id {
		return Result{}, fmt.Errorf("invalid capped AC bonus")
	}
	for _, b := range r.Bonuses {
		if b.ID == id {
			return Result{}, fmt.Errorf("duplicate capped AC bonus")
		}
	}
	applied := min(value, max(0, maximum-r.AC))
	r.Bonuses = append(append([]Contribution(nil), r.Bonuses...), Contribution{ID: id, Value: applied})
	r.AC += applied
	return r, nil
}

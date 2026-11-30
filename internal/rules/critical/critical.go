// Package critical resolves contextual critical-range effects for game dice.
package critical

import (
	"fmt"
	"sort"
	"strings"
)

type Operation string

const (
	Set    Operation = "set"
	Expand Operation = "expand"
	Reduce Operation = "reduce"
)

type Key struct {
	SourceID string `json:"sourceId"`
	EffectID string `json:"effectId"`
}
type Scope struct {
	ItemID   string `json:"itemId,omitempty"`
	ActionID string `json:"actionId,omitempty"`
	OriginID string `json:"originId,omitempty"`
}
type Context struct {
	Scope Scope
	Facts map[string]bool
}
type Effect struct {
	Key       Key       `json:"key"`
	Name      string    `json:"name"`
	Operation Operation `json:"operation"`
	Value     int       `json:"value"`
	Scope     Scope     `json:"scope"`
	Condition string    `json:"condition,omitempty"`
	Group     string    `json:"group,omitempty"`
}
type Status string

const (
	Inactive Status = "inactive"
	Excluded Status = "excluded"
	Disputed Status = "disputed"
	Applied  Status = "applied"
)

type Contribution struct {
	Key       Key       `json:"key"`
	Name      string    `json:"name"`
	Operation Operation `json:"operation"`
	Value     int       `json:"value"`
	Status    Status    `json:"status"`
}
type Conflict struct {
	Rule  string `json:"rule"`
	Group string `json:"group,omitempty"`
	Keys  []Key  `json:"keys"`
}
type Result struct {
	Base          int            `json:"base"`
	Threshold     int            `json:"threshold"`
	Complete      bool           `json:"complete"`
	Contributions []Contribution `json:"contributions"`
	Conflicts     []Conflict     `json:"conflicts,omitempty"`
}

func validID(s string) bool { return s != "" && strings.TrimSpace(s) == s && len(s) <= 256 }
func (s Scope) valid() bool {
	return (s.ItemID == "" || validID(s.ItemID)) && (s.ActionID == "" || (s.ItemID != "" && validID(s.ActionID))) && (s.OriginID == "" || validID(s.OriginID))
}
func (s Scope) matches(c Scope) bool {
	return (s.ItemID == "" || s.ItemID == c.ItemID) && (s.ActionID == "" || s.ActionID == c.ActionID) && (s.OriginID == "" || s.OriginID == c.OriginID)
}
func (e Effect) validate() error {
	if !validID(e.Key.SourceID) || !validID(e.Key.EffectID) || strings.TrimSpace(e.Name) == "" || len(e.Name) > 512 || !e.Scope.valid() || (e.Condition != "" && !validID(e.Condition)) || (e.Group != "" && !validID(e.Group)) {
		return fmt.Errorf("invalid critical effect: %v", e.Key)
	}
	switch e.Operation {
	case Set, Expand:
		if e.Value >= 2 && e.Value <= 20 {
			return nil
		}
	case Reduce:
		if e.Value >= 1 && e.Value <= 19 {
			return nil
		}
	}
	return fmt.Errorf("invalid critical operation or value: %v", e.Key)
}

// Resolve applies set, then expand (minimum), then additive reductions. Explicit
// exclusions are per effect, never per source. Unresolved conflicts are omitted
// from the provisional calculation, without arbitrarily selecting a winner.
func Resolve(base int, effects []Effect, c Context, exclusions []Key) (Result, error) {
	if base < 2 || base > 20 || len(effects) > 1000 || len(exclusions) > 1000 || !c.Scope.valid() {
		return Result{}, fmt.Errorf("invalid critical context or base")
	}
	es := append([]Effect(nil), effects...)
	sort.Slice(es, func(i, j int) bool {
		a, b := es[i].Key, es[j].Key
		if a.SourceID != b.SourceID {
			return a.SourceID < b.SourceID
		}
		return a.EffectID < b.EffectID
	})
	seen := map[Key]bool{}
	for _, e := range es {
		if err := e.validate(); err != nil {
			return Result{}, err
		}
		if seen[e.Key] {
			return Result{}, fmt.Errorf("duplicate critical effect: %v", e.Key)
		}
		seen[e.Key] = true
		if e.Condition != "" {
			if _, ok := c.Facts[e.Condition]; !ok {
				return Result{}, fmt.Errorf("unknown critical condition %q", e.Condition)
			}
		}
	}
	excluded := map[Key]bool{}
	for _, k := range exclusions {
		if !seen[k] || excluded[k] {
			return Result{}, fmt.Errorf("unknown or duplicate exclusion: %v", k)
		}
		excluded[k] = true
	}
	r := Result{Base: base, Threshold: base, Complete: true, Contributions: make([]Contribution, len(es))}
	groups := map[string][]int{}
	for i, e := range es {
		status := Applied
		if !e.Scope.matches(c.Scope) || (e.Condition != "" && !c.Facts[e.Condition]) {
			status = Inactive
		} else if excluded[e.Key] {
			status = Excluded
		}
		r.Contributions[i] = Contribution{Key: e.Key, Name: e.Name, Operation: e.Operation, Value: e.Value, Status: status}
		if status == Applied && e.Group != "" {
			groups[e.Group] = append(groups[e.Group], i)
		}
	}
	conflict := func(rule, group string, indices []int, dispute bool) {
		x := Conflict{Rule: rule, Group: group}
		for _, i := range indices {
			x.Keys = append(x.Keys, es[i].Key)
			if dispute {
				r.Contributions[i].Status = Disputed
			}
		}
		r.Conflicts = append(r.Conflicts, x)
		r.Complete = false
	}
	names := make([]string, 0, len(groups))
	for name := range groups {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if len(groups[name]) > 1 {
			conflict("exclusive_group", name, groups[name], true)
		}
	}
	var sets []int
	different := false
	for i, e := range es {
		if r.Contributions[i].Status == Applied && e.Operation == Set {
			if len(sets) > 0 && e.Value != es[sets[0]].Value {
				different = true
			}
			sets = append(sets, i)
		}
	}
	if different {
		conflict("different_sets", "", sets, true)
	} else if len(sets) > 0 {
		r.Threshold = es[sets[0]].Value
	}
	for i, e := range es {
		if r.Contributions[i].Status == Applied && e.Operation == Expand {
			r.Threshold = min(r.Threshold, e.Value)
		}
	}
	var reductions []int
	for i, e := range es {
		if r.Contributions[i].Status == Applied && e.Operation == Reduce {
			r.Threshold -= e.Value
			reductions = append(reductions, i)
		}
	}
	if r.Threshold < 2 || r.Threshold > 20 {
		conflict("out_of_bounds", "", reductions, false)
	}
	return r, nil
}

// IsCritical accepts the selected natural d20, never the modified total.
// A provisional or out-of-range threshold is not a resolved game outcome.
func (r Result) IsCritical(natural int) (bool, error) {
	if !r.Complete || len(r.Conflicts) > 0 || r.Threshold < 2 || r.Threshold > 20 || natural < 1 || natural > 20 {
		return false, fmt.Errorf("invalid or unresolved critical result")
	}
	return natural >= r.Threshold, nil
}

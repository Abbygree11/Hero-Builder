package effect

import "fmt"

type Operation string

const (
	Add     Operation = "add"
	Set     Operation = "set"
	Minimum Operation = "minimum"
	Maximum Operation = "maximum"
)

func (e AbilityEffect) operation() Operation {
	if e.Operation == "" {
		return Add
	}
	return e.Operation
}

func (e AbilityEffect) validateOperation() error {
	switch e.operation() {
	case Add:
		if e.Amount == 0 || e.Amount < -1000 || e.Amount > 1000 {
			return fmt.Errorf("invalid addition: %q", e.ID)
		}
		if e.Cap != nil && (e.Amount < 0 || *e.Cap < 1 || *e.Cap > MaxScore) {
			return fmt.Errorf("invalid increase cap: %q", e.ID)
		}
	case Set, Minimum, Maximum:
		if e.Amount < 1 || e.Amount > MaxScore || e.Cap != nil {
			return fmt.Errorf("invalid operation value: %q", e.ID)
		}
	default:
		return fmt.Errorf("unknown ability operation: %q", e.Operation)
	}
	return nil
}

// Equal-priority operations are conservatively restricted to commuting families.
func commute(a, b AbilityEffect) bool {
	if a.operation() != b.operation() {
		return false
	}
	switch a.operation() {
	case Add:
		return (a.Cap == nil && b.Cap == nil) || (a.Cap != nil && b.Cap != nil && *a.Cap == *b.Cap)
	case Set:
		return a.Amount == b.Amount
	case Minimum, Maximum:
		return true
	}
	return false
}

func (e AbilityEffect) apply(before int) int {
	switch e.operation() {
	case Set:
		return e.Amount
	case Minimum:
		return max(before, e.Amount)
	case Maximum:
		return min(before, e.Amount)
	default:
		after := before + e.Amount
		if e.Cap != nil {
			after = max(before, min(after, *e.Cap))
		}
		return after
	}
}

// FactCondition combines external facts: all required, at least one of Any
// when present, and none of None. It cannot refer to calculated values.
type FactCondition struct {
	All  []string `json:"all,omitempty"`
	Any  []string `json:"any,omitempty"`
	None []string `json:"none,omitempty"`
}

func validateActivation(group string, when *FactCondition) error {
	if group != "" && !validID(group) {
		return fmt.Errorf("invalid exclusive group")
	}
	if when == nil {
		return nil
	}
	n := len(when.All) + len(when.Any) + len(when.None)
	if n == 0 || n > 100 {
		return fmt.Errorf("invalid condition size")
	}
	seen := map[string]bool{}
	for _, list := range [][]string{when.All, when.Any, when.None} {
		for _, id := range list {
			if !validID(id) || seen[id] {
				return fmt.Errorf("invalid or repeated condition fact: %q", id)
			}
			seen[id] = true
		}
	}
	return nil
}

// MatchesFacts evaluates a structured condition against caller-owned facts.
func (when *FactCondition) MatchesFacts(facts map[string]bool) bool {
	return activeCondition("", when, facts)
}

func activeCondition(condition string, when *FactCondition, facts map[string]bool) bool {
	if condition != "" && !facts[condition] {
		return false
	}
	if when == nil {
		return true
	}
	for _, id := range when.All {
		if !facts[id] {
			return false
		}
	}
	if len(when.Any) > 0 {
		matched := false
		for _, id := range when.Any {
			if facts[id] {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	for _, id := range when.None {
		if facts[id] {
			return false
		}
	}
	return true
}

// Group is explicit and target-local. Ambiguous selection is rejected rather
// than guessing which of two incompatible effects is stronger.
type groupKey[T comparable] struct {
	Target T
	Group  string
}

func claimGroup[T comparable](seen map[groupKey[T]]string, target T, group, source string) error {
	if group == "" {
		return nil
	}
	k := groupKey[T]{target, group}
	if previous, ok := seen[k]; ok {
		return fmt.Errorf("exclusive effect group %q for %v: %s conflicts with %s", group, target, previous, source)
	}
	seen[k] = source
	return nil
}

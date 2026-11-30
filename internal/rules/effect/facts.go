package effect

import (
	"fmt"
	"sort"
	"strings"
)

const MaxFacts = 1000

// DerivedFact depends only on external facts or other declared derived facts.
// Numerical outputs of effects are deliberately not inputs to this graph.
type DerivedFact struct {
	ID   string        `json:"id"`
	When FactCondition `json:"when"`
}

type FactResult struct {
	Values map[string]bool `json:"values"`
	Order  []string        `json:"order"`
}

func references(condition string, when *FactCondition) []string {
	var refs []string
	if condition != "" {
		refs = append(refs, condition)
	}
	if when != nil {
		refs = append(refs, when.All...)
		refs = append(refs, when.Any...)
		refs = append(refs, when.None...)
	}
	sort.Strings(refs)
	return refs
}

// ResolveFacts builds a strict, independent snapshot for the existing effect
// resolvers. All references, including inactive branches, must be declared.
// Explicit false is different from a missing fact.
func ResolveFacts(external map[string]bool, nodes []DerivedFact, sources []Source) (FactResult, error) {
	if len(external) > MaxFacts || len(nodes) > MaxFacts-len(external) {
		return FactResult{}, fmt.Errorf("too many facts")
	}
	if err := validateSources(sources); err != nil {
		return FactResult{}, err
	}
	out := FactResult{Values: make(map[string]bool, len(external)+len(nodes)), Order: make([]string, 0, len(nodes))}
	for id, v := range external {
		if !validID(id) {
			return FactResult{}, fmt.Errorf("invalid external fact: %q", id)
		}
		out.Values[id] = v
	}
	byID := make(map[string]DerivedFact, len(nodes))
	ids := make([]string, 0, len(nodes))
	for _, n := range nodes {
		if !validID(n.ID) {
			return FactResult{}, fmt.Errorf("invalid derived fact: %q", n.ID)
		}
		if _, ok := external[n.ID]; ok {
			return FactResult{}, fmt.Errorf("duplicate fact: %q", n.ID)
		}
		if _, ok := byID[n.ID]; ok {
			return FactResult{}, fmt.Errorf("duplicate fact: %q", n.ID)
		}
		if err := validateActivation("", &n.When); err != nil {
			return FactResult{}, fmt.Errorf("fact %s: %w", n.ID, err)
		}
		byID[n.ID] = n
		ids = append(ids, n.ID)
	}
	sort.Strings(ids)
	visiting := map[string]int{}
	var stack []string
	var visit func(string) error
	visit = func(id string) error {
		if _, ok := out.Values[id]; ok {
			return nil
		}
		if start, ok := visiting[id]; ok {
			return fmt.Errorf("fact dependency cycle: %s", strings.Join(append(append([]string(nil), stack[start:]...), id), " -> "))
		}
		n, ok := byID[id]
		if !ok {
			return fmt.Errorf("unknown fact: %q", id)
		}
		visiting[id] = len(stack)
		stack = append(stack, id)
		for _, ref := range references("", &n.When) {
			if err := visit(ref); err != nil {
				return fmt.Errorf("fact %s: %w", id, err)
			}
		}
		out.Values[id] = activeCondition("", &n.When, out.Values)
		out.Order = append(out.Order, id)
		stack = stack[:len(stack)-1]
		delete(visiting, id)
		return nil
	}
	for _, id := range ids {
		if err := visit(id); err != nil {
			return FactResult{}, err
		}
	}
	check := func(source, id, condition string, when *FactCondition) error {
		for _, ref := range references(condition, when) {
			if _, ok := out.Values[ref]; !ok {
				return fmt.Errorf("effect %s/%s: unknown fact %q", source, id, ref)
			}
		}
		return nil
	}
	for _, s := range sources {
		for _, e := range s.Effects {
			if err := check(s.ID, e.ID, e.Condition, e.When); err != nil {
				return FactResult{}, err
			}
		}
		for _, e := range s.Bonuses {
			if err := check(s.ID, e.ID, e.Condition, e.When); err != nil {
				return FactResult{}, err
			}
		}
	}
	return out, nil
}

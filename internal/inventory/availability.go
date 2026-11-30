package inventory

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

type ResourceCost struct {
	PoolID string `json:"poolId"`
	Amount int64  `json:"amount"`
}

// ActionRequirements describes externally resolved conditions and fixed costs.
// Properties are descriptive identifiers; they do not activate implicit rules.
type ActionRequirements struct {
	RequiredFacts  []string       `json:"requiredFacts,omitempty"`
	ForbiddenFacts []string       `json:"forbiddenFacts,omitempty"`
	Properties     []string       `json:"properties,omitempty"`
	Costs          []ResourceCost `json:"costs,omitempty"`
}

func (r ActionRequirements) Validate() error {
	if len(r.RequiredFacts) > 100 || len(r.ForbiddenFacts) > 100 || len(r.Properties) > 100 || len(r.Costs) > 100 {
		return fmt.Errorf("too many action requirements")
	}
	seen := map[string]bool{}
	for _, list := range [][]string{r.RequiredFacts, r.ForbiddenFacts} {
		for _, id := range list {
			if !validText(id, 256) || seen[id] {
				return fmt.Errorf("invalid or duplicate action fact %q", id)
			}
			seen[id] = true
		}
	}
	seen = map[string]bool{}
	for _, id := range r.Properties {
		if !validText(id, 256) || seen[id] {
			return fmt.Errorf("invalid or duplicate property %q", id)
		}
		seen[id] = true
	}
	seen = map[string]bool{}
	for _, c := range r.Costs {
		if !validText(c.PoolID, 256) || seen[c.PoolID] || c.Amount < 1 || c.Amount > 1000000 {
			return fmt.Errorf("invalid or duplicate resource cost %q", c.PoolID)
		}
		seen[c.PoolID] = true
	}
	return nil
}
func (r *ActionRequirements) clone() *ActionRequirements {
	if r == nil {
		return nil
	}
	out := *r
	out.RequiredFacts = slices.Clone(r.RequiredFacts)
	out.ForbiddenFacts = slices.Clone(r.ForbiddenFacts)
	out.Properties = slices.Clone(r.Properties)
	out.Costs = slices.Clone(r.Costs)
	return &out
}

type RangeBand string

const (
	UnspecifiedRange RangeBand = "unspecified"
	NormalRange      RangeBand = "normal"
	LongRange        RangeBand = "long"
	OutsideRange     RangeBand = "outside"
)

type IssueCode string

const (
	WrongOrigin          IssueCode = "wrong_origin"
	UnavailableAction    IssueCode = "unavailable_action"
	OutOfRange           IssueCode = "out_of_range"
	RequiredFact         IssueCode = "required_fact"
	ForbiddenFact        IssueCode = "forbidden_fact"
	InsufficientResource IssueCode = "insufficient_resource"
	MissingResource      IssueCode = "missing_resource"
)

type Issue struct {
	Code IssueCode `json:"code"`
	Ref  string    `json:"ref"`
}

// UseContext is a caller-provided snapshot. Origins contains currently permitted
// origin IDs, and AvailableCosts contains resolved action-economy availability.
type UseContext struct {
	Actor                       ActionContext
	OriginID                    string
	Origins                     map[string]ActionOrigin
	Distance                    *int
	AvailableCosts              map[ActionCost]bool
	Facts                       map[string]bool
	Pools                       []resource.Pool
	IgnoreLongRangeDisadvantage bool
}
type Availability struct {
	Available      bool
	OriginID       string
	Band           RangeBand
	Issues         []Issue
	Prepared       *PreparedAction
	ProjectedPools []resource.Pool
}

// CheckAction checks availability and previews fixed resource expenditure.
// Neither the action budget nor pools are mutated or committed.
func (i Instance) CheckAction(id string, c UseContext) (Availability, error) {
	p, err := i.PrepareAction(id, c.Actor)
	if err != nil {
		return Availability{}, err
	}
	if !validText(c.OriginID, 256) {
		return Availability{}, fmt.Errorf("invalid selected origin")
	}
	for key, kind := range c.Origins {
		if !validText(key, 256) || (kind != SelfOrigin && kind != AlternateOrigin) {
			return Availability{}, fmt.Errorf("invalid origin context")
		}
	}
	allowed, known := c.AvailableCosts[p.Spec.Cost]
	if !known {
		return Availability{}, fmt.Errorf("missing action availability")
	}
	out := Availability{OriginID: c.OriginID, Band: UnspecifiedRange}
	issue := func(code IssueCode, ref string) { out.Issues = append(out.Issues, Issue{Code: code, Ref: ref}) }
	if c.Origins[c.OriginID] != p.Spec.Origin {
		issue(WrongOrigin, c.OriginID)
	}
	if !allowed {
		issue(UnavailableAction, string(p.Spec.Cost))
	}
	if c.Distance != nil && (*c.Distance < 0 || *c.Distance > 1000000) {
		return Availability{}, fmt.Errorf("invalid distance")
	}
	if r := p.Spec.Range; r != nil {
		if c.Distance == nil {
			return Availability{}, fmt.Errorf("missing distance")
		}
		switch {
		case *c.Distance <= r.Normal:
			out.Band = NormalRange
		case r.Long > 0 && *c.Distance <= r.Long:
			out.Band = LongRange
		default:
			out.Band = OutsideRange
			issue(OutOfRange, "range")
		}
	}
	pools := slices.Clone(c.Pools)
	indices := map[string]int{}
	for j, pool := range pools {
		if err := pool.Validate(); err != nil {
			return Availability{}, err
		}
		key := pool.Definition.ID
		if _, ok := indices[key]; ok {
			return Availability{}, fmt.Errorf("duplicate resource %q", key)
		}
		indices[key] = j
	}
	if r := p.Spec.Requirements; r != nil {
		for _, list := range []struct {
			ids  []string
			want bool
			code IssueCode
		}{{r.RequiredFacts, true, RequiredFact}, {r.ForbiddenFacts, false, ForbiddenFact}} {
			for _, key := range list.ids {
				v, ok := c.Facts[key]
				if !ok {
					return Availability{}, fmt.Errorf("unknown action fact %q", key)
				}
				if v != list.want {
					issue(list.code, key)
				}
			}
		}
		for _, cost := range r.Costs {
			j, ok := indices[cost.PoolID]
			if !ok {
				issue(MissingResource, cost.PoolID)
				continue
			}
			next, e := pools[j].State.Spend(cost.Amount)
			if e != nil {
				issue(InsufficientResource, cost.PoolID)
				continue
			}
			pools[j].State = next
		}
	}
	if len(out.Issues) > 0 {
		return out, nil
	}
	if out.Band == LongRange && p.Spec.Resolution == AttackRoll && !c.IgnoreLongRangeDisadvantage {
		c.Actor.Disadvantage = true
		p, err = i.PrepareAction(id, c.Actor)
		if err != nil {
			return Availability{}, err
		}
	}
	out.Available = true
	out.Prepared = &p
	out.ProjectedPools = pools
	return out, nil
}

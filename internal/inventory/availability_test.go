package inventory

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

func availabilityFixture(t *testing.T) (Instance, UseContext) {
	t.Helper()
	i := actionFixture(t)
	d := i.Details.Clone()
	d.Attacks[0].Spec.Requirements = &ActionRequirements{RequiredFacts: []string{"active"}, ForbiddenFacts: []string{"blocked"}, Properties: []string{"custom"}, Costs: []ResourceCost{{PoolID: "charge", Amount: 2}, {PoolID: "feature", Amount: 1}}}
	i, e := i.Edit(d)
	if e != nil {
		t.Fatal(e)
	}
	dist := 30
	c := UseContext{Actor: ActionContext{Scores: actionScores(), Proficiency: 3, Trained: true}, OriginID: "echo", Origins: map[string]ActionOrigin{"echo": AlternateOrigin, "self": SelfOrigin}, Distance: &dist, AvailableCosts: map[ActionCost]bool{AttackAction: true}, Facts: map[string]bool{"active": true, "blocked": false}, Pools: []resource.Pool{{Definition: resource.Definition{ID: "charge", SourceID: "item", Name: "Charge", Kind: resource.ItemCharge}, State: resource.State{Capacity: 4, Remaining: 3}}, {Definition: resource.Definition{ID: "feature", SourceID: "class", Name: "Feature", Kind: resource.ClassFeature}, State: resource.State{Capacity: 2, Remaining: 1}}}}
	return i, c
}
func TestAvailabilityRange(t *testing.T) {
	i, c := availabilityFixture(t)
	for _, tc := range []struct {
		distance       int
		adv, ignore    bool
		band           RangeBand
		available, dis bool
	}{{30, false, false, NormalRange, true, false}, {31, false, false, LongRange, true, true}, {120, true, false, LongRange, true, false}, {120, false, true, LongRange, true, false}, {121, false, true, OutsideRange, false, false}} {
		*c.Distance = tc.distance
		c.Actor.Advantage = tc.adv
		c.IgnoreLongRangeDisadvantage = tc.ignore
		r, e := i.CheckAction("normal", c)
		if e != nil || r.Band != tc.band || r.Available != tc.available {
			t.Fatal(r, e)
		}
		if tc.available {
			if r.Prepared == nil || r.Prepared.Roll.Disadvantage != tc.dis || len(r.ProjectedPools) != 2 || r.ProjectedPools[0].State.Remaining != 1 || r.ProjectedPools[1].State.Remaining != 0 {
				t.Fatal(r)
			}
		} else if r.Prepared != nil || r.ProjectedPools != nil {
			t.Fatal("partial preview")
		}
		if c.Pools[0].State.Remaining != 3 || c.Pools[1].State.Remaining != 1 {
			t.Fatal("spent input")
		}
	}
}
func TestAvailabilityBlockers(t *testing.T) {
	i, c := availabilityFixture(t)
	c.OriginID = "self"
	c.AvailableCosts[AttackAction] = false
	c.Facts["active"] = false
	c.Facts["blocked"] = true
	c.Pools[0].State.Remaining = 1
	c.Pools = c.Pools[:1]
	r, e := i.CheckAction("normal", c)
	if e != nil || r.Available || r.Prepared != nil || r.ProjectedPools != nil || len(r.Issues) != 6 {
		t.Fatal(r, e)
	}
	for j, code := range []IssueCode{WrongOrigin, UnavailableAction, RequiredFact, ForbiddenFact, InsufficientResource, MissingResource} {
		if r.Issues[j].Code != code {
			t.Fatal(r.Issues)
		}
	}
}
func TestAvailabilityInvalidAndClone(t *testing.T) {
	i, c := availabilityFixture(t)
	for _, change := range []func(*UseContext){func(c *UseContext) { c.Distance = nil }, func(c *UseContext) { *c.Distance = -1 }, func(c *UseContext) { c.Facts = nil }, func(c *UseContext) { c.AvailableCosts = nil }, func(c *UseContext) { c.Pools = append(c.Pools, c.Pools[0]) }, func(c *UseContext) { c.Pools[0].State.Remaining = 10 }, func(c *UseContext) { c.OriginID = "" }} {
		_, ctx := availabilityFixture(t)
		change(&ctx)
		r, e := i.CheckAction("normal", ctx)
		if e == nil || !reflect.DeepEqual(r, Availability{}) {
			t.Fatal(r, e)
		}
	}
	for _, req := range []ActionRequirements{{RequiredFacts: []string{"x"}, ForbiddenFacts: []string{"x"}}, {Costs: []ResourceCost{{PoolID: "x", Amount: 0}}}, {Costs: []ResourceCost{{PoolID: "x", Amount: 1}, {PoolID: "x", Amount: 2}}}, {Properties: []string{" bad"}}} {
		d := i.Details.Clone()
		d.Attacks[0].Spec.Requirements = &req
		if d.Validate() == nil {
			t.Fatal(req)
		}
	}
	b, e := json.Marshal(i)
	if e != nil {
		t.Fatal(e)
	}
	var decoded Instance
	if e = json.Unmarshal(b, &decoded); e != nil || decoded.Validate() != nil || !reflect.DeepEqual(i, decoded) {
		t.Fatal(e)
	}
	r, e := i.CheckAction("normal", c)
	if e != nil {
		t.Fatal(e)
	}
	r.Prepared.Spec.Requirements.Costs[0].Amount = 99
	r.ProjectedPools[0].State.Remaining = 0
	if i.Details.Attacks[0].Spec.Requirements.Costs[0].Amount != 2 || c.Pools[0].State.Remaining != 3 {
		t.Fatal("alias")
	}
	c.OriginID = "missing"
	r, e = i.CheckAction("normal", c)
	if e != nil || r.Available || r.Issues[0].Code != WrongOrigin {
		t.Fatal(r, e)
	}
}
func TestAvailabilityWithoutRange(t *testing.T) {
	i, c := availabilityFixture(t)
	c.OriginID = "self"
	c.Distance = nil
	c.Actor.Trained = false
	c.AvailableCosts = map[ActionCost]bool{Reaction: true}
	c.Facts = nil
	r, e := i.CheckAction("utility", c)
	if e != nil || !r.Available || r.Prepared == nil || r.Band != UnspecifiedRange || !reflect.DeepEqual(r.ProjectedPools, c.Pools) {
		t.Fatal(r, e)
	}
}

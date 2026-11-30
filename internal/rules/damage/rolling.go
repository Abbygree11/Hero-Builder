package damage

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
)

// RollPlan is an immutable plan for a resolved game formula. Each critical die
// pool is rolled again; its fixed modifier is included only once.
type RollPlan struct {
	request roll.Request
	types   []Type
}

type Rolled struct {
	Roll   roll.Result
	ByType map[Type]int64
	Total  int64
}

func NewRollPlan(f Formula, critical bool) (RollPlan, error) {
	if err := f.Validate(); err != nil {
		return RollPlan{}, err
	}
	var p RollPlan
	for i, c := range f.Clone() {
		if c.Ability != nil {
			return RollPlan{}, fmt.Errorf("unresolved damage component %d", i)
		}
		id := fmt.Sprintf("damage:%d", i)
		p.request.Terms = append(p.request.Terms, roll.Term{ID: id, Name: string(c.Type), Dice: c.Dice, Flat: int64(c.Flat)})
		p.types = append(p.types, c.Type)
		if critical && c.Dice != nil {
			p.request.Terms = append(p.request.Terms, roll.Term{ID: id + ":critical", Name: string(c.Type), Dice: c.Dice})
			p.types = append(p.types, c.Type)
		}
	}
	if err := p.request.Validate(); err != nil {
		return RollPlan{}, err
	}
	return p, nil
}

// Request returns a detached copy for collecting physical dice faces.
func (p RollPlan) Request() roll.Request {
	q := p.request
	q.Terms = slices.Clone(q.Terms)
	for i := range q.Terms {
		if q.Terms[i].Dice != nil {
			v := *q.Terms[i].Dice
			q.Terms[i].Dice = &v
		}
	}
	return q
}
func (p RollPlan) aggregate(r roll.Result, err error) (Rolled, error) {
	if err != nil {
		return Rolled{}, err
	}
	out := Rolled{Roll: r, ByType: make(map[Type]int64), Total: r.Total}
	for i, t := range r.Terms {
		out.ByType[p.types[i]] += t.Value
	}
	return out, nil
}
func (p RollPlan) Manual(f roll.Faces) (Rolled, error) { return p.aggregate(roll.Manual(p.request, f)) }
func (p RollPlan) Digital(rng roll.RNG) (Rolled, error) {
	return p.aggregate(roll.Digital(p.request, rng))
}

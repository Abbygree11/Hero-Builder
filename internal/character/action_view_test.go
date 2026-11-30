package character

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func actionViewFixture(t *testing.T) (Input, ActionViewContext) {
	t.Helper()
	in := fixture(t)
	in.Items[0].Details.Attacks[0].Spec = &inventory.ActionSpec{Resolution: inventory.AttackRoll, Cost: inventory.AttackAction, Origin: inventory.SelfOrigin, Stat: check.DEX}
	p := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2024, Version: ruleset.InitialVersion}
	s, err := action.NewState(p, action.Tracked, "hero")
	if err != nil {
		t.Fatal(err)
	}
	s, err = action.StartTurn(s, 1, "hero", action.Allowance{AttacksPerAction: 1, Movement: 30})
	if err != nil {
		t.Fatal(err)
	}
	classes := []magic.ClassLevel{{ClassID: "fighter", Level: 1}, {ClassID: "wizard", Level: 1}}
	layout, err := magic.ResolveSlots(p, classes, "")
	if err != nil {
		t.Fatal(err)
	}
	pools := magic.InitialPools(layout)
	pools[0].Pool.State.Remaining = 0
	pools = append(pools, resource.Recoverable{Pool: resource.Pool{
		Definition: resource.Definition{ID: "wind", SourceID: "fighter", Name: "Wind", Kind: resource.ClassFeature},
		State:      resource.State{Capacity: 3, Remaining: 1},
	}})
	ctx := ActionViewContext{Turn: s, Pools: pools, CommonEligible: true, MovementDistance: 5}
	ctx.Items = map[ItemActionKey]ItemActionContext{{ItemID: "axe", AttackID: "normal"}: {Gate: action.Gate{Eligible: true}, Trained: true}}
	ctx.Grants = []ActionGrant{{ID: "wind", SourceID: "fighter", Name: "Wind", Use: action.Use{Cost: action.Bonus, Eligible: true, Resources: []action.ResourceCost{{PoolID: "wind", Amount: 1}}}}}
	ctx.Spells = &magic.SpellSelection{Profile: p, CatalogID: "srd-spells", Version: "v1", Access: []magic.SpellAccess{
		{ID: "bolt", SpellID: "fire-bolt", Source: magic.ClassSource, SourceID: "wizard"},
		{ID: "shield", SpellID: "shield", Source: magic.ClassSource, SourceID: "wizard"},
	}}
	ctx.Classes = classes
	ctx.SpellGates = map[string]action.Gate{"bolt": {Eligible: true}, "shield": {Eligible: true}}
	return in, ctx
}

func TestUnifiedActionView(t *testing.T) {
	in, ctx := actionViewFixture(t)
	before, _ := json.Marshal(in)
	a, err := BuildActionViews(in, lifecycle.State{}, nil, ctx)
	if err != nil || len(a.Actions) != 7 {
		t.Fatal(a, err)
	}
	r := a.Actions
	if !r[0].Available || r[0].Cost != action.BeginAttack || !r[1].Available ||
		r[2].Available || r[2].Reason != action.BlockAttack || r[2].Item == nil || r[2].Item.Roll == nil || r[2].Damage[0].Flat != 8 ||
		r[3].Reason != action.BlockUnspecified || r[3].Cost != "" ||
		!r[4].Available || !r[5].Available || *r[5].Spell.Modes[0].AttackBonus != 5 ||
		r[6].Available || r[6].Spell.Modes[0].Choices[0].Availability.Reason != action.BlockNoSlot {
		t.Fatal(r)
	}
	next, _, err := action.Apply(ctx.Turn, ctx.Pools, action.Use{Cost: action.BeginAttack, Eligible: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx.Turn = next
	b, err := BuildActionViews(in, lifecycle.State{}, nil, ctx)
	if err != nil || b.Actions[0].Reason != action.BlockMain || !b.Actions[2].Available || b.Actions[5].Available ||
		b.Actions[5].Spell.Modes[0].Choices[0].Availability.Reason != action.BlockMain {
		t.Fatal(b, err)
	}
	b.Actions[2].Damage[0].Flat = 99
	b.Actions[2].ItemSpec.Stat = check.CHA
	after, _ := json.Marshal(in)
	if string(before) != string(after) || a.Actions[2].Damage[0].Flat != 8 || b.Snapshot.Attacks[0].Formula[0].Flat != 8 {
		t.Fatal("aliased action read model")
	}
}

func TestActionViewInvalidContext(t *testing.T) {
	for _, change := range []func(*ActionViewContext){
		func(c *ActionViewContext) { c.Classes[0].Level++ },
		func(c *ActionViewContext) { c.Pools[1].Pool.State.Capacity++ },
		func(c *ActionViewContext) { c.Pools = c.Pools[:1] },
		func(c *ActionViewContext) {
			c.Items[ItemActionKey{ItemID: "unknown", AttackID: "x"}] = ItemActionContext{}
		},
		func(c *ActionViewContext) { c.Grants = append(c.Grants, c.Grants[0]) },
		func(c *ActionViewContext) { c.Spells = nil },
	} {
		in, ctx := actionViewFixture(t)
		change(&ctx)
		if out, err := BuildActionViews(in, lifecycle.State{}, nil, ctx); err == nil || !reflect.DeepEqual(out, ActionList{}) {
			t.Fatal("invalid action context accepted", out, err)
		}
	}
	in, ctx := actionViewFixture(t)
	ctx.Items = nil
	a, err := BuildActionViews(in, lifecycle.State{}, nil, ctx)
	if err != nil || a.Actions[2].Available || a.Actions[2].Reason != action.BlockIneligible ||
		a.Actions[2].Item != nil || a.Actions[2].ItemSpec == nil {
		t.Fatal(a, err)
	}
}

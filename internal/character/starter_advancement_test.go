package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterAdvancementPreservesSpentAndHistory(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		in, d, s := starterSessionFixture(t, edition)
		step := s.Steps[3]
		s.Steps = s.Steps[:3]
		initial, err := InitialStarterSession(in, d, s)
		if err != nil {
			t.Fatal(err)
		}
		current := copySession(initial.Session)
		current.HP.Current -= 7
		current.HP.Temporary = 9
		current.HitDice[0].Pool.State.Remaining = 1
		current.Resources[0].Pool.State.Remaining = 0
		original := copySession(current)
		mode := health.PreserveMissing
		policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{"hit-dice:fighter": resource.PreserveSpent}}}
		if edition == ruleset.DnD2024 {
			policies.Resize.Resources[progression.SecondWindPoolID] = resource.PreserveSpent
		}
		conditions := Conditions{Status: health.ActiveLife}
		r, err := AdvanceStarterSession(in, d, s, step, current, conditions, policies)
		if err != nil {
			t.Fatal(err)
		}
		wantWind := int64(0)
		if edition == ruleset.DnD2024 {
			wantWind = 1
		}
		if r.Session.HP.Maximum-r.Session.HP.Current != 7 || r.Session.HP.Temporary != 9 ||
			r.Session.ConstitutionModifier != current.ConstitutionModifier+1 || r.Session.HitDice[0].Pool.State.Remaining != 2 ||
			r.Session.Resources[0].Pool.State.Remaining != wantWind || !reflect.DeepEqual(r.Conditions, conditions) ||
			!reflect.DeepEqual(current, original) || len(s.Steps) != 3 || len(r.Selection.Steps) != 4 {
			t.Fatal(r)
		}
		// A subsequent level validates the returned canonical state, preserving uses.
		mode = health.ClampCurrent
		policies.Resize.Resources = map[string]resource.ResizeMode{"hit-dice:fighter": resource.PreserveRemaining}
		again, err := AdvanceStarterSession(in, d, r.Selection, progression.Step{ClassID: "fighter", HPMode: health.Fixed}, r.Session, conditions, policies)
		if err != nil || again.Session.HP.Current != r.Session.HP.Current || again.Session.Resources[0].Pool.State.Remaining != wantWind || again.Session.HitDice[0].Pool.State.Remaining != 2 {
			t.Fatal(again, err)
		}
		r.Selection.Steps[3].ASI[0].Amount = 99
		if step.ASI[0].Amount != 2 {
			t.Fatal("aliased step")
		}
	}
}

func TestStarterAdvancementNewClassAndSpellPools(t *testing.T) {
	in, d, s := starterSessionFixture(t, ruleset.DnD2024)
	s.Steps = s.Steps[:4]
	initial, err := InitialStarterSession(in, d, s)
	if err != nil {
		t.Fatal(err)
	}
	initial.Session.Resources[0].Pool.State.Remaining = 0
	mode := health.ClampCurrent
	step := progression.Step{ClassID: "wizard", HPMode: health.Fixed}
	// Obtain IDs from the trusted target, never from untrusted client definitions.
	targetSelection := s
	targetSelection.Steps = append(append([]progression.Step(nil), s.Steps...), step)
	target, err := InitialStarterSession(in, d, targetSelection)
	if err != nil {
		t.Fatal(err)
	}
	spellID := target.Session.Resources[0].Pool.Definition.ID
	policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode}, NewRemaining: map[string]int64{"hit-dice:wizard": 1, spellID: 0}}
	r, err := AdvanceStarterSession(in, d, s, step, initial.Session, Conditions{Status: health.ActiveLife}, policies)
	if err != nil {
		t.Fatal(err)
	}
	if r.Session.Resources[0].Pool.Definition.ID != spellID || r.Session.Resources[0].Pool.State.Remaining != 0 || r.Session.Resources[1].Pool.State.Remaining != 0 || r.Session.HitDice[1].Pool.State.Remaining != 1 {
		t.Fatal(r)
	}
	if err := validateStarterSession(r.Session, target.Session); err != nil {
		t.Fatal(err)
	}
	// The next wizard level expands an existing slot pool, not its spent balance.
	policies.NewRemaining = nil
	policies.Resize.Resources = map[string]resource.ResizeMode{"hit-dice:wizard": resource.PreserveSpent, spellID: resource.PreserveRemaining}
	next, err := AdvanceStarterSession(in, d, r.Selection, step, r.Session, r.Conditions, policies)
	if err != nil || next.Session.Resources[0].Pool.State.Remaining != 0 || next.Session.Resources[1].Pool.State.Remaining != 0 {
		t.Fatal(next, err)
	}
}

func TestStarterAdvancementRejectsInvalidInputsAtomically(t *testing.T) {
	in, d, s := starterSessionFixture(t, ruleset.DnD2024)
	s.Steps = s.Steps[:1]
	initial, err := InitialStarterSession(in, d, s)
	if err != nil {
		t.Fatal(err)
	}
	step := progression.Step{ClassID: "fighter", HPMode: health.Fixed}
	for _, name := range []string{"missing hp", "missing pool", "extra policy", "extra balance", "forged metadata", "invalid balance", "invalid step", "exhaustion", "life transition"} {
		t.Run(name, func(t *testing.T) {
			current := copySession(initial.Session)
			mode := health.ClampCurrent
			p := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{"hit-dice:fighter": resource.PreserveSpent}}, NewRemaining: map[string]int64{progression.ActionSurgePoolID: 1}}
			c := Conditions{Status: health.ActiveLife}
			st := step
			switch name {
			case "missing hp":
				p.Resize.HP = nil
			case "missing pool":
				p.Resize.Resources = nil
			case "extra policy":
				p.Resize.Resources[progression.SecondWindPoolID] = resource.PreserveSpent
			case "extra balance":
				p.NewRemaining = map[string]int64{"unknown": 0}
			case "forged metadata":
				current.HitDice[0].Sides = 12
			case "invalid balance":
				current.Resources[0].Pool.State.Remaining = -1
			case "invalid step":
				st.SubclassID = "champion"
			case "exhaustion":
				c.Exhaustion = 7
			case "life transition":
				current.HP.Current = 0
				c.Status = health.UnstableLife
				c.Failures = 2
				mode = health.PreserveMissing
			}
			before := copySession(current)
			r, err := AdvanceStarterSession(in, d, s, st, current, c, p)
			if err == nil || !reflect.DeepEqual(r, StarterAdvancement{}) || !reflect.DeepEqual(current, before) {
				t.Fatal(r, err)
			}
		})
	}
	// Zero HP and death-save counters survive a non-healing level-up.
	initial.Session.HP.Current = 0
	c := Conditions{Status: health.UnstableLife, Failures: 2, Successes: 1}
	mode := health.ClampCurrent
	p := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{"hit-dice:fighter": resource.PreserveSpent}}, NewRemaining: map[string]int64{progression.ActionSurgePoolID: 1}}
	r, err := AdvanceStarterSession(in, d, s, step, initial.Session, c, p)
	if err != nil || r.Session.HP.Current != 0 || r.Conditions != c {
		t.Fatal(r, err)
	}
}

func TestStarterAdvancementRequiresExactNewBalances(t *testing.T) {
	in, d, s := starterSessionFixture(t, ruleset.DnD2024)
	s.Steps = []progression.Step{{ClassID: "wizard", HPMode: health.First}}
	initial, err := InitialStarterSession(in, d, s)
	if err != nil {
		t.Fatal(err)
	}
	mode := health.ClampCurrent
	for _, balances := range []map[string]int64{nil, {"hit-dice:fighter": 1}, {"hit-dice:fighter": 2, progression.SecondWindPoolID: 0}, {"hit-dice:fighter": 1, progression.SecondWindPoolID: -1}} {
		r, err := AdvanceStarterSession(in, d, s, progression.Step{ClassID: "fighter", HPMode: health.Fixed}, initial.Session, Conditions{Status: health.ActiveLife}, StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode}, NewRemaining: balances})
		if err == nil || !reflect.DeepEqual(r, StarterAdvancement{}) {
			t.Fatal(r, err)
		}
	}
}

func TestStarterAdvancementUnlimitedRage2014(t *testing.T) {
	in, d, s := starterSessionFixture(t, ruleset.DnD2014)
	s.Steps = nil
	in.Base.STR, in.Base.DEX, in.Base.CON, in.Base.INT, in.Base.WIS, in.Base.CHA = 14, 12, 14, 10, 10, 10
	for level := 1; level <= 19; level++ {
		step := progression.Step{ClassID: "barbarian", HPMode: health.Fixed}
		switch level {
		case 1:
			step.HPMode = health.First
		case 3:
			step.SubclassID = "berserker"
		case 4, 8:
			step.ASI = []progression.Increase{{Stat: effect.INT, Amount: 2}}
		case 12, 16, 19:
			step.ASI = []progression.Increase{{Stat: effect.WIS, Amount: 2}}
		}
		s.Steps = append(s.Steps, step)
	}
	initial, err := InitialStarterSession(in, d, s)
	if err != nil {
		t.Fatal(err)
	}
	const id = "class:barbarian:rage"
	if initial.Preview.Snapshot.Capacities[id] != 6 {
		t.Fatal("expected finite rage at level 19")
	}
	mode := health.ClampCurrent
	p := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{"hit-dice:barbarian": resource.PreserveSpent}}}
	r, err := AdvanceStarterSession(in, d, s, progression.Step{ClassID: "barbarian", HPMode: health.Fixed}, initial.Session, Conditions{Status: health.ActiveLife}, p)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r.Preview.Snapshot.Capacities[id]; ok {
		t.Fatal("finite rage retained after level 20")
	}
	for _, pool := range r.Session.Resources {
		if pool.Pool.Definition.ID == id {
			t.Fatal("retired rage balance retained")
		}
	}
}

package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

func activationFixture() Activation {
	return Activation{
		Sequence: 1,
		Instance: lifecycle.Effect{ID: "cast-1", SourceID: "ring", Triggers: []lifecycle.Trigger{{Kind: lifecycle.LongRest}}},
		Source: effect.Source{ID: "ring", Name: "Ring", Kind: effect.Item, Bonuses: []effect.NumericEffect{
			{ID: "temp-ac", Target: effect.Target{Kind: effect.ArmorClass}, Fixed: 2, Group: "temporary-ac"},
		}},
	}
}

func TestActivateAndCompleteRest(t *testing.T) {
	d := documentFixture(t)
	a := activationFixture()
	active, err := ActivateEffect(d, a, ResizePolicies{})
	if err != nil {
		t.Fatal(err)
	}
	snap, err := CalculateWithLifecycle(active.Config, active.Lifecycle.State, active.Lifecycle.Bindings)
	if err != nil || snap.AC.AC != 17 || active.Lifecycle.State.Sequence != 1 || len(active.Lifecycle.Bindings) != 1 {
		t.Fatal(snap, err)
	}
	// The expired instance remains bound and cannot be reactivated with its ID.
	ended, err := CompleteRestWithLifecycle(active, CompletedRest{Sequence: 2, Event: resource.LongRest})
	if err != nil {
		t.Fatal(err)
	}
	snap, err = CalculateWithLifecycle(ended.Config, ended.Lifecycle.State, ended.Lifecycle.Bindings)
	if err != nil || snap.AC.AC != 15 || ended.Session.HP.Current != 24 || ended.Session.HP.Temporary != 0 ||
		ended.Lifecycle.State.Sequence != 2 || len(ended.Lifecycle.State.Active) != 0 || len(ended.Lifecycle.Bindings) != 1 {
		t.Fatal(ended, snap, err)
	}
	a.Sequence = 3
	if _, err := ActivateEffect(ended, a, ResizePolicies{}); err == nil {
		t.Fatal("reused retired instance")
	}
	a.Instance.ID = "cast-2"
	if _, err := ActivateEffect(ended, a, ResizePolicies{}); err == nil {
		t.Fatal("reused contribution ID")
	}
	a.Source.Bonuses[0].ID = "temp-ac-2"
	next, err := ActivateEffect(ended, a, ResizePolicies{})
	if err != nil || len(next.Lifecycle.Bindings) != 2 {
		t.Fatal(next, err)
	}
	next.Config.Sources[1].Bonuses[0].Fixed = 99
	next.Lifecycle.State.Active[0].Triggers[0].Kind = lifecycle.ShortRest
	if d.Config.Sources[1].Bonuses[0].Fixed != 3 || a.Instance.Triggers[0].Kind != lifecycle.LongRest || len(d.Lifecycle.Bindings) != 0 {
		t.Fatal("aliased inputs")
	}
}

func TestActivationConflictsAndResize(t *testing.T) {
	d := documentFixture(t)
	a := activationFixture()
	active, err := ActivateEffect(d, a, ResizePolicies{})
	if err != nil {
		t.Fatal(err)
	}
	a.Sequence = 2
	a.Instance.ID = "cast-2"
	a.Source.Bonuses[0].ID = "temp-ac-2"
	if out, err := ActivateEffect(active, a, ResizePolicies{}); err == nil || !reflect.DeepEqual(out, Document{}) {
		t.Fatal("exclusive group conflict accepted", out, err)
	}
	a = activationFixture()
	a.Source.Bonuses[0].Target = effect.Target{Kind: effect.MaximumHP}
	a.Source.Bonuses[0].Group = ""
	if _, err := ActivateEffect(d, a, ResizePolicies{}); err == nil {
		t.Fatal("inferred HP policy")
	}
	mode := health.PreserveMissing
	withHP, err := ActivateEffect(d, a, ResizePolicies{HP: &mode})
	if err != nil || withHP.Session.HP.Maximum != 26 || withHP.Session.HP.Current != 12 {
		t.Fatal(withHP, err)
	}
	if out, err := CompleteRestWithLifecycle(withHP, CompletedRest{Sequence: 2, Event: resource.LongRest}); err == nil || !reflect.DeepEqual(out, Document{}) {
		t.Fatal("ambiguous rest ordering accepted", out, err)
	}
	if withHP.Lifecycle.State.Sequence != 1 || len(withHP.Lifecycle.State.Active) != 1 {
		t.Fatal("input changed")
	}
}

func TestActivationRejectsMalformedInputs(t *testing.T) {
	for _, change := range []func(*Activation){
		func(a *Activation) { a.Sequence = 2 },
		func(a *Activation) { a.Instance.Triggers = nil },
		func(a *Activation) { a.Instance.SourceID = "wrong" },
		func(a *Activation) { a.Source.Name = "changed" },
		func(a *Activation) { a.Source.Bonuses = nil },
		func(a *Activation) { a.Source.Bonuses[0].ID = "ac" },
		func(a *Activation) { a.Source.Bonuses[0].Condition = "missing" },
	} {
		a := activationFixture()
		change(&a)
		if out, err := ActivateEffect(documentFixture(t), a, ResizePolicies{}); err == nil || !reflect.DeepEqual(out, Document{}) {
			t.Fatal("accepted malformed activation", out, err)
		}
	}
}

func TestRestRecoveryAndFailure(t *testing.T) {
	d := documentFixture(t)
	a := activationFixture()
	a.Instance.Triggers[0].Kind = lifecycle.ShortRest
	active, err := ActivateEffect(d, a, ResizePolicies{})
	if err != nil {
		t.Fatal(err)
	}
	if out, err := CompleteRestWithLifecycle(active, CompletedRest{Sequence: 2, Event: resource.ShortRest, Inputs: map[string]resource.RecoveryInput{"wind": {}}}); err == nil || !reflect.DeepEqual(out, Document{}) {
		t.Fatal("unexpected recovery input accepted", out, err)
	}
	out, err := CompleteRestWithLifecycle(active, CompletedRest{Sequence: 2, Event: resource.ShortRest})
	if err != nil || out.Session.Resources[0].Pool.State.Remaining != 3 || out.Session.HP != active.Session.HP || len(out.Lifecycle.State.Active) != 0 {
		t.Fatal(out, err)
	}
	if _, err := CompleteRestWithLifecycle(out, CompletedRest{Sequence: 2, Event: resource.ShortRest}); err == nil {
		t.Fatal("repeated rest sequence")
	}
}

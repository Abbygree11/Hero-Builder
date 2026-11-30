package application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

func actionCommands() (character.Document, ActivationCommand, CompletedRestCommand) {
	d := testDocument()
	d.Session.Resources[0].Rules = []resource.RecoveryRule{{Event: resource.LongRest, Mode: resource.FullRecovery}}
	d.Session.Resources[0].Pool.State.Remaining = 1
	d.Session.HP.Temporary = 2
	meta := TransitionMeta{OperationID: "activate", ExpectedRevision: 1, Schema: character.SchemaVersion, Profile: d.Profile}
	a := ActivationCommand{
		Meta: meta,
		Activation: character.Activation{
			Sequence: 1,
			Instance: lifecycle.Effect{ID: "cast-1", SourceID: "spell", Triggers: []lifecycle.Trigger{{Kind: lifecycle.LongRest}}},
			Source: effect.Source{ID: "spell", Name: "Spell", Kind: effect.Spell, Bonuses: []effect.NumericEffect{
				{ID: "ac-1", Target: effect.Target{Kind: effect.ArmorClass}, Fixed: 2},
			}},
		},
	}
	meta.OperationID = "rest"
	meta.ExpectedRevision = 2
	r := CompletedRestCommand{Meta: meta, Rest: character.CompletedRest{Sequence: 2, Event: resource.LongRest}}
	return d, a, r
}

func testLifecycleActions(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	d, a, r := actionCommands()
	if _, err := s.Create(ctx, "owner", "create", d); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExecuteActivation(ctx, "other", d.ID, a, character.ResizePolicies{}); !errors.Is(err, ErrNotFound) {
		t.Fatal("ownership", err)
	}
	active, err := s.ExecuteActivation(ctx, "owner", d.ID, a, character.ResizePolicies{})
	if err != nil || active.Revision != 2 || active.Document.Lifecycle.State.Sequence != 1 {
		t.Fatal(active, err)
	}
	bad := r
	bad.Rest.Sequence = 3
	if _, err := s.ExecuteCompletedRest(ctx, "owner", d.ID, bad); !errors.Is(err, ErrInvalid) {
		t.Fatal("invalid sequence", err)
	}
	if _, err := s.ExecuteCompletedRest(ctx, "other", d.ID, r); !errors.Is(err, ErrNotFound) {
		t.Fatal("rest ownership", err)
	}
	got, err := s.ExecuteCompletedRest(ctx, "owner", d.ID, r)
	if err != nil || got.Revision != 3 || got.Document.Session.HP.Current != 12 || got.Document.Session.HP.Temporary != 0 ||
		got.Document.Session.Resources[0].Pool.State.Remaining != 3 || len(got.Document.Lifecycle.State.Active) != 0 ||
		got.Document.Lifecycle.State.Sequence != 2 || len(got.Document.Lifecycle.Bindings) != 1 {
		t.Fatal(got, err)
	}
	replay, err := s.ExecuteActivation(ctx, "owner", d.ID, a, character.ResizePolicies{})
	if err != nil || !reflect.DeepEqual(replay, active) {
		t.Fatal("activation receipt", replay, err)
	}
	replay, err = s.ExecuteCompletedRest(ctx, "owner", d.ID, r)
	if err != nil || !reflect.DeepEqual(replay, got) {
		t.Fatal("rest receipt", replay, err)
	}
	bad = r
	bad.Rest.Event = resource.ShortRest
	if _, err := s.ExecuteCompletedRest(ctx, "owner", d.ID, bad); !errors.Is(err, ErrOperationReuse) {
		t.Fatal("rest payload reuse", err)
	}
	a.Meta.OperationID = "new-activation"
	a.Meta.ExpectedRevision = 3
	a.Activation.Sequence = 3
	if _, err := s.ExecuteActivation(ctx, "owner", d.ID, a, character.ResizePolicies{}); !errors.Is(err, ErrInvalid) {
		t.Fatal("retired instance reactivation", err)
	}
	loaded, err := s.Load(ctx, "owner", d.ID)
	if err != nil || !reflect.DeepEqual(loaded, got) {
		t.Fatal("failed command changed state", loaded, err)
	}
}

func TestMemoryLifecycleActions(t *testing.T) {
	testLifecycleActions(t, NewMemoryStore())
}

func TestPostgresLifecycleActions(t *testing.T) {
	db, _ := postgresFixture(t)
	testLifecycleActions(t, NewPostgresStore(db))
}

func TestPostgresRestReceiptRollback(t *testing.T) {
	db, _ := postgresFixture(t)
	ctx := context.Background()
	s := New(NewPostgresStore(db))
	d, a, r := actionCommands()
	if _, err := s.Create(ctx, "owner", "create", d); err != nil {
		t.Fatal(err)
	}
	active, err := s.ExecuteActivation(ctx, "owner", d.ID, a, character.ResizePolicies{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "ALTER TABLE operation_receipts ADD CONSTRAINT test_rest_receipt CHECK (operation_id <> 'rest')"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExecuteCompletedRest(ctx, "owner", d.ID, r); err == nil {
		t.Fatal("receipt failure did not roll back")
	}
	loaded, err := s.Load(ctx, "owner", d.ID)
	if err != nil || !reflect.DeepEqual(loaded, active) {
		t.Fatal("partial rest persisted", loaded, err)
	}
	if _, err := db.ExecContext(ctx, "ALTER TABLE operation_receipts DROP CONSTRAINT test_rest_receipt"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.ExecuteCompletedRest(ctx, "owner", d.ID, r); err != nil || got.Revision != 3 {
		t.Fatal(got, err)
	}
}

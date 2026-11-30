package application

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func lifecycleCommandFixture() (character.Document, LifecycleCommand, character.ResizePolicies) {
	d := testDocument()
	d.Config.Sources = []effect.Source{
		{ID: "spell", Name: "Spell", Kind: effect.Spell, Bonuses: []effect.NumericEffect{
			{ID: "hp", Target: effect.Target{Kind: effect.MaximumHP}, Fixed: 5},
			{ID: "pool", Target: effect.Target{Kind: effect.ResourceCapacity, ID: "pool"}, Fixed: 1},
			{ID: "ac", Target: effect.Target{Kind: effect.ArmorClass}, Fixed: 1},
		}},
	}
	d.Lifecycle = character.LifecycleData{
		State: lifecycle.State{Active: []lifecycle.Effect{
			{ID: "temporary", SourceID: "spell", Triggers: []lifecycle.Trigger{{Kind: lifecycle.GameSeconds, Remaining: 60}}},
		}},
		Bindings: []character.EffectBinding{
			{InstanceID: "temporary", SourceID: "spell", EffectID: "hp"},
			{InstanceID: "temporary", SourceID: "spell", EffectID: "pool"},
		},
	}
	d.Session.HP.Maximum = 17
	d.Session.HP.Current = 16
	d.Session.HP.Temporary = 2
	d.Session.Resources[0].Pool.State = resource.State{Capacity: 4, Remaining: 3}
	c := LifecycleCommand{OperationID: "expire", ExpectedRevision: 1, Schema: character.SchemaVersion, Profile: d.Profile, Event: lifecycle.Event{Sequence: 1, Kind: lifecycle.GameSeconds, Amount: 60}}
	mode := health.PreserveMissing
	p := character.ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{"pool": resource.PreserveSpent}}
	return d, c, p
}

func testLifecycleCommand(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	d, c, p := lifecycleCommandFixture()
	created, err := s.Create(ctx, "owner", "create", d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExecuteLifecycle(ctx, "other", d.ID, c, p); !errors.Is(err, ErrNotFound) {
		t.Fatal("ownership", err)
	}
	if _, err := s.ExecuteLifecycle(ctx, "owner", d.ID, c, character.ResizePolicies{}); !errors.Is(err, ErrInvalid) {
		t.Fatal("missing resize policy", err)
	}
	bad := c
	bad.Event.Sequence = 2
	if _, err := s.ExecuteLifecycle(ctx, "owner", d.ID, bad, p); !errors.Is(err, ErrInvalid) {
		t.Fatal("event gap", err)
	}
	bad = c
	bad.Profile = ruleset.Ref{}
	if _, err := s.ExecuteLifecycle(ctx, "owner", d.ID, bad, p); !errors.Is(err, ErrInvalid) {
		t.Fatal("profile", err)
	}
	bad = c
	bad.ExpectedRevision++
	if _, err := s.ExecuteLifecycle(ctx, "owner", d.ID, bad, p); !errors.Is(err, ErrConflict) {
		t.Fatal("revision", err)
	}
	loaded, err := s.Load(ctx, "owner", d.ID)
	if err != nil || !reflect.DeepEqual(loaded, created) {
		t.Fatal("failed command changed state", loaded, err)
	}
	got, err := s.ExecuteLifecycle(ctx, "owner", d.ID, c, p)
	if err != nil {
		t.Fatal(err)
	}
	if got.Revision != 2 || got.Document.Lifecycle.State.Sequence != 1 || len(got.Document.Lifecycle.State.Active) != 0 ||
		got.Document.Session.HP != (health.State{Maximum: 12, Current: 11, Temporary: 2}) ||
		got.Document.Session.Resources[0].Pool.State != (resource.State{Capacity: 3, Remaining: 2}) ||
		!reflect.DeepEqual(got.Document.Lifecycle.Bindings, d.Lifecycle.Bindings) {
		t.Fatal("incorrect transition", got)
	}
	snapshot, err := character.CalculateWithLifecycle(got.Document.Config, got.Document.Lifecycle.State, got.Document.Lifecycle.Bindings)
	if err != nil || snapshot.AC.AC != 11 {
		t.Fatal("independent bonus lost", snapshot, err)
	}
	if _, err := s.Execute(ctx, "owner", d.ID, command(c.OperationID, 2, SetCurrentHP, "", 5)); !errors.Is(err, ErrOperationReuse) {
		t.Fatal("cross-command operation reuse", err)
	}
	if _, err := s.Execute(ctx, "owner", d.ID, command("hp", 2, SetCurrentHP, "", 5)); err != nil {
		t.Fatal(err)
	}
	replay, err := New(store).ExecuteLifecycle(ctx, "owner", d.ID, c, p)
	if err != nil || !reflect.DeepEqual(replay, got) {
		t.Fatal("incorrect original receipt", replay, err)
	}
	bad = c
	bad.Event.Amount++
	if _, err := s.ExecuteLifecycle(ctx, "owner", d.ID, bad, p); !errors.Is(err, ErrOperationReuse) {
		t.Fatal("changed event accepted", err)
	}
	mode := health.ClampCurrent
	changed := p
	changed.HP = &mode
	if _, err := s.ExecuteLifecycle(ctx, "owner", d.ID, c, changed); !errors.Is(err, ErrOperationReuse) {
		t.Fatal("changed policy accepted", err)
	}
	bad = c
	bad.OperationID = "duplicate-event"
	bad.ExpectedRevision = 3
	if _, err := s.ExecuteLifecycle(ctx, "owner", d.ID, bad, character.ResizePolicies{}); !errors.Is(err, ErrInvalid) {
		t.Fatal("sequence replay accepted", err)
	}
	loaded, err = s.Load(ctx, "owner", d.ID)
	if err != nil || loaded.Revision != 3 || loaded.Document.Session.HP.Current != 5 || loaded.Document.Lifecycle.State.Sequence != 1 {
		t.Fatal("replay overwrote newer state", loaded, err)
	}
}

func testConcurrentLifecycle(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	d, c, p := lifecycleCommandFixture()
	if _, err := s.Create(ctx, "owner", "create", d); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, id := range []string{"a", "b"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			cmd := c
			cmd.OperationID = id
			_, err := s.ExecuteLifecycle(ctx, "owner", d.ID, cmd, p)
			results <- err
		}(id)
	}
	wg.Wait()
	close(results)
	success, conflicts := 0, 0
	for err := range results {
		switch {
		case err == nil:
			success++
		case errors.Is(err, ErrConflict):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	loaded, err := s.Load(ctx, "owner", d.ID)
	if err != nil || success != 1 || conflicts != 1 || loaded.Revision != 2 || loaded.Document.Lifecycle.State.Sequence != 1 {
		t.Fatal(success, conflicts, loaded, err)
	}
}

func TestMemoryLifecycleCommand(t *testing.T) {
	testLifecycleCommand(t, NewMemoryStore())
}

func TestPostgresLifecycleCommand(t *testing.T) {
	db, _ := postgresFixture(t)
	testLifecycleCommand(t, NewPostgresStore(db))
}

func TestMemoryConcurrentLifecycle(t *testing.T) {
	testConcurrentLifecycle(t, NewMemoryStore())
}

func TestPostgresConcurrentLifecycle(t *testing.T) {
	db, _ := postgresFixture(t)
	testConcurrentLifecycle(t, NewPostgresStore(db))
}

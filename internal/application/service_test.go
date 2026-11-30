package application

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func testDocument() character.Document {
	return character.Document{
		Schema:     character.SchemaVersion,
		Profile:    ruleset.DevelopmentRef(),
		ID:         "char",
		Name:       "Example",
		Conditions: character.Conditions{Status: health.ActiveLife},
		Config: character.Input{
			Base:           ability.Scores{STR: 10, DEX: 10, CON: 14, INT: 10, WIS: 10, CHA: 10},
			History:        health.History{{ClassID: "class", HitDie: 10, Mode: health.First, Constitution: 14}},
			SelectedAC:     "equipment:unarmored",
			BaseCapacities: map[string]int64{"pool": 3},
		},
		Session: rest.State{HP: health.State{Maximum: 12, Current: 8}, ConstitutionModifier: 2, Resources: []resource.Recoverable{{Pool: resource.Pool{Definition: resource.Definition{ID: "pool", SourceID: "class", Name: "Pool", Kind: resource.ClassFeature}, State: resource.State{Capacity: 3, Remaining: 3}}}}},
	}
}

func command(id string, rev int64, kind CommandKind, pool string, value int64) Command {
	return Command{OperationID: id, ExpectedRevision: rev, Schema: character.SchemaVersion, Profile: ruleset.DevelopmentRef(), Kind: kind, PoolID: pool, Value: value}
}

func TestServiceReceipts(t *testing.T) {
	testServiceReceipts(t, NewMemoryStore())
}

func testServiceReceipts(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	d := testDocument()
	r, err := s.Create(ctx, "owner", "create", d)
	if err != nil || r.Revision != 1 {
		t.Fatal(r, err)
	}
	c := command("spend", 1, SpendResource, "pool", 1)
	r, err = s.Execute(ctx, "owner", d.ID, c)
	if err != nil || r.Revision != 2 || r.Document.Profile != d.Profile || r.Document.Session.Resources[0].Pool.State.Remaining != 2 {
		t.Fatal(r, err)
	}
	r.Document.Session.Resources[0].Pool.State.Remaining = 0
	r, err = s.Execute(ctx, "owner", d.ID, command("hp", 2, SetCurrentHP, "", 5))
	if err != nil || r.Revision != 3 || r.Document.Session.HP.Current != 5 {
		t.Fatal(r, err)
	}
	r, err = s.Execute(ctx, "owner", d.ID, c)
	if err != nil || r.Revision != 2 || r.Document.Session.HP.Current != 8 || r.Document.Session.Resources[0].Pool.State.Remaining != 2 {
		t.Fatal(r, err)
	}
	r, err = s.Create(ctx, "owner", "create", d)
	if err != nil || r.Revision != 1 || r.Document.Session.Resources[0].Pool.State.Remaining != 3 {
		t.Fatal(r, err)
	}
	c.Value = 2
	if _, err := s.Execute(ctx, "owner", d.ID, c); !errors.Is(err, ErrOperationReuse) {
		t.Fatal(err)
	}
	d.Name = "changed"
	if _, err := s.Create(ctx, "owner", "create", d); !errors.Is(err, ErrOperationReuse) {
		t.Fatal(err)
	}
	r, err = s.Load(ctx, "owner", d.ID)
	if err != nil || r.Revision != 3 || r.Document.Session.Resources[0].Pool.State.Remaining != 2 {
		t.Fatal(r, err)
	}
}

func TestServiceRejectsAndOwnership(t *testing.T) {
	testServiceRejectsAndOwnership(t, NewMemoryStore())
}

func testServiceRejectsAndOwnership(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	d := testDocument()
	if _, err := s.Create(ctx, "owner", "create", d); err != nil {
		t.Fatal(err)
	}
	for _, c := range []Command{command("bad", 1, SetCurrentHP, "", 13), command("bad", 1, SetRemaining, "pool", 4), command("bad", 1, SpendResource, "missing", 1), command("bad", 1, SpendResource, "pool", 4), command("bad", 1, SetTemporaryHP, "", -1)} {
		if _, err := s.Execute(ctx, "owner", d.ID, c); !errors.Is(err, ErrInvalid) {
			t.Fatal(c, err)
		}
	}
	badProfile := command("bad-profile", 1, SetCurrentHP, "", 1)
	badProfile.Profile = ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2024, Version: ruleset.InitialVersion}
	if _, err := s.Execute(ctx, "owner", d.ID, badProfile); !errors.Is(err, ErrInvalid) {
		t.Fatal("planned profile command accepted", err)
	}
	if _, err := s.Load(ctx, "other", d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := s.Execute(ctx, "other", d.ID, command("bad", 1, SetCurrentHP, "", 0)); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, "other", "create", d); !errors.Is(err, ErrExists) {
		t.Fatal(err)
	}
	r, err := s.Load(ctx, "owner", d.ID)
	if err != nil || r.Revision != 1 || r.Document.Session.HP.Current != 8 {
		t.Fatal(r, err)
	}
	r, err = s.Execute(ctx, "owner", d.ID, command("bad", 1, SetCurrentHP, "", 8))
	if err != nil || r.Revision != 2 {
		t.Fatal(r, err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.Execute(cancelled, "owner", d.ID, command("cancel", 2, SetTemporaryHP, "", 1)); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestConcurrentRevision(t *testing.T) {
	testConcurrentRevision(t, NewMemoryStore())
}

func testConcurrentRevision(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	d := testDocument()
	if _, err := s.Create(ctx, "owner", "create", d); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, id := range []string{"a", "b"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			_, err := s.Execute(ctx, "owner", d.ID, command(id, 1, SpendResource, "pool", 1))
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
			var conflict Conflict
			if !errors.As(err, &conflict) || conflict.Revision != 2 {
				t.Fatal(err)
			}
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	r, err := s.Load(ctx, "owner", d.ID)
	if err != nil || success != 1 || conflicts != 1 || r.Revision != 2 || r.Document.Session.Resources[0].Pool.State.Remaining != 2 {
		t.Fatal(r, err, success, conflicts)
	}
}

func TestMemoryRollback(t *testing.T) {
	ctx := context.Background()
	m := NewMemoryStore()
	op := Operation{ID: "create"}
	if _, err := m.Create(ctx, "owner", "id", op, []byte("original")); err != nil {
		t.Fatal(err)
	}
	op = Operation{ID: "update", ExpectedRevision: 1}
	_, err := m.Execute(ctx, "owner", "id", op, func(b []byte) ([]byte, error) {
		b[0] = 'X'
		return b, ErrInvalid
	})
	if !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	r, err := m.Load(ctx, "owner", "id")
	if err != nil || r.Revision != 1 || string(r.Data) != "original" {
		t.Fatal(r, err)
	}
	r, err = m.Execute(ctx, "owner", "id", op, func(b []byte) ([]byte, error) { return []byte("next"), nil })
	if err != nil || r.Revision != 2 {
		t.Fatal(r, err)
	}
	r.Data[0] = 'X'
	again, err := m.Execute(ctx, "owner", "id", op, func(b []byte) ([]byte, error) { t.Fatal("replayed"); return nil, nil })
	if err != nil || string(again.Data) != "next" {
		t.Fatal(again, err)
	}
}

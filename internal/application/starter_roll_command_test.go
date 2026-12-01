package application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func testStarterRollReceipt(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		id := "roll-" + string(edition)
		d := completeApplicationDraft(edition)
		p := d.Progression.Profile
		if _, err := s.CreateBuilderDraft(ctx, "owner", "create", id, "Hero", d); err != nil {
			t.Fatal(err)
		}
		initial, err := s.ExecuteStarterForVerification(ctx, "owner", id, StarterVerificationCommand{OperationID: "init", ExpectedRevision: 1, Profile: p, Kind: InitializeStarter})
		if err != nil {
			t.Fatal(err)
		}
		c := StarterRollCommand{OperationID: "digital", ExpectedRevision: initial.Revision, Profile: p, Request: roll.Request{D20: true, Advantage: true}}
		draws := 0
		rng := func(sides int) (int, error) {
			draws++
			return 6 + draws, nil
		}
		if _, err := s.executeStarterRoll(ctx, "other", id, c, rng); !errors.Is(err, ErrNotFound) || draws != 0 {
			t.Fatal(err, draws)
		}
		out, err := s.executeStarterRoll(ctx, "owner", id, c, rng)
		if err != nil || draws != 2 || out.Document.Starter.RollHistory[0].Free.Result.Total != 8 || out.Document.Starter.RollHistory[0].Free.Result.Source != roll.DigitalSource {
			t.Fatal(out, err, draws)
		}
		replay, err := s.executeStarterRoll(ctx, "owner", id, c, rng)
		if err != nil || draws != 2 || !reflect.DeepEqual(replay, out) {
			t.Fatal(replay, err, draws)
		}
		bad := c
		bad.Request.Disadvantage = true
		if _, err := s.executeStarterRoll(ctx, "owner", id, bad, rng); !errors.Is(err, ErrOperationReuse) || draws != 2 {
			t.Fatal(err, draws)
		}
		bad = c
		bad.OperationID = "stale"
		if _, err := s.executeStarterRoll(ctx, "owner", id, bad, rng); !errors.Is(err, ErrConflict) || draws != 2 {
			t.Fatal(err, draws)
		}
		manual := c
		manual.OperationID, manual.ExpectedRevision = "manual", out.Revision
		manual.Faces = &roll.Faces{D20: []int{1, 3}}
		next, err := s.executeStarterRoll(ctx, "owner", id, manual, rng)
		if err != nil || draws != 2 || len(next.Document.Starter.RollHistory) != 2 || next.Document.Starter.RollHistory[1].Free.Result.Source != roll.ManualSource {
			t.Fatal(next, err, draws)
		}
		failed := c
		failed.OperationID, failed.ExpectedRevision = "rng-failed", next.Revision
		if _, err := s.executeStarterRoll(ctx, "owner", id, failed, func(int) (int, error) { return 0, errors.New("rng failure") }); !errors.Is(err, ErrInvalid) {
			t.Fatal(err)
		}
		loaded, err := s.LoadStarterForVerification(ctx, "owner", id)
		if err != nil || !reflect.DeepEqual(loaded, next) {
			t.Fatal(loaded, err)
		}
	}
}

func TestStarterRollReceiptMemory(t *testing.T) {
	testStarterRollReceipt(t, NewMemoryStore())
}

func TestStarterRollReceiptPostgres(t *testing.T) {
	db, _ := postgresFixture(t)
	testStarterRollReceipt(t, NewPostgresStore(db))
}

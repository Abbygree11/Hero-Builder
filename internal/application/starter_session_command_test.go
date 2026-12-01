package application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func testPersistedSession(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	id := "session-hero"
	d := completeApplicationDraft(ruleset.DnD2024)
	p := d.Progression.Profile
	if _, err := s.CreateBuilderDraft(ctx, "owner", "create", id, "Hero", d); err != nil {
		t.Fatal(err)
	}
	init, err := s.ExecuteStarterForVerification(ctx, "owner", id, StarterVerificationCommand{OperationID: "init", ExpectedRevision: 1, Profile: p, Kind: InitializeStarter})
	if err != nil {
		t.Fatal(err)
	}
	run := func(c StarterSessionCommand) Result {
		t.Helper()
		c.Profile = p
		r, err := s.ExecuteStarterSessionForVerification(ctx, "owner", id, c)
		if err != nil {
			t.Fatal(c, err)
		}
		return r
	}
	mode := action.Tracked
	run(StarterSessionCommand{OperationID: "track", ExpectedRevision: 2, Tracking: &mode})
	turn := run(StarterSessionCommand{OperationID: "turn", ExpectedRevision: 3, Turn: &StarterTurnCommand{Sequence: 1, Movement: 30}})
	if turn.Document.Starter.Turn.TurnOwner != id || !turn.Document.Starter.Turn.MainAvailable || !turn.Document.Starter.Turn.ReactionAvailable {
		t.Fatal(turn)
	}
	yes := true
	stone := StarterSessionCommand{OperationID: "stone", ExpectedRevision: 4, Profile: p, Stonecunning: &yes}
	r := run(stone)
	if r.Document.Starter.Turn.BonusAvailable || r.Document.Starter.Remaining[character.StonecunningPoolID] != 1 {
		t.Fatal(r)
	}
	cast := StarterSessionCommand{OperationID: "cast", ExpectedRevision: 5, Profile: p, Cast: &StarterCastCommand{AccessID: "origin:magic-initiate:bless", PoolID: character.MagicInitiatePoolID, Gate: action.Gate{Eligible: true}}}
	r = run(cast)
	if r.Document.Starter.Remaining[character.MagicInitiatePoolID] != 0 || r.Document.Starter.Turn.MainAvailable || len(r.Document.Starter.Turn.Casts) != 1 || r.Document.Starter.Turn.Casts[0].UsesSlot {
		t.Fatal(r)
	}
	if replay := run(cast); replay.Revision != 6 || !reflect.DeepEqual(replay.Document, r.Document) {
		t.Fatal(replay)
	}
	bad := cast
	bad.OperationID, bad.ExpectedRevision = "new-cast", 6
	if _, err := s.ExecuteStarterSessionForVerification(ctx, "owner", id, bad); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	bad = cast
	bad.Cast = &StarterCastCommand{AccessID: "origin:magic-initiate:guidance", Gate: action.Gate{Eligible: true}}
	if _, err := s.ExecuteStarterSessionForVerification(ctx, "owner", id, bad); !errors.Is(err, ErrOperationReuse) {
		t.Fatal(err)
	}
	if _, err := s.ExecuteStarterSessionForVerification(ctx, "other", id, stone); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	r = run(StarterSessionCommand{OperationID: "time", ExpectedRevision: 6, Time: &StarterTimeCommand{Sequence: 1, Seconds: 600}})
	if len(r.Document.Starter.Lifecycle.Active) != 0 {
		t.Fatal(r)
	}
	mode = action.Untracked
	run(StarterSessionCommand{OperationID: "leave", ExpectedRevision: 7, Tracking: &mode})
	rest := StarterSessionCommand{OperationID: "rest", ExpectedRevision: 8, Profile: p, Rest: &StarterRestCommand{Completed: character.ConfirmedStarterRest{Event: resource.LongRest}, Sequence: 2, Seconds: 28800}}
	r = run(rest)
	if r.Revision != 9 || r.Document.Starter.Lifecycle.Sequence != 3 || r.Document.Starter.Remaining[character.MagicInitiatePoolID] != 1 || r.Document.Starter.Remaining[character.StonecunningPoolID] != 2 || !reflect.DeepEqual(r.Document.Starter.Items, init.Document.Starter.Items) || r.Document.Starter.CoinsCP != init.Document.Starter.CoinsCP {
		t.Fatal(r)
	}
	if replay := run(rest); replay.Revision != 9 || !reflect.DeepEqual(replay.Document, r.Document) {
		t.Fatal(replay)
	}
	if replay := run(stone); replay.Revision != 5 || replay.Document.Starter.Remaining[character.StonecunningPoolID] != 1 {
		t.Fatal(replay)
	}
	current, err := s.LoadStarterForVerification(ctx, "owner", id)
	if err != nil || !reflect.DeepEqual(current, r) {
		t.Fatal(current, err)
	}
}

func TestPersistedSessionMemory(t *testing.T) {
	testPersistedSession(t, NewMemoryStore())
}

func TestPersistedSessionPostgres(t *testing.T) {
	db, _ := postgresFixture(t)
	testPersistedSession(t, NewPostgresStore(db))
}

package application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func testStarterSheetOwner(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		id := "sheet-" + string(edition)
		d := completeApplicationDraft(edition)
		if _, err := s.CreateBuilderDraft(ctx, "owner", "create", id, "Hero", d); err != nil {
			t.Fatal(err)
		}
		if _, err := s.LoadStarterSheetForVerification(ctx, "owner", id); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
		r, err := s.ExecuteStarterForVerification(ctx, "owner", id, StarterVerificationCommand{OperationID: "init", ExpectedRevision: 1, Profile: d.Progression.Profile, Kind: InitializeStarter})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.LoadStarterSheetForVerification(ctx, "other", id); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
		first, err := s.LoadStarterSheetForVerification(ctx, "owner", id)
		if err != nil || first.ID != id || int64(first.Revision) != r.Revision || first.Profile != d.Progression.Profile {
			t.Fatal(first, err)
		}
		second, err := s.LoadStarterSheetForVerification(ctx, "owner", id)
		if err != nil || !reflect.DeepEqual(first, second) {
			t.Fatal(second, err)
		}
		loaded, err := s.LoadStarterForVerification(ctx, "owner", id)
		if err != nil || !reflect.DeepEqual(r, loaded) {
			t.Fatal("read changed persisted state", err)
		}
	}
}

func TestStarterSheetOwnerMemory(t *testing.T) {
	testStarterSheetOwner(t, NewMemoryStore())
}

func TestStarterSheetOwnerPostgres(t *testing.T) {
	db, _ := postgresFixture(t)
	testStarterSheetOwner(t, NewPostgresStore(db))
}

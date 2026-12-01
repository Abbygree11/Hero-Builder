package application

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func testCreator(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	service := New(store)
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeApplicationDraft(edition)
		catalog, err := character.ProjectCreatorCatalog(d.Progression.Profile)
		if err != nil || catalog.Profile != d.Progression.Profile || len(catalog.Skills) != 18 || len(catalog.Classes) != 2 || len(catalog.Spells) < 9 {
			t.Fatal("catalog", catalog, err)
		}
		if edition == ruleset.DnD2024 && (catalog.OriginVersion != "v2" || catalog.Classes[0].MasteryCount != 3 || len(catalog.OriginSpells) == 0) {
			t.Fatal("2024 catalog", catalog)
		}
		c := creatorRequest{ID: "creator-" + string(edition), Name: "Hero", OperationID: "create", Draft: d, Personal: character.PersonalDetails{Biography: "История"}}
		incomplete := c
		incomplete.Draft.Choices.Skills = nil
		v, _, err := character.PrepareCreator(c.ID, c.Name, incomplete.Draft, c.Personal)
		if err != nil || v.Ready || len(v.Gaps) == 0 || v.Candidate != nil {
			t.Fatal("incomplete preview", v, err)
		}
		if _, err := service.createReadyStarter(ctx, "owner", incomplete); !errors.Is(err, ErrInvalid) {
			t.Fatal("incomplete creation", err)
		}
		v, _, err = character.PrepareCreator(c.ID, c.Name, d, c.Personal)
		if err != nil || !v.Ready || v.Candidate == nil {
			t.Fatal("ready preview", v, err)
		}
		if _, err := service.LoadStarterForVerification(ctx, "owner", c.ID); !errors.Is(err, ErrNotFound) {
			t.Fatal("preview persisted", err)
		}
		created, err := service.createReadyStarter(ctx, "owner", c)
		if err != nil || created.Revision != 1 || created.Document.Starter == nil || !created.Document.Draft.Progression.AllowMulticlass {
			t.Fatal("creation", created, err)
		}
		sheet, err := character.ProjectStarterSheet(created.Document, created.Revision)
		if err != nil || !reflect.DeepEqual(*v.Candidate, sheet) || sheet.Personal.Biography != c.Personal.Biography {
			t.Fatal("candidate mismatch", err)
		}
		replay, err := service.createReadyStarter(ctx, "owner", c)
		if err != nil || !reflect.DeepEqual(created, replay) {
			t.Fatal("receipt mismatch", err)
		}
		changed := c
		changed.Personal.Notes = "different"
		if _, err := service.createReadyStarter(ctx, "owner", changed); !errors.Is(err, ErrOperationReuse) {
			t.Fatal("changed receipt accepted", err)
		}
		if _, err := service.LoadStarterForVerification(ctx, "other", c.ID); !errors.Is(err, ErrNotFound) {
			t.Fatal("owner isolation", err)
		}
		if _, err := service.LoadBuilderDraft(ctx, "owner", c.ID); !errors.Is(err, ErrNotFound) {
			t.Fatal("created sheet exposed as draft", err)
		}
	}
}

func TestCreatorMemory(t *testing.T) { testCreator(t, NewMemoryStore()) }

func TestCreatorPostgres(t *testing.T) {
	db, _ := postgresFixture(t)
	testCreator(t, NewPostgresStore(db))
}

func TestCreatorRequest(t *testing.T) {
	d, err := character.EncodeBuilderDraft(completeApplicationDraft(ruleset.DnD2024))
	if err != nil {
		t.Fatal(err)
	}
	p := map[string]any{"version": 1, "id": "hero", "name": "Hero", "draft": json.RawMessage(d), "personal": map[string]string{"biography": "", "appearance": "", "notes": ""}}
	encode := func() []byte {
		b, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if _, err := decodeCreatorRequest(encode(), false); err != nil {
		t.Fatal(err)
	}
	p["confirmed"] = true
	p["operationId"] = "create"
	if _, err := decodeCreatorRequest(encode(), true); err != nil {
		t.Fatal(err)
	}
	p["confirmed"] = false
	if _, err := decodeCreatorRequest(encode(), true); err == nil {
		t.Fatal("unconfirmed creation")
	}
	p["confirmed"] = true
	p["ownerId"] = "other"
	if _, err := decodeCreatorRequest(encode(), true); err == nil {
		t.Fatal("client owner accepted")
	}
}

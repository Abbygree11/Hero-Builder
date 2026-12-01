package application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func applicationBuilderDraft(edition ruleset.EditionID) character.BuilderDraft {
	profile := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
	o := origin.Selection{CatalogID: "srd-origin", CatalogVersion: "v1", Profile: profile, SpeciesID: "dwarf", BackgroundID: "acolyte"}
	if edition == ruleset.DnD2014 {
		o.VariantID = "hill-dwarf"
		o.Choices = map[string]map[string][]string{"dwarf": {"artisan-tool": {"mason"}}, "acolyte": {"languages": {"elvish", "gnomish"}}}
	} else {
		o.BackgroundASI = []origin.Increase{{Stat: effect.INT, Amount: 2}, {Stat: effect.WIS, Amount: 1}}
		o.Choices = map[string]map[string][]string{"acolyte": {"equipment": {"gold"}}}
	}
	return character.BuilderDraft{
		Version:     character.BuilderDraftVersion,
		Base:        ability.Scores{STR: 14, DEX: 12, CON: 14, INT: 14, WIS: 10, CHA: 10},
		Origin:      character.OriginDraft{Version: character.OriginDraftVersion, Selection: o},
		Progression: character.BuilderProgression{Profile: profile, CatalogID: "srd-progression", Version: "v1", Steps: []character.BuilderLevel{{ClassID: "fighter", HPMode: health.First}}},
		Choices:     character.StarterChoices{Skills: []check.Skill{check.Athletics}},
	}
}

func testBuilderStore(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		id := "draft-" + string(edition)
		d := applicationBuilderDraft(edition)
		created, err := s.CreateBuilderDraft(ctx, "owner", "create", id, "Hero", d)
		if err != nil || created.Revision != 1 || created.Document.Profile != d.Progression.Profile || !reflect.DeepEqual(*created.Document.Draft, d) {
			t.Fatal(created, err)
		}
		if _, err := s.LoadBuilderDraft(ctx, "other", id); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
		if _, err := s.Load(ctx, "owner", id); !errors.Is(err, ErrNotFound) {
			t.Fatal("legacy load exposed draft", err)
		}
		if _, err := s.Create(ctx, "owner", "legacy", created.Document); !errors.Is(err, ErrInvalid) {
			t.Fatal("legacy create accepted draft", err)
		}
		if _, err := s.Execute(ctx, "owner", id, command("hp", 1, SetCurrentHP, "", 1)); !errors.Is(err, ErrInvalid) {
			t.Fatal("legacy command changed draft", err)
		}
		otherEdition := ruleset.DnD2014
		if edition == ruleset.DnD2014 {
			otherEdition = ruleset.DnD2024
		}
		if _, err := s.ReplaceBuilderDraft(ctx, "owner", "switch", id, "Hero", 1, applicationBuilderDraft(otherEdition)); !errors.Is(err, ErrInvalid) {
			t.Fatal("profile switch accepted", err)
		}
		d.Choices.Skills = append(d.Choices.Skills, check.Perception)
		if _, err := s.ReplaceBuilderDraft(ctx, "other", "edit", id, "Edited", 1, d); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
		r, err := s.ReplaceBuilderDraft(ctx, "owner", "edit", id, "Edited", 1, d)
		if err != nil || r.Revision != 2 || r.Document.Name != "Edited" {
			t.Fatal(r, err)
		}
		r.Document.Draft.Choices.Skills[0] = check.Arcana
		r, err = s.ReplaceBuilderDraft(ctx, "owner", "edit", id, "Edited", 1, d)
		if err != nil || r.Revision != 2 || !reflect.DeepEqual(*r.Document.Draft, d) {
			t.Fatal(r, err)
		}
		if _, err := s.ReplaceBuilderDraft(ctx, "owner", "edit", id, "Changed", 1, d); !errors.Is(err, ErrOperationReuse) {
			t.Fatal(err)
		}
		if _, err := s.ReplaceBuilderDraft(ctx, "owner", "stale", id, "Edited", 1, d); !errors.Is(err, ErrConflict) {
			t.Fatal(err)
		}
		if _, err := s.CreateBuilderDraft(ctx, "owner", "new", id, "Hero", d); !errors.Is(err, ErrExists) {
			t.Fatal(err)
		}
		r, err = s.CreateBuilderDraft(ctx, "owner", "create", id, "Hero", applicationBuilderDraft(edition))
		if err != nil || r.Revision != 1 || r.Document.Name != "Hero" {
			t.Fatal(r, err)
		}
		r, err = s.LoadBuilderDraft(ctx, "owner", id)
		if err != nil || r.Revision != 2 || r.Document.Name != "Edited" {
			t.Fatal(r, err)
		}
	}
}

func TestBuilderMemoryStore(t *testing.T) {
	testBuilderStore(t, NewMemoryStore())
}

func TestBuilderPostgresMigrationAndStore(t *testing.T) {
	db, _ := postgresFixtureAtBaseline(t, true)
	ctx := context.Background()
	s := New(NewPostgresStore(db))
	legacy := testDocument()
	if _, err := s.Create(ctx, "owner", "create", legacy); err != nil {
		t.Fatal(err)
	}
	c := command("spend", 1, SpendResource, "pool", 1)
	if _, err := s.Execute(ctx, "owner", legacy.ID, c); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	r, err := s.Execute(ctx, "owner", legacy.ID, c)
	if err != nil || r.Revision != 2 || r.Document.Session.Resources[0].Pool.State.Remaining != 2 {
		t.Fatal("legacy receipt lost", r, err)
	}
	if _, err := s.LoadBuilderDraft(ctx, "owner", legacy.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := s.ReplaceBuilderDraft(ctx, "owner", "draft", legacy.ID, "Hero", 2, applicationBuilderDraft(ruleset.DnD2024)); !errors.Is(err, ErrNotFound) {
		t.Fatal("legacy document replaced", err)
	}
	testBuilderStore(t, NewPostgresStore(db))
	var schema int
	var edition string
	if err := db.QueryRowContext(ctx, "SELECT schema_version,edition_id FROM characters WHERE character_id='draft-2024'").Scan(&schema, &edition); err != nil || schema != character.BuilderDocumentSchema || edition != "2024" {
		t.Fatal(schema, edition, err)
	}
}

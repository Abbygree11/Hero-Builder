package application

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func mediaTestPNG(t *testing.T, red uint8) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	img.SetNRGBA(1, 1, color.NRGBA{R: red, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestCharacterMediaStore(t *testing.T) {
	// Explicit upgrade from DB 5 with an existing starter and receipt.
	db, _ := postgresFixtureAtBaseline(t, true)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, builderMigration+" INSERT INTO schema_migrations(version) VALUES(5)"); err != nil {
		t.Fatal(err)
	}
	s := New(NewPostgresStore(db))
	d := completeApplicationDraft(ruleset.DnD2024)
	const id = "media-hero"
	if _, err := s.CreateBuilderDraft(ctx, "owner", "create", id, "Hero", d); err != nil {
		t.Fatal(err)
	}
	init := StarterVerificationCommand{OperationID: "init", ExpectedRevision: 1, Profile: d.Progression.Profile, Kind: InitializeStarter}
	before, err := s.ExecuteStarterForVerification(ctx, "owner", id, init)
	if err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if replay, err := s.ExecuteStarterForVerification(ctx, "owner", id, init); err != nil || !reflect.DeepEqual(before, replay) {
		t.Fatal("migration changed existing receipt", err)
	}
	m := NewCharacterMediaStore(db)
	list, err := m.Manifest(ctx, "owner", id)
	if err != nil || list.Revision != "0" || len(list.Assets) != 0 {
		t.Fatal(list, err)
	}
	p := MediaSlot{Section: "portrait", Position: 0}
	a, b := mediaTestPNG(t, 12), mediaTestPNG(t, 42)
	if _, err := m.Put(ctx, "other", id, "put", 0, p, a); !errors.Is(err, ErrNotFound) {
		t.Fatal("owner isolation", err)
	}
	if _, err := m.Put(ctx, "owner", id, "bad", 0, p, []byte("<svg/>")); !errors.Is(err, ErrInvalid) {
		t.Fatal("invalid image accepted", err)
	}
	first, err := m.Put(ctx, "owner", id, "put", 0, p, a)
	if err != nil || first.Revision != "1" {
		t.Fatal(first, err)
	}
	if replay, err := m.Put(ctx, "owner", id, "put", 0, p, a); err != nil || replay != first {
		t.Fatal("media replay", replay, err)
	}
	if _, err := m.Put(ctx, "owner", id, "put", 0, p, b); !errors.Is(err, ErrOperationReuse) {
		t.Fatal("reuse", err)
	}
	if _, err := m.Put(ctx, "owner", id, "stale", 0, p, b); !errors.Is(err, ErrConflict) {
		t.Fatal("stale revision", err)
	}
	list, err = m.Manifest(ctx, "owner", id)
	if err != nil || list.Revision != "1" || len(list.Assets) != 1 {
		t.Fatal(list, err)
	}
	oldID := list.Assets[0].ID
	if _, err := m.Read(ctx, "other", id, oldID); !errors.Is(err, ErrNotFound) {
		t.Fatal("cross-owner binary", err)
	}
	if _, err := m.Manifest(ctx, "other", id); !errors.Is(err, ErrNotFound) {
		t.Fatal("cross-owner manifest", err)
	}
	raster, err := m.Read(ctx, "owner", id, oldID)
	if err != nil || raster.MIME != "image/png" || raster.Width != 4 || raster.Height != 3 {
		t.Fatal("binary read", err)
	}
	if _, err := m.Put(ctx, "owner", id, "replace", 1, p, b); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Read(ctx, "owner", id, oldID); !errors.Is(err, ErrNotFound) {
		t.Fatal("replaced asset still served", err)
	}
	// Independent attachment slots preserve ordered positions.
	for i := 1; i >= 0; i-- {
		if _, err := m.Put(ctx, "owner", id, "note"+string(rune('0'+i)), int64(3-i), MediaSlot{Section: "notes", Position: i}, a); err != nil {
			t.Fatal(err)
		}
	}
	list, err = NewCharacterMediaStore(db).Manifest(ctx, "owner", id)
	if err != nil || list.Revision != "4" || len(list.Assets) != 3 || list.Assets[0].Section != "notes" || list.Assets[0].Position != 0 || list.Assets[1].Position != 1 {
		t.Fatal(list, err)
	}
	// Receipt insertion failure must roll back binary deletion and revision.
	if _, err := db.ExecContext(ctx, "ALTER TABLE character_media_receipts ADD CONSTRAINT test_reject CHECK (operation_id <> 'remove')"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Delete(ctx, "owner", id, "remove", 4, p); err == nil {
		t.Fatal("expected receipt failure")
	}
	after, err := m.Manifest(ctx, "owner", id)
	if err != nil || !reflect.DeepEqual(after, list) {
		t.Fatal("failed deletion changed manifest", err)
	}
	if _, err := db.ExecContext(ctx, "ALTER TABLE character_media_receipts DROP CONSTRAINT test_reject"); err != nil {
		t.Fatal(err)
	}
	removed, err := m.Delete(ctx, "owner", id, "remove", 4, p)
	if err != nil || removed.Revision != "5" {
		t.Fatal(removed, err)
	}
	if replay, err := m.Delete(ctx, "owner", id, "remove", 4, p); err != nil || replay != removed {
		t.Fatal("delete replay", err)
	}
	if _, err := m.Read(ctx, "owner", id, list.Assets[2].ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("deleted asset still served", err)
	}
	game, err := s.LoadStarterForVerification(ctx, "owner", id)
	if err != nil || !reflect.DeepEqual(game, before) {
		t.Fatal("media changed gameplay", err)
	}
}

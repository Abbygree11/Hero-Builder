package application

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	_ "github.com/lib/pq"
)

// Each integration test gets an isolated schema in an explicitly supplied test database.
func postgresFixture(t *testing.T) (*sql.DB, string) {
	t.Helper()
	return postgresFixtureAtBaseline(t, false)
}

func postgresFixtureAtBaseline(t *testing.T, legacyOnly bool) (*sql.DB, string) {
	t.Helper()
	dsn := os.Getenv("HB_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("HB_TEST_POSTGRES_DSN not set")
	}
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme != "postgres" {
		t.Fatal("expected PostgreSQL test URL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })
	var suffix [16]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	schema := "hb_test_" + hex.EncodeToString(suffix[:])
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	testDSN := u.String()
	db, err := sql.Open("postgres", testDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if legacyOnly {
		if _, err := db.ExecContext(ctx, "CREATE TABLE schema_migrations (version integer PRIMARY KEY CHECK (version > 0)); "+initialMigration+" INSERT INTO schema_migrations(version) VALUES (4)"); err != nil {
			t.Fatal(err)
		}
	} else {
		if err := Migrate(ctx, db); err != nil {
			t.Fatal(err)
		}
		if err := Migrate(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO users(user_id) VALUES ('owner'),('other')"); err != nil {
		t.Fatal(err)
	}
	return db, testDSN
}

func TestPostgresContract(t *testing.T) {
	t.Run("receipts", func(t *testing.T) {
		db, _ := postgresFixture(t)
		testServiceReceipts(t, NewPostgresStore(db))
	})
	t.Run("ownership", func(t *testing.T) {
		db, _ := postgresFixture(t)
		testServiceRejectsAndOwnership(t, NewPostgresStore(db))
	})
	t.Run("concurrency", func(t *testing.T) {
		db, _ := postgresFixture(t)
		testConcurrentRevision(t, NewPostgresStore(db))
	})
}

func TestPostgresReopenAndRollback(t *testing.T) {
	db, dsn := postgresFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	s := New(NewPostgresStore(db))
	d := testDocument()
	d.Session.HP.Temporary = 9007199254740993
	if _, err := s.Create(ctx, "owner", "create", d); err != nil {
		t.Fatal(err)
	}
	// Fail receipt insertion AFTER the character update. Both must roll back.
	if _, err := db.ExecContext(ctx, "ALTER TABLE operation_receipts ADD CONSTRAINT test_reject CHECK (operation_id <> 'update')"); err != nil {
		t.Fatal(err)
	}
	c := command("update", 1, SetCurrentHP, "", 3)
	if _, err := s.Execute(ctx, "owner", d.ID, c); err == nil {
		t.Fatal("expected receipt failure")
	}
	r, err := s.Load(ctx, "owner", d.ID)
	if err != nil || r.Revision != 1 || r.Document.Session.HP.Current != 8 {
		t.Fatal(r, err)
	}
	if _, err := db.ExecContext(ctx, "ALTER TABLE operation_receipts DROP CONSTRAINT test_reject"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Execute(ctx, "owner", d.ID, c); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	other, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	s = New(NewPostgresStore(other))
	r, err = s.Load(ctx, "owner", d.ID)
	if err != nil || r.Revision != 2 || r.Document.Session.HP.Current != 3 || r.Document.Session.HP.Temporary != 9007199254740993 {
		t.Fatal(r, err)
	}
	r, err = s.Execute(ctx, "owner", d.ID, c)
	if err != nil || r.Revision != 2 {
		t.Fatal(r, err)
	}
	if _, err := s.Load(ctx, "other", d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := other.ExecContext(ctx, "DELETE FROM schema_migrations WHERE version>=5; UPDATE schema_migrations SET version=3"); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, other); err == nil {
		t.Fatal("accepted obsolete alpha schema")
	}
	if _, err := other.ExecContext(ctx, "UPDATE schema_migrations SET version=4"); err != nil {
		t.Fatal(err)
	}
	if _, err := other.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES (5),(7)"); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, other); err == nil {
		t.Fatal("accepted future schema")
	}
}

func TestPostgresCallbackRollback(t *testing.T) {
	db, _ := postgresFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	p := NewPostgresStore(db)
	d := testDocument()
	if _, err := New(p).Create(ctx, "owner", "create", d); err != nil {
		t.Fatal(err)
	}
	op := Operation{ID: "change", ExpectedRevision: 1}
	if _, err := p.Execute(ctx, "owner", d.ID, op, func(b []byte) ([]byte, error) {
		b[0] = 'X'
		return b, ErrInvalid
	}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	r, err := New(p).Load(ctx, "owner", d.ID)
	if err != nil || r.Revision != 1 || r.Document.Session.HP.Current != 8 {
		t.Fatal(r, err)
	}
	r2, err := p.Execute(ctx, "owner", d.ID, op, func(b []byte) ([]byte, error) {
		d, err := character.DecodeDocument(b)
		if err != nil {
			return nil, err
		}
		d.Session.HP.Current = 4
		return character.EncodeDocument(d)
	})
	if err != nil || r2.Revision != 2 {
		t.Fatal(r2, err)
	}
}

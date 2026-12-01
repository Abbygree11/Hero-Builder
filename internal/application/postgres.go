package application

import (
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"math"
)

//go:embed migrations/001_initial.sql
var initialMigration string

//go:embed migrations/005_builder_documents.sql
var builderMigration string

//go:embed migrations/006_character_media.sql
var mediaMigration string

const databaseVersion = 6

// Migrate initializes baseline 4 and upgrades it through 5 and 6 atomically under an advisory lock.
// Existing documents and receipts remain untouched; unknown histories fail closed.
func Migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(4736910281)"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (version integer PRIMARY KEY CHECK (version > 0))"); err != nil {
		return err
	}
	var count, latest, known int
	if err := tx.QueryRowContext(ctx, "SELECT count(*), coalesce(max(version), 0), count(*) FILTER (WHERE version IN (4,5,6)) FROM schema_migrations").Scan(&count, &latest, &known); err != nil {
		return err
	}
	if count != known || !((latest == 0 && count == 0) || (latest == 4 && count == 1) || (latest == 5 && count == 2) || (latest == databaseVersion && count == 3)) {
		return fmt.Errorf("unsupported database schema history (latest %d)", latest)
	}
	if latest == 0 {
		if _, err := tx.ExecContext(ctx, initialMigration); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES (4)"); err != nil {
			return err
		}
		latest = 4
	}
	if latest == 4 {
		if _, err := tx.ExecContext(ctx, builderMigration); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES (5)"); err != nil {
			return err
		}
		latest = 5
	}
	if latest == 5 {
		if _, err := tx.ExecContext(ctx, mediaMigration); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES ($1)", databaseVersion); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// PostgresStore implements the same transaction contract as MemoryStore.
// The caller owns the database connection pool and must apply migrations.
type PostgresStore struct {
	db *sql.DB
}

var _ Store = (*PostgresStore)(nil)

func NewPostgresStore(db *sql.DB) *PostgresStore { return &PostgresStore{db: db} }

func readRecord(row *sql.Row) (Record, error) {
	var r Record
	err := row.Scan(&r.Revision, &r.Data)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, ErrNotFound
	}
	if err != nil {
		return Record{}, err
	}
	return r, nil
}

func (p *PostgresStore) Load(ctx context.Context, owner, id string) (Record, error) {
	return readRecord(p.db.QueryRowContext(ctx, "SELECT revision, document::text FROM characters WHERE character_id=$1 AND owner_id=$2", id, owner))
}

func lockRecord(ctx context.Context, tx *sql.Tx, owner, id string) (Record, error) {
	return readRecord(tx.QueryRowContext(ctx, "SELECT revision, document::text FROM characters WHERE character_id=$1 AND owner_id=$2 FOR UPDATE", id, owner))
}

func replayReceipt(ctx context.Context, tx *sql.Tx, id string, op Operation) (Record, bool, error) {
	var hash []byte
	var r Record
	err := tx.QueryRowContext(ctx, "SELECT payload_hash, result_revision, response::text FROM operation_receipts WHERE character_id=$1 AND operation_id=$2", id, op.ID).Scan(&hash, &r.Revision, &r.Data)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, err
	}
	if !bytes.Equal(hash, op.Hash[:]) {
		return Record{}, true, ErrOperationReuse
	}
	return r, true, nil
}

func insertReceipt(ctx context.Context, tx *sql.Tx, id string, op Operation, r Record) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO operation_receipts(character_id, operation_id, payload_hash, result_revision, response) VALUES ($1,$2,$3,$4,$5::jsonb)", id, op.ID, op.Hash[:], r.Revision, string(r.Data))
	return err
}

func commitRecord(tx *sql.Tx, r Record) (Record, error) {
	if err := tx.Commit(); err != nil {
		return Record{}, err
	}
	return r, nil
}

func (p *PostgresStore) Create(ctx context.Context, owner, id string, op Operation, data []byte) (Record, error) {
	tx, err := p.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return Record{}, err
	}
	defer tx.Rollback()
	insert, err := tx.ExecContext(ctx, "INSERT INTO characters(character_id, owner_id, revision, document) VALUES ($1,$2,1,$3::jsonb) ON CONFLICT (character_id) DO NOTHING", id, owner, string(data))
	if err != nil {
		return Record{}, err
	}
	n, err := insert.RowsAffected()
	if err != nil {
		return Record{}, err
	}
	if n == 0 {
		if _, err := lockRecord(ctx, tx, owner, id); err != nil {
			if errors.Is(err, ErrNotFound) {
				return Record{}, ErrExists
			}
			return Record{}, err
		}
		r, ok, err := replayReceipt(ctx, tx, id, op)
		if err != nil {
			return Record{}, err
		}
		if !ok {
			return Record{}, ErrExists
		}
		return commitRecord(tx, r)
	}
	r := Record{Revision: 1, Data: bytes.Clone(data)}
	if err := insertReceipt(ctx, tx, id, op, r); err != nil {
		return Record{}, err
	}
	return commitRecord(tx, r)
}

func (p *PostgresStore) Execute(ctx context.Context, owner, id string, op Operation, apply func([]byte) ([]byte, error)) (Record, error) {
	tx, err := p.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return Record{}, err
	}
	defer tx.Rollback()
	current, err := lockRecord(ctx, tx, owner, id)
	if err != nil {
		return Record{}, err
	}
	if r, ok, err := replayReceipt(ctx, tx, id, op); err != nil {
		return Record{}, err
	} else if ok {
		return commitRecord(tx, r)
	}
	if current.Revision != op.ExpectedRevision {
		return Record{}, Conflict{Revision: current.Revision}
	}
	if current.Revision == math.MaxInt64 {
		return Record{}, fmt.Errorf("revision exhausted")
	}
	next, err := apply(bytes.Clone(current.Data))
	if err != nil {
		return Record{}, err
	}
	r := Record{Revision: current.Revision + 1, Data: bytes.Clone(next)}
	update, err := tx.ExecContext(ctx, "UPDATE characters SET revision=$1, document=$2::jsonb WHERE character_id=$3 AND owner_id=$4 AND revision=$5", r.Revision, string(r.Data), id, owner, current.Revision)
	if err != nil {
		return Record{}, err
	}
	n, err := update.RowsAffected()
	if err != nil {
		return Record{}, err
	}
	if n != 1 {
		return Record{}, fmt.Errorf("unexpected update count %d", n)
	}
	if err := insertReceipt(ctx, tx, id, op, r); err != nil {
		return Record{}, err
	}
	return commitRecord(tx, r)
}

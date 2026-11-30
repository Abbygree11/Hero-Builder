package application

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// PostgresAuthStore stores login attempts, Google subjects and local sessions.
// It is used only by the trusted AuthService, never directly by HTTP clients.
type PostgresAuthStore struct {
	db *sql.DB
}

var _ AuthStore = (*PostgresAuthStore)(nil)

func NewPostgresAuthStore(db *sql.DB) *PostgresAuthStore { return &PostgresAuthStore{db: db} }

func (p *PostgresAuthStore) SaveAttempt(ctx context.Context, a LoginAttempt) error {
	_, err := p.db.ExecContext(ctx, "INSERT INTO login_attempts(state_hash,browser_hash,nonce,pkce_verifier,expires_at) VALUES ($1,$2,$3,$4,$5)", a.StateHash[:], a.BrowserHash[:], a.Nonce, a.Verifier, a.ExpiresAt)
	return err
}

func (p *PostgresAuthStore) ConsumeAttempt(ctx context.Context, state, browser [32]byte, now time.Time) (LoginAttempt, error) {
	a := LoginAttempt{StateHash: state, BrowserHash: browser}
	err := p.db.QueryRowContext(ctx, "DELETE FROM login_attempts WHERE state_hash=$1 AND browser_hash=$2 AND expires_at>$3 RETURNING nonce,pkce_verifier,expires_at", state[:], browser[:], now).Scan(&a.Nonce, &a.Verifier, &a.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return LoginAttempt{}, ErrUnauthenticated
	}
	if err != nil {
		return LoginAttempt{}, err
	}
	return a, nil
}

func (p *PostgresAuthStore) CreateSession(ctx context.Context, subject, candidateOwner string, tokenHash [32]byte, now, expires time.Time) (UserSession, error) {
	tx, err := p.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return UserSession{}, err
	}
	defer tx.Rollback()
	// Serialize account creation for the same verified identity. Hash collisions
	// only serialize unrelated accounts; the unique constraint is authoritative.
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "hb:google:"+subject); err != nil {
		return UserSession{}, err
	}
	var owner string
	err = tx.QueryRowContext(ctx, "SELECT user_id FROM identities WHERE provider='google' AND subject=$1", subject).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		owner = candidateOwner
		if _, err := tx.ExecContext(ctx, "INSERT INTO users(user_id,created_at) VALUES ($1,$2)", owner, now); err != nil {
			return UserSession{}, err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO identities(provider,subject,user_id) VALUES ('google',$1,$2)", subject, owner); err != nil {
			return UserSession{}, err
		}
	} else if err != nil {
		return UserSession{}, err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO sessions(token_hash,user_id,created_at,expires_at) VALUES ($1,$2,$3,$4)", tokenHash[:], owner, now, expires); err != nil {
		return UserSession{}, err
	}
	if err := tx.Commit(); err != nil {
		return UserSession{}, err
	}
	return UserSession{OwnerID: owner, ExpiresAt: expires}, nil
}

func (p *PostgresAuthStore) FindSession(ctx context.Context, tokenHash [32]byte, now time.Time) (UserSession, error) {
	var s UserSession
	err := p.db.QueryRowContext(ctx, "SELECT user_id,expires_at FROM sessions WHERE token_hash=$1 AND revoked_at IS NULL AND expires_at>$2", tokenHash[:], now).Scan(&s.OwnerID, &s.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return UserSession{}, ErrUnauthenticated
	}
	if err != nil {
		return UserSession{}, err
	}
	return s, nil
}

func (p *PostgresAuthStore) RevokeSession(ctx context.Context, tokenHash [32]byte, now time.Time) error {
	_, err := p.db.ExecContext(ctx, "UPDATE sessions SET revoked_at=$2 WHERE token_hash=$1 AND revoked_at IS NULL", tokenHash[:], now)
	return err
}

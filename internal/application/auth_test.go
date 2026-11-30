package application

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"sync"
	"testing"
	"time"
)

type fakeIdentity struct {
	state, nonce, challenge string
	subject                 string
	calls                   int
}

func (f *fakeIdentity) AuthorizationURL(state, nonce, challenge string) (string, error) {
	f.state, f.nonce, f.challenge = state, nonce, challenge
	return "https://example.invalid/login?" + url.Values{"state": {state}}.Encode(), nil
}

func (f *fakeIdentity) Exchange(_ context.Context, code, verifier, nonce string) (string, error) {
	f.calls++
	h := sha256.Sum256([]byte(verifier))
	if code != "valid" || nonce != f.nonce || base64.RawURLEncoding.EncodeToString(h[:]) != f.challenge {
		return "", errors.New("invalid fake identity exchange")
	}
	return f.subject, nil
}

func TestAuthLoginAndLogout(t *testing.T) {
	db, _ := postgresFixture(t)
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	provider := &fakeIdentity{subject: "subject-1"}
	s := NewAuthService(NewPostgresAuthStore(db), provider, func() time.Time { return now })
	start, err := s.Start(ctx)
	if err != nil || start.URL == "" || !start.ExpiresAt.Equal(now.Add(LoginLifetime)) {
		t.Fatal("start failed", err)
	}
	wrong, err := randomToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Complete(ctx, provider.state, wrong, "valid"); !errors.Is(err, ErrUnauthenticated) || provider.calls != 0 {
		t.Fatal("wrong browser accepted", err)
	}
	r, err := s.Complete(ctx, provider.state, start.BrowserToken, "valid")
	if err != nil || r.Session.OwnerID == "" || r.Session.OwnerID == provider.subject || r.Token == "" {
		t.Fatal("login failed", err)
	}
	if _, err := s.Complete(ctx, provider.state, start.BrowserToken, "valid"); !errors.Is(err, ErrUnauthenticated) || provider.calls != 1 {
		t.Fatal("replayed attempt", err)
	}
	me, err := s.Authenticate(ctx, r.Token)
	if err != nil || me.OwnerID != r.Session.OwnerID || !me.ExpiresAt.Equal(now.Add(SessionLifetime)) {
		t.Fatal("session invalid", err)
	}
	if _, err := s.Authenticate(ctx, wrong); !errors.Is(err, ErrUnauthenticated) {
		t.Fatal("unknown token", err)
	}
	start, err = s.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.Complete(ctx, provider.state, start.BrowserToken, "valid")
	if err != nil || again.Session.OwnerID != me.OwnerID || again.Token == r.Token {
		t.Fatal("repeat login", err)
	}
	if err := s.Logout(ctx, r.Token); err != nil {
		t.Fatal(err)
	}
	if err := s.Logout(ctx, r.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, r.Token); !errors.Is(err, ErrUnauthenticated) {
		t.Fatal("revoked session accepted", err)
	}
	if _, err := s.Authenticate(ctx, again.Token); err != nil {
		t.Fatal("unrelated session revoked", err)
	}
	now = now.Add(SessionLifetime)
	if _, err := s.Authenticate(ctx, again.Token); !errors.Is(err, ErrUnauthenticated) {
		t.Fatal("expired session accepted", err)
	}
}

func TestAuthAttemptFailure(t *testing.T) {
	db, _ := postgresFixture(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	provider := &fakeIdentity{subject: "subject"}
	s := NewAuthService(NewPostgresAuthStore(db), provider, func() time.Time { return now })
	a, err := s.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Complete(ctx, provider.state, a.BrowserToken, "bad"); !errors.Is(err, ErrUnauthenticated) {
		t.Fatal("bad exchange accepted", err)
	}
	if _, err := s.Complete(ctx, provider.state, a.BrowserToken, "valid"); !errors.Is(err, ErrUnauthenticated) || provider.calls != 1 {
		t.Fatal("failed attempt reused", err)
	}
	a, err = s.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(LoginLifetime)
	if _, err := s.Complete(ctx, provider.state, a.BrowserToken, "valid"); !errors.Is(err, ErrUnauthenticated) || provider.calls != 1 {
		t.Fatal("expired attempt accepted", err)
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM sessions").Scan(&n); err != nil || n != 0 {
		t.Fatal("unexpected session", n, err)
	}
}

func TestAuthConcurrentIdentity(t *testing.T) {
	db, _ := postgresFixture(t)
	ctx := context.Background()
	p := NewPostgresAuthStore(db)
	now := time.Now().UTC()
	type outcome struct {
		session UserSession
		err     error
	}
	out := make(chan outcome, 2)
	var wg sync.WaitGroup
	for _, id := range []string{"candidate-a", "candidate-b"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			s, err := p.CreateSession(ctx, "same-subject", id, sha256.Sum256([]byte(id)), now, now.Add(SessionLifetime))
			out <- outcome{s, err}
		}(id)
	}
	wg.Wait()
	close(out)
	var owner string
	for r := range out {
		if r.err != nil || r.session.OwnerID == "" || (owner != "" && owner != r.session.OwnerID) {
			t.Fatal("duplicate account or failed session", r.err)
		}
		owner = r.session.OwnerID
	}
	other, err := p.CreateSession(ctx, "different-subject", "candidate-c", sha256.Sum256([]byte("other")), now, now.Add(SessionLifetime))
	if err != nil || other.OwnerID == owner {
		t.Fatal("different identity merged", err)
	}
	s := New(NewPostgresStore(db))
	d := testDocument()
	if _, err := s.Create(ctx, owner, "create", d); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load(ctx, other.OwnerID, d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("account isolation failed", err)
	}
}

func TestAuthTokenFormat(t *testing.T) {
	a, err := randomToken()
	if err != nil {
		t.Fatal(err)
	}
	b, err := randomToken()
	if err != nil || a == b {
		t.Fatal("token generation failed", err)
	}
	if h, err := tokenHash(a); err != nil || h != sha256.Sum256([]byte(a)) {
		t.Fatal("hash mismatch", err)
	}
	for _, bad := range []string{"", "x", a + "=", a[:42] + "!", a[:42] + "B"} {
		if _, err := tokenHash(bad); !errors.Is(err, ErrUnauthenticated) {
			t.Fatal("accepted malformed token", err)
		}
	}
}

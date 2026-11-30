package application

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrUnauthenticated = errors.New("authentication required or expired")

const (
	LoginLifetime   = 10 * time.Minute
	SessionLifetime = 24 * time.Hour
)

// IdentityProvider is a trusted server adapter. Exchange must verify the
// signature, issuer, audience, expiry and nonce before returning Google's sub.
// Never implement this interface by accepting a client-supplied subject.
type IdentityProvider interface {
	AuthorizationURL(state, nonce, challenge string) (string, error)
	Exchange(ctx context.Context, code, verifier, nonce string) (subject string, err error)
}

type LoginAttempt struct {
	StateHash   [32]byte
	BrowserHash [32]byte
	Nonce       string
	Verifier    string
	ExpiresAt   time.Time
}

type UserSession struct {
	OwnerID   string
	ExpiresAt time.Time
}

type AuthStore interface {
	SaveAttempt(ctx context.Context, attempt LoginAttempt) error
	ConsumeAttempt(ctx context.Context, stateHash, browserHash [32]byte, now time.Time) (LoginAttempt, error)
	CreateSession(ctx context.Context, subject, candidateOwner string, tokenHash [32]byte, now, expires time.Time) (UserSession, error)
	FindSession(ctx context.Context, tokenHash [32]byte, now time.Time) (UserSession, error)
	RevokeSession(ctx context.Context, tokenHash [32]byte, now time.Time) error
}

type AuthService struct {
	store    AuthStore
	provider IdentityProvider
	now      func() time.Time
}

func NewAuthService(store AuthStore, provider IdentityProvider, now func() time.Time) *AuthService {
	if now == nil {
		now = time.Now
	}
	return &AuthService{store: store, provider: provider, now: now}
}

type LoginStart struct {
	URL          string
	BrowserToken string
	ExpiresAt    time.Time
}

type LoginResult struct {
	Session UserSession
	Token   string
}

func randomToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

func tokenHash(s string) ([32]byte, error) {
	var zero [32]byte
	if len(s) != 43 {
		return zero, ErrUnauthenticated
	}
	b, err := base64.RawURLEncoding.Strict().DecodeString(s)
	if err != nil || len(b) != 32 || base64.RawURLEncoding.EncodeToString(b) != s {
		return zero, ErrUnauthenticated
	}
	return sha256.Sum256([]byte(s)), nil
}

func (s *AuthService) Start(ctx context.Context) (LoginStart, error) {
	state, err := randomToken()
	if err != nil {
		return LoginStart{}, err
	}
	browser, err := randomToken()
	if err != nil {
		return LoginStart{}, err
	}
	nonce, err := randomToken()
	if err != nil {
		return LoginStart{}, err
	}
	verifier, err := randomToken()
	if err != nil {
		return LoginStart{}, err
	}
	challengeHash := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(challengeHash[:])
	url, err := s.provider.AuthorizationURL(state, nonce, challenge)
	if err != nil {
		return LoginStart{}, err
	}
	a := LoginAttempt{StateHash: sha256.Sum256([]byte(state)), BrowserHash: sha256.Sum256([]byte(browser)), Nonce: nonce, Verifier: verifier, ExpiresAt: s.now().UTC().Add(LoginLifetime)}
	if err := s.store.SaveAttempt(ctx, a); err != nil {
		return LoginStart{}, err
	}
	return LoginStart{URL: url, BrowserToken: browser, ExpiresAt: a.ExpiresAt}, nil
}

// Complete consumes the matching attempt before exchanging the code. A failed
// exchange requires a new login. No Google token is returned to the browser.
func (s *AuthService) Complete(ctx context.Context, state, browser, code string) (LoginResult, error) {
	if code == "" || len(code) > 8192 || !utf8.ValidString(code) || strings.ContainsRune(code, 0) {
		return LoginResult{}, ErrUnauthenticated
	}
	sh, err := tokenHash(state)
	if err != nil {
		return LoginResult{}, err
	}
	bh, err := tokenHash(browser)
	if err != nil {
		return LoginResult{}, err
	}
	a, err := s.store.ConsumeAttempt(ctx, sh, bh, s.now().UTC())
	if err != nil {
		return LoginResult{}, err
	}
	sub, err := s.provider.Exchange(ctx, code, a.Verifier, a.Nonce)
	if err != nil || sub == "" || len(sub) > 255 || strings.TrimSpace(sub) != sub || !utf8.ValidString(sub) || strings.ContainsRune(sub, 0) {
		return LoginResult{}, ErrUnauthenticated
	}
	now := s.now().UTC()
	if !now.Before(a.ExpiresAt) {
		return LoginResult{}, ErrUnauthenticated
	}
	owner, err := randomToken()
	if err != nil {
		return LoginResult{}, err
	}
	token, err := randomToken()
	if err != nil {
		return LoginResult{}, err
	}
	session, err := s.store.CreateSession(ctx, sub, owner, sha256.Sum256([]byte(token)), now, now.Add(SessionLifetime))
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Session: session, Token: token}, nil
}

func (s *AuthService) Authenticate(ctx context.Context, token string) (UserSession, error) {
	hash, err := tokenHash(token)
	if err != nil {
		return UserSession{}, err
	}
	return s.store.FindSession(ctx, hash, s.now().UTC())
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	hash, err := tokenHash(token)
	if err != nil {
		return err
	}
	return s.store.RevokeSession(ctx, hash, s.now().UTC())
}

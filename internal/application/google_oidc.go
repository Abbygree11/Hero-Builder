package application

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const googleIssuer = "https://accounts.google.com"

type GoogleOIDC struct {
	oauth    oauth2.Config
	verifier *oidc.IDTokenVerifier
	client   *http.Client
}

var _ IdentityProvider = (*GoogleOIDC)(nil)

// NewGoogleOIDC uses the fixed Google issuer. The callback URL is derived
// from the configured application origin, not request headers.
func NewGoogleOIDC(ctx context.Context, clientID, secret, origin string, development bool) (*GoogleOIDC, error) {
	if _, err := validateOrigin(origin, development); err != nil {
		return nil, err
	}
	return newOIDC(ctx, googleIssuer, clientID, secret, origin+"/auth/callback")
}

// The issuer override is private and is used by hermetic provider tests.
func newOIDC(ctx context.Context, issuer, clientID, secret, redirect string) (*GoogleOIDC, error) {
	if strings.TrimSpace(clientID) == "" || strings.TrimSpace(secret) == "" {
		return nil, fmt.Errorf("OIDC credentials missing")
	}
	client := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	ctx = oidc.ClientContext(ctx, client)
	p, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("OIDC discovery failed")
	}
	var metadata struct {
		Methods []string `json:"code_challenge_methods_supported"`
	}
	if err := p.Claims(&metadata); err != nil {
		return nil, fmt.Errorf("OIDC discovery metadata invalid")
	}
	s256 := false
	for _, method := range metadata.Methods {
		if method == "S256" {
			s256 = true
		}
	}
	if !s256 {
		return nil, fmt.Errorf("OIDC provider does not advertise PKCE S256")
	}
	return &GoogleOIDC{
		oauth:    oauth2.Config{ClientID: clientID, ClientSecret: secret, Endpoint: p.Endpoint(), RedirectURL: redirect, Scopes: []string{oidc.ScopeOpenID}},
		verifier: p.Verifier(&oidc.Config{ClientID: clientID, SupportedSigningAlgs: []string{"RS256"}}),
		client:   client,
	}, nil
}

func (g *GoogleOIDC) AuthorizationURL(state, nonce, challenge string) (string, error) {
	if state == "" || nonce == "" || challenge == "" {
		return "", ErrInvalid
	}
	return g.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.SetAuthURLParam("code_challenge", challenge), oauth2.SetAuthURLParam("code_challenge_method", "S256")), nil
}

func (g *GoogleOIDC) Exchange(ctx context.Context, code, verifier, nonce string) (string, error) {
	if code == "" || verifier == "" || nonce == "" {
		return "", ErrUnauthenticated
	}
	ctx = oidc.ClientContext(ctx, g.client)
	tok, err := g.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return "", ErrUnauthenticated
	}
	raw, ok := tok.Extra("id_token").(string)
	if !ok || raw == "" {
		return "", ErrUnauthenticated
	}
	id, err := g.verifier.Verify(ctx, raw)
	if err != nil || id.Nonce != nonce || id.Subject == "" {
		return "", ErrUnauthenticated
	}
	var claims struct {
		AuthorizedParty string `json:"azp"`
	}
	if err := id.Claims(&claims); err != nil {
		return "", ErrUnauthenticated
	}
	if (claims.AuthorizedParty != "" || len(id.Audience) > 1) && claims.AuthorizedParty != g.oauth.ClientID {
		return "", ErrUnauthenticated
	}
	if id.AccessTokenHash != "" && id.VerifyAccessToken(tok.AccessToken) != nil {
		return "", ErrUnauthenticated
	}
	return id.Subject, nil
}

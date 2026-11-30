package application

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func testJWT(t *testing.T, key *rsa.PrivateKey, claims map[string]any) string {
	t.Helper()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","kid":"test"}`))
	data, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	unsigned := header + "." + base64.RawURLEncoding.EncodeToString(data)
	hash := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, hash[:])
	if err != nil {
		t.Fatal(err)
	}
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestOIDCVerification(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var issuer string
	now := time.Now()
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		authJSON(w, map[string]any{
			"issuer": issuer, "authorization_endpoint": issuer + "/authorize",
			"token_endpoint": issuer + "/token", "jwks_uri": issuer + "/keys",
			"id_token_signing_alg_values_supported": []string{"RS256"},
			"code_challenge_methods_supported":      []string{"S256"},
		})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		authJSON(w, map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "kid": "test", "alg": "RS256", "use": "sig",
			"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if r.ParseForm() != nil || r.Form.Get("code_verifier") != "verifier" || r.Form.Get("grant_type") != "authorization_code" || r.Form.Get("redirect_uri") != "https://app.example/auth/callback" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		client, secret, ok := r.BasicAuth()
		if !ok {
			client, secret = r.Form.Get("client_id"), r.Form.Get("client_secret")
		}
		if client != "app" || secret != "test-secret" {
			http.Error(w, "bad client", http.StatusUnauthorized)
			return
		}
		claims := map[string]any{"iss": issuer, "sub": "verified-subject", "aud": "app", "exp": now.Add(time.Hour).Unix(), "iat": now.Unix(), "nonce": "nonce"}
		signingKey := key
		switch r.Form.Get("code") {
		case "valid":
		case "issuer":
			claims["iss"] = "https://other.invalid"
		case "audience":
			claims["aud"] = "other"
		case "expired":
			claims["exp"] = now.Add(-time.Hour).Unix()
		case "nonce":
			claims["nonce"] = "different"
		case "signature":
			signingKey = otherKey
		case "party":
			claims["azp"] = "other"
		case "multi":
			claims["aud"] = []string{"app", "other"}
		case "accesshash":
			claims["at_hash"] = "wrong"
		case "missing":
			authJSON(w, map[string]string{"access_token": "access", "token_type": "Bearer"})
			return
		default:
			http.Error(w, "invalid code", http.StatusBadRequest)
			return
		}
		authJSON(w, map[string]string{"access_token": "access", "token_type": "Bearer", "id_token": testJWT(t, signingKey, claims)})
	})
	server := httptest.NewUnstartedServer(mux)
	issuer = "http://" + server.Listener.Addr().String()
	server.Start()
	defer server.Close()
	g, err := newOIDC(context.Background(), issuer, "app", "test-secret", "https://app.example/auth/callback")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := g.AuthorizationURL("state", "nonce", "challenge")
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{"state": "state", "nonce": "nonce", "code_challenge": "challenge", "code_challenge_method": "S256", "scope": "openid", "response_type": "code", "client_id": "app", "redirect_uri": "https://app.example/auth/callback"} {
		if u.Query().Get(k) != want {
			t.Fatal("authorization parameter mismatch", k)
		}
	}
	if strings.Contains(raw, "test-secret") {
		t.Fatal("secret in authorization URL")
	}
	if subject, err := g.Exchange(context.Background(), "valid", "verifier", "nonce"); err != nil || subject != "verified-subject" {
		t.Fatal("valid token rejected", err)
	}
	for _, code := range []string{"issuer", "audience", "expired", "nonce", "signature", "party", "multi", "accesshash", "missing", "unknown"} {
		if subject, err := g.Exchange(context.Background(), code, "verifier", "nonce"); subject != "" || !errors.Is(err, ErrUnauthenticated) {
			t.Fatal("invalid token accepted", code, err)
		}
	}
}

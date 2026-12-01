package application

import (
	"context"
	"database/sql"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Abbygree11/Hero-Builder/internal/compendium"
)

// NewServer assembles the HTTP transport. The caller owns db, performs
// migrations and initializes the trusted OIDC provider before serving.
func NewServer(c ServerConfig, db *sql.DB, provider IdentityProvider) (*http.Server, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if db == nil || provider == nil {
		return nil, ErrInvalid
	}
	auth, err := NewAuthHTTP(NewAuthService(NewPostgresAuthStore(db), provider, nil), c.Origin, c.Development)
	if err != nil {
		return nil, err
	}
	api, err := NewCharacterHTTP(New(NewPostgresStore(db)), auth)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	auth.Register(mux)
	api.Register(mux)
	registerLocalization(mux)
	if c.StarterPreview {
		api.RegisterStarterPreview(mux)
		registerStarterUI(mux)
		registerCharacterMedia(mux, auth, NewCharacterMediaStore(db))
		if c.CompendiumDir != "" {
			catalog, err := compendium.Load(c.CompendiumDir)
			if err != nil {
				return nil, err
			}
			registerCompendium(mux, auth, catalog)
		}
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	if !c.StarterPreview {
		mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, "Hero Builder API\n")
		})
	}
	origin, err := url.Parse(c.Origin)
	if err != nil {
		return nil, ErrInvalid
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeaders(w)
		if !strings.EqualFold(r.Host, origin.Host) {
			http.Error(w, "invalid host", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()
		mux.ServeHTTP(w, r.WithContext(ctx))
	})
	return &http.Server{
		Addr:              c.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      35 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    32 << 10,
		// Avoid default panic/error logging of potentially sensitive
		// request data; structured redacted diagnostics are a later task.
		ErrorLog: log.New(io.Discard, "", 0),
	}, nil
}

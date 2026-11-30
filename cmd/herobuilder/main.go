package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Abbygree11/Hero-Builder/internal/application"
	_ "github.com/lib/pq"
)

func run(ctx context.Context) error {
	c, err := application.LoadServerConfig(os.Getenv)
	if err != nil {
		return err
	}
	db, err := sql.Open("postgres", c.DatabaseDSN)
	if err != nil {
		return errors.New("database configuration failed")
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	startup, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := db.PingContext(startup); err != nil {
		return errors.New("database connection failed")
	}
	if err := application.Migrate(startup, db); err != nil {
		return errors.New("database migration failed")
	}
	provider, err := application.NewGoogleOIDC(startup, c.ClientID, c.ClientSecret, c.Origin, c.Development)
	if err != nil {
		return errors.New("Google OIDC initialization failed")
	}
	srv, err := application.NewServer(c, db, provider)
	if err != nil {
		return errors.New("server initialization failed")
	}
	done := make(chan error, 1)
	go func() {
		done <- srv.ListenAndServe()
	}()
	log.Print("Hero Builder starting on loopback")
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return errors.New("HTTP listener failed")
		}
		return nil
	case <-ctx.Done():
		shutdown, stop := context.WithTimeout(context.Background(), 30*time.Second)
		defer stop()
		if err := srv.Shutdown(shutdown); err != nil {
			_ = srv.Close()
			return errors.New("HTTP shutdown failed")
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			return errors.New("HTTP listener failed")
		}
		return nil
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

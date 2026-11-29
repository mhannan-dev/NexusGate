// Command management-api runs the NexusGate management API.
//
// Usage:
//
//	management-api migrate   apply database migrations
//	management-api seed      create the initial admin user
//	management-api serve     start the HTTP API
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mhannan-dev/NexusGate/services/management-api/internal/auth"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/config"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/database"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/httpapi"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/store"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/users"
)

const usage = `usage: management-api <command>

commands:
  migrate   apply database migrations
  seed      create the initial admin user (skipped if the email exists)
  serve     start the HTTP API`

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	var err error
	switch os.Args[1] {
	case "migrate":
		err = runMigrate(ctx)
	case "seed":
		err = runSeed(ctx)
	case "serve":
		err = runServe(ctx, log)
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func runMigrate(ctx context.Context) error {
	cfg, err := config.LoadDatabase()
	if err != nil {
		return err
	}
	pool, err := database.Connect(ctx, cfg.URL)
	if err != nil {
		return err
	}
	defer pool.Close()
	return database.Migrate(ctx, pool)
}

func runSeed(ctx context.Context) error {
	cfg, err := config.LoadDatabase()
	if err != nil {
		return err
	}
	pool, err := database.Connect(ctx, cfg.URL)
	if err != nil {
		return err
	}
	defer pool.Close()

	res, err := users.SeedAdmin(ctx, store.New(pool))
	if err != nil {
		return err
	}
	switch {
	case !res.Created:
		fmt.Printf("user %s already exists; nothing changed\n", res.Email)
	case res.Generated != "":
		fmt.Printf("created admin user %s\ngenerated password (shown once, store it now): %s\n", res.Email, res.Generated)
	default:
		fmt.Printf("created admin user %s with the password from NEXUSGATE_SEED_ADMIN_PASSWORD\n", res.Email)
	}
	return nil
}

func runServe(ctx context.Context, log *slog.Logger) error {
	dbCfg, err := config.LoadDatabase()
	if err != nil {
		return err
	}
	srvCfg, err := config.LoadServer()
	if err != nil {
		return err
	}
	pool, err := database.Connect(ctx, dbCfg.URL)
	if err != nil {
		return err
	}
	defer pool.Close()

	gin.SetMode(gin.ReleaseMode)
	queries := store.New(pool)
	tokens := auth.NewTokens(srvCfg.JWTSecret, srvCfg.TokenTTL)
	authService := auth.NewService(queries, tokens, log)
	authHandler := httpapi.NewAuthHandler(authService, log)
	srv := &http.Server{
		Addr:              srvCfg.Addr,
		Handler:           httpapi.NewRouter(authHandler, log),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("management API listening", "addr", srvCfg.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

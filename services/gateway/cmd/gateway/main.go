// Command gateway runs the NexusGate data plane.
//
// It routes requests to upstreams using the JSON route file in NEXUSGATE_CONFIG and listens on
// NEXUSGATE_LISTEN_ADDR (default 127.0.0.1:8080).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/mhannan-dev/NexusGate/services/gateway/internal/admin"
	"github.com/mhannan-dev/NexusGate/services/gateway/internal/config"
	"github.com/mhannan-dev/NexusGate/services/gateway/internal/proxy"
	"github.com/mhannan-dev/NexusGate/services/gateway/internal/telemetry"
)

const (
	readHeaderTimeout = 5 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 10 * time.Second
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(ctx, os.Getenv, logger, nil, nil); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run loads configuration and serves until ctx is cancelled. When listener is nil it listens on
// the configured listen address; tests pass their own listener.
func run(ctx context.Context, getenv func(string) string, logger *slog.Logger, listener, adminListener net.Listener) error {
	cfg, err := config.Load(getenv)
	if err != nil {
		return err
	}

	if listener == nil {
		listener, err = net.Listen("tcp", cfg.ListenAddr)
		if err != nil {
			return fmt.Errorf("listen on %s: %w", cfg.ListenAddr, err)
		}
	}
	defer func() { _ = listener.Close() }()
	if adminListener == nil {
		adminListener, err = net.Listen("tcp", cfg.AdminAddr)
		if err != nil {
			return fmt.Errorf("admin listen on %s: %w", cfg.AdminAddr, err)
		}
	}
	defer func() { _ = adminListener.Close() }()

	metrics := telemetry.New()
	opts := proxy.DefaultOptions(cfg.Routes, logger)
	opts.ObserveUpstreamError = metrics.UpstreamError
	handler := proxy.New(opts)
	server := newServer(metrics.Wrap(handler), logger, readHeaderTimeout)
	var ready atomic.Bool
	adminServer := admin.New(&ready, metrics.Handler())
	return serve(ctx, server, listener, adminServer, adminListener, &ready, logger, cfg)
}

// newServer configures the HTTP server. A client that does not finish sending request headers
// within headerTimeout is disconnected without a response.
func newServer(handler http.Handler, logger *slog.Logger, headerTimeout time.Duration) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: headerTimeout,
		IdleTimeout:       idleTimeout,
		// ReadTimeout and WriteTimeout stay zero so they cannot cut off long streamed responses;
		// the handler applies its own body and upstream timeouts.
		ErrorLog: slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}
}

func serve(ctx context.Context, server *http.Server, listener net.Listener, adminServer *http.Server, adminListener net.Listener, ready *atomic.Bool, logger *slog.Logger, cfg config.Gateway) error {
	errCh := make(chan error, 2)
	ready.Store(true)
	go func() { errCh <- adminServer.Serve(adminListener) }()
	go func() {
		logger.Info("gateway listening", "addr", listener.Addr().String(), "routes", cfg.Routes.Len(), "config", cfg.ConfigPath)
		errCh <- server.Serve(listener)
	}()

	var serveErr error
	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			serveErr = err
		}
	case <-ctx.Done():
	}
	ready.Store(false)
	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	trafficErr := server.Shutdown(shutdownCtx)
	if trafficErr != nil {
		_ = server.Close()
	}
	adminErr := adminServer.Shutdown(shutdownCtx)
	if adminErr != nil {
		_ = adminServer.Close()
	}
	return errors.Join(serveErr, trafficErr, adminErr)
}

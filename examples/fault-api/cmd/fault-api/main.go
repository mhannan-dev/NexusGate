package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mhannan-dev/NexusGate/examples/fault-api/internal/handler"
)

const defaultAddr = "127.0.0.1:9100"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:], os.Getenv); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string) error {
	addr := getenv("FAULT_API_ADDR")
	if addr == "" {
		addr = defaultAddr
	}

	if len(args) > 0 {
		if args[0] != "healthcheck" || len(args) != 1 {
			return fmt.Errorf("usage: fault-api [healthcheck]")
		}
		return healthcheck(ctx, addr)
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}

	server := &http.Server{
		Handler:           handler.New(handler.Options{}),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Serve(listener)
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shut down server: %w", err)
		}
		if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	}
}

func healthcheck(ctx context.Context, addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("parse FAULT_API_ADDR: %w", err)
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		addr = net.JoinHostPort("127.0.0.1", port)
	}

	client := &http.Client{Timeout: 2 * time.Second}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/healthz", nil)
	if err != nil {
		return fmt.Errorf("create health request: %w", err)
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("request /healthz: %w", err)
	}
	status := response.Status
	if err := response.Body.Close(); err != nil {
		return fmt.Errorf("close health response body: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("/healthz returned %s", status)
	}
	return nil
}

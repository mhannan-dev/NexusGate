package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestRunFailsWithoutUpstream(t *testing.T) {
	err := run(context.Background(), func(string) string { return "" }, discardLogger(), nil)
	if err == nil || !strings.Contains(err.Error(), "NEXUSGATE_UPSTREAM_URL") {
		t.Fatalf("run() error = %v, want a configuration error naming NEXUSGATE_UPSTREAM_URL", err)
	}
}

func TestRunServesAndShutsDown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	getenv := func(key string) string {
		if key == "NEXUSGATE_UPSTREAM_URL" {
			return "http://127.0.0.1:9000"
		}
		return ""
	}
	go func() { done <- run(ctx, getenv, discardLogger(), listener) }()

	// Paths outside /proxy/ are rejected without contacting the upstream.
	var res *http.Response
	for range 50 {
		res, err = http.Get("http://" + addr + "/admin")
		if err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("server did not start: %v", err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("GET /admin status = %d, want 404", res.StatusCode)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run() after cancel returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run() did not return after the context was cancelled")
	}
}

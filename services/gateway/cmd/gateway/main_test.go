package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestRunFailsWithoutUpstream(t *testing.T) {
	err := run(context.Background(), func(string) string { return "" }, discardLogger(), nil)
	if err == nil || !strings.Contains(err.Error(), "NEXUSGATE_CONFIG") {
		t.Fatalf("run() error = %v, want a configuration error naming NEXUSGATE_CONFIG", err)
	}
}

func TestSlowHeadersCloseConnectionWithoutReachingHandler(t *testing.T) {
	var handlerCalled atomic.Bool
	handler := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { handlerCalled.Store(true) })
	srv := newServer(handler, discardLogger(), 100*time.Millisecond)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(listener) }()
	t.Cleanup(func() { _ = srv.Close() })

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	// Start a request but never finish the headers.
	if _, err := io.WriteString(conn, "GET /proxy/items HTTP/1.1\r\nHost: gateway.test\r\n"); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	start := time.Now()
	_, err = conn.Read(make([]byte, 1))
	if err == nil {
		t.Fatal("server answered a request whose headers never finished")
	}
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		t.Fatal("server kept the connection open past the header timeout")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("connection closed after %v, want about 100ms", elapsed)
	}
	if handlerCalled.Load() {
		t.Fatal("handler ran for a request with incomplete headers")
	}
}

func TestRunServesAndShutsDown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	routes := filepath.Join(t.TempDir(), "routes.json")
	if err := os.WriteFile(routes, []byte(`{"routes":[{"id":"orders","path_prefix":"/orders","upstream":"http://127.0.0.1:9000"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	getenv := func(key string) string {
		if key == "NEXUSGATE_CONFIG" {
			return routes
		}
		return ""
	}
	go func() { done <- run(ctx, getenv, discardLogger(), listener) }()

	// Paths that match no route are rejected without contacting an upstream.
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

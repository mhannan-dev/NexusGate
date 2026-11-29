package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mhannan-dev/NexusGate/services/gateway/internal/admin"
	"github.com/mhannan-dev/NexusGate/services/gateway/internal/config"
	"github.com/mhannan-dev/NexusGate/services/gateway/internal/routing"
)

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// testClient never keeps or pre-dials idle connections. The default transport can dial a spare
// connection that never sends a request; Server.Shutdown waits up to 5 s for such a connection,
// which made the shutdown tests flaky under the race detector.
var testClient = &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

func TestReadinessTurnsFalseBeforeTrafficDrains(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	defer unblock()
	traffic := newServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusOK)
	}), discardLogger(), readHeaderTimeout)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = traffic.Close() }()
	adminListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var ready atomic.Bool
	adminServer := admin.New(&ready, nil)
	defer func() { _ = adminServer.Close() }()
	table, err := routing.Parse(strings.NewReader(`{"routes":[{"id":"orders","path_prefix":"/orders","upstream":"http://127.0.0.1:9000"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, traffic, listener, adminServer, adminListener, &ready, discardLogger(), config.Gateway{Routes: table})
	}()
	requestDone := make(chan struct{})
	go func() {
		defer close(requestDone)
		res, err := testClient.Get("http://" + listener.Addr().String())
		if err == nil {
			_ = res.Body.Close()
		}
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("traffic did not start")
	}
	cancel()
	deadline := time.Now().Add(3 * time.Second)
	for ready.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	for path, want := range map[string]int{"/health/ready": http.StatusServiceUnavailable, "/health/live": http.StatusOK} {
		res, err := testClient.Get("http://" + adminListener.Addr().String() + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("%s during drain: %d, want %d", path, res.StatusCode, want)
		}
	}
	select {
	case err := <-done:
		t.Fatalf("returned before drain finished: %v", err)
	default:
	}
	unblock()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("shutdown did not finish")
	}
	<-requestDone
}

func TestAdminHealthDoesNotReachTraffic(t *testing.T) {
	var ready atomic.Bool
	r := httptest.NewRecorder()
	admin.New(&ready, nil).Handler.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if r.Code != http.StatusNotFound {
		t.Fatalf("unregistered metrics: %d", r.Code)
	}
}

func TestRunFailsWithoutUpstream(t *testing.T) {
	err := run(context.Background(), func(string) string { return "" }, discardLogger(), nil, nil)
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
	adminListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	go func() { done <- run(ctx, getenv, discardLogger(), listener, adminListener) }()

	// Paths that match no route are rejected without contacting an upstream.
	var res *http.Response
	for range 50 {
		res, err = testClient.Get("http://" + addr + "/admin")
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
	for _, path := range []string{"/health/live", "/health/ready", "/metrics"} {
		res, err := testClient.Get("http://" + addr + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusNotFound {
			t.Fatalf("traffic %s: %d", path, res.StatusCode)
		}
	}
	for _, path := range []string{"/health/live", "/health/ready"} {
		res, err := testClient.Get("http://" + adminListener.Addr().String() + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("admin %s: %d", path, res.StatusCode)
		}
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

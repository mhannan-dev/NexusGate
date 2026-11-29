package proxy_test

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mhannan-dev/NexusGate/services/gateway/internal/proxy"
	"github.com/mhannan-dev/NexusGate/services/gateway/internal/routing"
	"github.com/mhannan-dev/NexusGate/services/gateway/internal/telemetry"
)

// upstream is a test server that records every request it receives.
type upstream struct {
	*httptest.Server
	mu       sync.Mutex
	requests []recordedRequest
}

type recordedRequest struct {
	method     string
	requestURI string
	host       string
	header     http.Header
	body       []byte
}

func newUpstream(t *testing.T, respond http.HandlerFunc) *upstream {
	t.Helper()
	u := &upstream{}
	u.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		u.mu.Lock()
		u.requests = append(u.requests, recordedRequest{r.Method, r.RequestURI, r.Host, r.Header.Clone(), body})
		u.mu.Unlock()
		if respond != nil {
			respond(w, r)
		}
	}))
	t.Cleanup(u.Close)
	return u
}

func (u *upstream) calls() []recordedRequest {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]recordedRequest(nil), u.requests...)
}

// newGateway serves the proxy handler in front of upstreamURL with one route: prefix /proxy,
// stripped, which is the route file that reproduces v0.1.0 (see the gateway README). Timeouts
// default to a generous 10 s so tests that do not exercise a timeout stay reliable on a busy
// machine or under the race detector; each timeout test sets its own value through adjust.
func newGateway(t testing.TB, upstreamURL string, adjust func(*proxy.Options)) string {
	t.Helper()
	return newRoutedGateway(t, fmt.Sprintf(`{"routes":[{"id":"proxy","path_prefix":"/proxy","strip_prefix":true,"upstream":%q}]}`, upstreamURL), adjust)
}

// newRoutedGateway serves the proxy handler with the given route file contents.
func newRoutedGateway(t testing.TB, routesJSON string, adjust func(*proxy.Options)) string {
	t.Helper()
	table, err := routing.Parse(strings.NewReader(routesJSON))
	if err != nil {
		t.Fatalf("parse routes: %v", err)
	}
	opts := proxy.DefaultOptions(table, slog.New(slog.NewTextHandler(io.Discard, nil)))
	opts.ClientBodyTimeout = 10 * time.Second
	opts.UpstreamDialTimeout = 10 * time.Second
	opts.UpstreamHeaderTimeout = 10 * time.Second
	opts.UpstreamIdleTimeout = 10 * time.Second
	if adjust != nil {
		adjust(&opts)
	}
	metrics := telemetry.New()
	opts.ObserveUpstreamError = metrics.UpstreamError
	handler := proxy.New(opts)
	gw := httptest.NewServer(metrics.Wrap(handler))
	t.Cleanup(gw.Close)
	return gw.URL
}

// rawRequest sends a request line exactly as written, bypassing client-side URL cleaning.
func rawRequest(t *testing.T, gatewayURL, method, requestURI string) *http.Response {
	t.Helper()
	conn, err := net.Dial("tcp", strings.TrimPrefix(gatewayURL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if _, err := io.WriteString(conn, method+" "+requestURI+" HTTP/1.1\r\nHost: gateway.test\r\nConnection: close\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

// --- Task 2.1: forwarding and path rules -------------------------------------------------------

func TestForwardsPathAndQuery(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newGateway(t, up.URL, nil)

	res := rawRequest(t, gw, "GET", "/proxy/items/42?view=full")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d, want 200", res.StatusCode)
	}
	calls := up.calls()
	if len(calls) != 1 || calls[0].method != "GET" || calls[0].requestURI != "/items/42?view=full" {
		t.Fatalf("upstream received %+v, want GET /items/42?view=full", calls)
	}
}

func TestForwardsProxyRootAsSlash(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newGateway(t, up.URL, nil)

	rawRequest(t, gw, "GET", "/proxy/")
	if calls := up.calls(); len(calls) != 1 || calls[0].requestURI != "/" {
		t.Fatalf("upstream received %+v, want GET /", calls)
	}
}

func TestPreservesMethod(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newGateway(t, up.URL, nil)

	rawRequest(t, gw, "DELETE", "/proxy/items/42")
	if calls := up.calls(); len(calls) != 1 || calls[0].method != "DELETE" || calls[0].requestURI != "/items/42" {
		t.Fatalf("upstream received %+v, want DELETE /items/42", calls)
	}
}

func TestDoubleSlashStaysOnConfiguredUpstream(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newGateway(t, up.URL, nil)

	rawRequest(t, gw, "GET", "/proxy//evil.example/x")
	calls := up.calls()
	if len(calls) != 1 {
		t.Fatalf("upstream received %d requests, want 1", len(calls))
	}
	if calls[0].requestURI != "//evil.example/x" {
		t.Fatalf("upstream request URI %q, want //evil.example/x", calls[0].requestURI)
	}
	if want := strings.TrimPrefix(up.URL, "http://"); calls[0].host != want {
		t.Fatalf("upstream Host header %q, want %q", calls[0].host, want)
	}
}

func TestPreservesEncodedPath(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newGateway(t, up.URL, nil)

	rawRequest(t, gw, "GET", "/proxy/files/a%20b%2Fc")
	if calls := up.calls(); len(calls) != 1 || calls[0].requestURI != "/files/a%20b%2Fc" {
		t.Fatalf("upstream received %+v, want the encoding preserved", calls)
	}
}

func TestRejectsPathsOutsideProxyRoute(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newGateway(t, up.URL, nil)

	// "/proxy" itself now matches the route (prefix is the whole path) and is forwarded as "/".
	// See TestPrefixIsTheWholePath.
	for _, path := range []string{"/admin", "/proxyx/items", "/"} {
		if res := rawRequest(t, gw, "GET", path); res.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404", path, res.StatusCode)
		}
	}
	if n := len(up.calls()); n != 0 {
		t.Fatalf("upstream received %d requests, want 0", n)
	}
}

func TestRejectsDotSegments(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newGateway(t, up.URL, nil)

	for _, path := range []string{"/proxy/a/../b", "/proxy/a/%2e%2E/b", "/proxy/./b", "/proxy/a/%2E/b", "/proxy/..", "/proxy/a/..%2fb", "/proxy/a/%zz"} {
		if res := rawRequest(t, gw, "GET", path); res.StatusCode != http.StatusBadRequest {
			t.Errorf("GET %s: status %d, want 400", path, res.StatusCode)
		}
	}
	if n := len(up.calls()); n != 0 {
		t.Fatalf("upstream received %d requests, want 0", n)
	}
}

// --- Task 2.2: body limit and client body timeout ----------------------------------------------

func TestForwardsBodyWithinLimit(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newGateway(t, up.URL, nil)

	body := make([]byte, 512<<10)
	_, _ = rand.Read(body)
	res, err := http.Post(gw+"/proxy/items", "application/octet-stream", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	calls := up.calls()
	if res.StatusCode != http.StatusOK || len(calls) != 1 || !bytes.Equal(calls[0].body, body) {
		t.Fatalf("status %d, upstream calls %d: body was not forwarded intact", res.StatusCode, len(calls))
	}
}

func TestRejectsDeclaredOversizedBody(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newGateway(t, up.URL, nil)

	res, err := http.Post(gw+"/proxy/items", "application/octet-stream", bytes.NewReader(make([]byte, (1<<20)+1)))
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status %d, want 413", res.StatusCode)
	}
	if n := len(up.calls()); n != 0 {
		t.Fatalf("upstream received %d requests, want 0", n)
	}
}

// onlyReader hides the length of a reader so the client must use chunked encoding.
type onlyReader struct{ io.Reader }

func TestRejectsChunkedOversizedBody(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newGateway(t, up.URL, nil)

	req, _ := http.NewRequest(http.MethodPost, gw+"/proxy/items", onlyReader{bytes.NewReader(make([]byte, 2<<20))})
	if req.ContentLength != 0 {
		t.Fatal("request must not declare a length")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status %d, want 413", res.StatusCode)
	}
	if n := len(up.calls()); n != 0 {
		t.Fatalf("upstream received %d requests, want 0", n)
	}
}

func TestRejectsSlowBodyWith408(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newGateway(t, up.URL, func(o *proxy.Options) { o.ClientBodyTimeout = 100 * time.Millisecond })

	conn, err := net.Dial("tcp", strings.TrimPrefix(gw, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	// Declare 10 bytes, send 3, then stall.
	if _, err := io.WriteString(conn, "POST /proxy/items HTTP/1.1\r\nHost: gateway.test\r\nContent-Length: 10\r\n\r\nabc"); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("no response to a stalled body: %v", err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusRequestTimeout {
		t.Fatalf("status %d, want 408", res.StatusCode)
	}
	if n := len(up.calls()); n != 0 {
		t.Fatalf("upstream received %d requests, want 0", n)
	}
}

// --- Task 2.3: headers, redirects and streaming ------------------------------------------------

func TestRemovesHopByHopRequestHeaders(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newGateway(t, up.URL, nil)

	req, _ := http.NewRequest(http.MethodGet, gw+"/proxy/items", nil)
	req.Header.Set("X-Request-Tag", "a")
	req.Header.Set("Connection", "X-Secret")
	req.Header.Set("X-Secret", "b")
	req.Header.Set("Keep-Alive", "timeout=5")
	req.Header.Set("X-Forwarded-For", "203.0.113.7")
	req.Header.Set("Forwarded", "for=203.0.113.7")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()

	calls := up.calls()
	if len(calls) != 1 {
		t.Fatalf("upstream received %d requests, want 1", len(calls))
	}
	h := calls[0].header
	if h.Get("X-Request-Tag") != "a" {
		t.Errorf("end-to-end header X-Request-Tag was not forwarded")
	}
	for _, name := range []string{"X-Secret", "Keep-Alive", "X-Forwarded-For", "Forwarded"} {
		if v := h.Get(name); v != "" {
			t.Errorf("upstream received %s: %q, want it removed", name, v)
		}
	}
	if strings.Contains(strings.ToLower(h.Get("Connection")), "x-secret") {
		t.Errorf("upstream received Connection: %q", h.Get("Connection"))
	}
}

func TestRemovesHopByHopResponseHeaders(t *testing.T) {
	// The upstream writes a raw response so that its hop-by-hop headers really reach the gateway.
	up := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		conn, buf, err := http.NewResponseController(w).Hijack()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_, _ = buf.WriteString("HTTP/1.1 200 OK\r\nX-Result: ok\r\nKeep-Alive: timeout=5\r\nConnection: X-Up-Secret\r\nX-Up-Secret: s\r\nContent-Length: 2\r\n\r\nok")
		_ = buf.Flush()
	})
	gw := newGateway(t, up.URL, nil)

	res, err := http.Get(gw + "/proxy/items")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.Header.Get("X-Result") != "ok" || string(body) != "ok" {
		t.Fatalf("end-to-end header or body missing: header %q, body %q", res.Header.Get("X-Result"), body)
	}
	for _, name := range []string{"Keep-Alive", "X-Up-Secret"} {
		if v := res.Header.Get(name); v != "" {
			t.Errorf("client received %s: %q, want it removed", name, v)
		}
	}
}

func TestRelaysStatusAndBody(t *testing.T) {
	up := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, "created")
	})
	gw := newGateway(t, up.URL, nil)

	res, err := http.Post(gw+"/proxy/items", "text/plain", strings.NewReader("new item"))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusCreated || string(body) != "created" {
		t.Fatalf("got %d %q, want 201 \"created\"", res.StatusCode, body)
	}
}

func TestRelaysRedirectWithoutFollowing(t *testing.T) {
	up := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "http://203.0.113.10/")
		w.WriteHeader(http.StatusFound)
	})
	gw := newGateway(t, up.URL, nil)

	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Get(gw + "/proxy/old")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusFound || res.Header.Get("Location") != "http://203.0.113.10/" {
		t.Fatalf("got %d Location %q, want 302 http://203.0.113.10/", res.StatusCode, res.Header.Get("Location"))
	}
	if n := len(up.calls()); n != 1 {
		t.Fatalf("upstream received %d requests, want exactly 1 (no redirect following)", n)
	}
}

func TestStreamsChunksBeforeResponseCompletes(t *testing.T) {
	release := make(chan struct{})
	up := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "first-chunk\n")
		_ = http.NewResponseController(w).Flush()
		<-release
		_, _ = io.WriteString(w, "second-chunk\n")
	})
	gw := newGateway(t, up.URL, func(o *proxy.Options) { o.UpstreamIdleTimeout = 5 * time.Second })
	defer close(release)

	res, err := http.Get(gw + "/proxy/stream")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()

	line := make(chan string, 1)
	go func() {
		s, _ := bufio.NewReader(res.Body).ReadString('\n')
		line <- s
	}()
	select {
	case got := <-line:
		if got != "first-chunk\n" {
			t.Fatalf("first chunk %q", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("first chunk did not arrive while the upstream was still sending")
	}
}

// --- Task 3.1: upstream failures ---------------------------------------------------------------

func TestUnreachableUpstreamReturns502(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedAddr := l.Addr().String()
	_ = l.Close()
	gw := newGateway(t, "http://"+closedAddr, nil)

	res, err := http.Get(gw + "/proxy/items")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusBadGateway {
		t.Fatalf("status %d, want 502", res.StatusCode)
	}
}

func TestSlowUpstreamHeadersReturn504(t *testing.T) {
	release := make(chan struct{})
	up := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	gw := newGateway(t, up.URL, func(o *proxy.Options) { o.UpstreamHeaderTimeout = 100 * time.Millisecond })
	defer close(release)

	start := time.Now()
	res, err := http.Get(gw + "/proxy/slow")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusGatewayTimeout {
		t.Fatalf("status %d, want 504", res.StatusCode)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("504 took %v; the header timeout was not applied", elapsed)
	}
}

// --- Task 3.2: upstream body idle timeout ------------------------------------------------------

func TestLongStreamWithRegularChunksCompletes(t *testing.T) {
	up := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		rc := http.NewResponseController(w)
		for range 8 {
			_, _ = io.WriteString(w, "tick\n")
			_ = rc.Flush()
			time.Sleep(100 * time.Millisecond) // total ~800 ms, longer than the 500 ms idle timeout
		}
	})
	gw := newGateway(t, up.URL, func(o *proxy.Options) { o.UpstreamIdleTimeout = 500 * time.Millisecond })

	res, err := http.Get(gw + "/proxy/stream")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if err != nil {
		t.Fatalf("stream was cut off: %v (received %q)", err, body)
	}
	if strings.Count(string(body), "tick") != 8 {
		t.Fatalf("received %q, want 8 ticks", body)
	}
}

func TestIdleStreamIsTerminated(t *testing.T) {
	release := make(chan struct{})
	up := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100") // promise more than is sent
		_, _ = io.WriteString(w, "partial")
		_ = http.NewResponseController(w).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	gw := newGateway(t, up.URL, func(o *proxy.Options) { o.UpstreamIdleTimeout = 100 * time.Millisecond })
	defer close(release)

	res, err := http.Get(gw + "/proxy/stream")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d, want the upstream's 200", res.StatusCode)
	}
	done := make(chan error, 1)
	go func() {
		_, err := io.ReadAll(res.Body)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("idle stream ended cleanly; want the response to be cut off")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("idle stream was not terminated")
	}
	_ = res.Body.Close()
}

// --- add-gateway-route-config: routing through the proxy ---------------------------------------

func TestRoutesToUpstreamsByPrefixAndHost(t *testing.T) {
	orders := newUpstream(t, nil)
	catalog := newUpstream(t, nil)
	partner := newUpstream(t, nil)
	gw := newRoutedGateway(t, fmt.Sprintf(`{"routes":[
		{"id":"orders","path_prefix":"/orders","strip_prefix":true,"upstream":%q},
		{"id":"catalog","path_prefix":"/catalog","upstream":%q},
		{"id":"partner","host":"partner.shop.test","path_prefix":"/orders","upstream":%q}]}`,
		orders.URL, catalog.URL, partner.URL), nil)

	rawRequest(t, gw, "GET", "/orders/42?full=1")
	rawRequest(t, gw, "GET", "/catalog/shoes")

	if c := orders.calls(); len(c) != 1 || c[0].requestURI != "/42?full=1" {
		t.Fatalf("orders upstream received %+v, want GET /42?full=1 (prefix stripped)", c)
	}
	if c := catalog.calls(); len(c) != 1 || c[0].requestURI != "/catalog/shoes" {
		t.Fatalf("catalog upstream received %+v, want /catalog/shoes (prefix kept)", c)
	}

	req, _ := http.NewRequest(http.MethodGet, gw+"/orders/7", nil)
	req.Host = "partner.shop.test"
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if c := partner.calls(); len(c) != 1 || c[0].requestURI != "/orders/7" {
		t.Fatalf("partner upstream received %+v, want the host-specific route", c)
	}
	if n := len(orders.calls()); n != 1 {
		t.Fatalf("orders upstream received %d requests, want 1 (partner traffic must not reach it)", n)
	}
	if want := strings.TrimPrefix(partner.URL, "http://"); partner.calls()[0].host != want {
		t.Fatalf("partner upstream saw Host %q, want %q", partner.calls()[0].host, want)
	}
}

func TestPrefixIsTheWholePath(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newGateway(t, up.URL, nil)

	rawRequest(t, gw, "GET", "/proxy")
	if c := up.calls(); len(c) != 1 || c[0].requestURI != "/" {
		t.Fatalf("upstream received %+v, want GET /", c)
	}
}

func TestUnmatchedRequestsReturn404(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newRoutedGateway(t, fmt.Sprintf(`{"routes":[
		{"id":"read","path_prefix":"/orders","methods":["GET"],"upstream":%q}]}`, up.URL), nil)

	for _, req := range []struct{ method, path string }{{"GET", "/payments"}, {"DELETE", "/orders/1"}, {"GET", "/ordersx"}} {
		if res := rawRequest(t, gw, req.method, req.path); res.StatusCode != http.StatusNotFound {
			t.Errorf("%s %s: status %d, want 404", req.method, req.path, res.StatusCode)
		}
	}
	if n := len(up.calls()); n != 0 {
		t.Fatalf("upstream received %d requests, want 0", n)
	}
}

func TestDotSegmentsRejectedBeforeRouting(t *testing.T) {
	up := newUpstream(t, nil)
	gw := newRoutedGateway(t, fmt.Sprintf(`{"routes":[
		{"id":"public","path_prefix":"/public","upstream":%q}]}`, up.URL), nil)

	// Without the early check, /public/../admin could look like it belongs to /public.
	for _, path := range []string{"/public/../admin", "/public/%2e%2e/admin", "/orders/./b"} {
		if res := rawRequest(t, gw, "GET", path); res.StatusCode != http.StatusBadRequest {
			t.Errorf("GET %s: status %d, want 400", path, res.StatusCode)
		}
	}
	if n := len(up.calls()); n != 0 {
		t.Fatalf("upstream received %d requests, want 0", n)
	}
}

func TestRouteAvailableToWrappingHandlers(t *testing.T) {
	up := newUpstream(t, nil)
	table, err := routing.Parse(strings.NewReader(fmt.Sprintf(`{"routes":[{"id":"orders","path_prefix":"/orders","upstream":%q}]}`, up.URL)))
	if err != nil {
		t.Fatal(err)
	}
	opts := proxy.DefaultOptions(table, nil)
	// The client can receive the response before the wrapper's code after ServeHTTP runs, so
	// the wrapper reports what it saw over a channel.
	seen := make(chan string, 1)
	inner := proxy.New(opts)
	wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inner.ServeHTTP(w, r)
		id := ""
		if route := inner.Route(r); route != nil {
			id = route.ID
		}
		seen <- id
	})
	gw := httptest.NewServer(wrapped)
	defer gw.Close()

	res, err := http.Get(gw.URL + "/orders/1")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	select {
	case id := <-seen:
		if id != "orders" {
			t.Fatalf("wrapping handler saw route %q, want orders", id)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("wrapping handler did not finish")
	}
}

func TestRouteRejectsDotSegmentsWithoutAllocatingNormalLookup(t *testing.T) {
	table, err := routing.Parse(strings.NewReader(`{"routes":[{"id":"orders","path_prefix":"/orders","upstream":"http://127.0.0.1:9000"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	h := proxy.New(proxy.DefaultOptions(table, nil))
	for _, path := range []string{"/orders/a/../b", "/orders/./b", "/orders/%2e%2e/b", "/orders/a%2f..%2fb"} {
		if got := h.Route(httptest.NewRequest(http.MethodGet, path, nil)); got != nil {
			t.Errorf("Route(%s) = %s, want nil", path, got.ID)
		}
	}
	r := httptest.NewRequest(http.MethodGet, "/orders/1", nil)
	if got := h.Route(r); got == nil || got.ID != "orders" {
		t.Fatal("normal route did not match")
	}
	if allocs := testing.AllocsPerRun(100, func() { _ = h.Route(r) }); allocs != 0 {
		t.Fatalf("Route allocates %v times, want 0", allocs)
	}
}

package telemetry

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mhannan-dev/NexusGate/services/gateway/internal/proxy"
	"github.com/mhannan-dev/NexusGate/services/gateway/internal/routing"
)

type sample struct {
	labels                   map[string]string
	counter, gauge, duration float64
	count                    uint64
}

func samples(t *testing.T, m *Metrics, name string) []sample {
	t.Helper()
	families, err := m.registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	var result []sample
	for _, family := range families {
		if family.GetName() != name {
			continue
		}
		for _, metric := range family.Metric {
			s := sample{labels: map[string]string{}, counter: metric.GetCounter().GetValue(), gauge: metric.GetGauge().GetValue(), count: metric.GetHistogram().GetSampleCount(), duration: metric.GetHistogram().GetSampleSum()}
			for _, label := range metric.Label {
				s.labels[label.GetName()] = label.GetValue()
			}
			result = append(result, s)
		}
	}
	return result
}

func matchingSample(t *testing.T, m *Metrics, name string, labels map[string]string) sample {
	t.Helper()
	for _, s := range samples(t, m, name) {
		if reflect.DeepEqual(s.labels, labels) {
			return s
		}
	}
	t.Fatalf("%s missing labels %v", name, labels)
	return sample{}
}

func instrumented(t *testing.T, upstream string, adjust func(*proxy.Options)) (*Metrics, http.Handler) {
	t.Helper()
	table, err := routing.Parse(strings.NewReader(fmt.Sprintf(`{"routes":[{"id":"orders","path_prefix":"/orders","upstream":%q},{"id":"payments","path_prefix":"/payments","upstream":%q}]}`, upstream, upstream)))
	if err != nil {
		t.Fatal(err)
	}
	m := New()
	opts := proxy.DefaultOptions(table, nil)
	opts.ObserveUpstreamError = m.UpstreamError
	if adjust != nil {
		adjust(&opts)
	}
	h := proxy.New(opts)
	return m, m.Wrap(h)
}

func requestLabels(route, method, class string) map[string]string {
	return map[string]string{"route": route, "method": method, "status_class": class}
}

func TestRoutedUnmatchedAndRejectedRequests(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	defer upstream.Close()
	m, handler := instrumented(t, upstream.URL, nil)
	for _, tc := range []struct {
		name, path, route string
		status            int
	}{
		{"routed request", "/orders/1", "orders", 200},
		{"unmatched request", "/not-configured", "unmatched", 404},
		{"dot segment rejected before routing", "/orders/a/../b", "unmatched", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRecorder()
			handler.ServeHTTP(r, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if r.Code != tc.status {
				t.Fatalf("status %d, want %d", r.Code, tc.status)
			}
		})
	}
	for _, tc := range []struct {
		route, class string
		count        float64
	}{{"orders", "2xx", 1}, {"unmatched", "4xx", 2}} {
		labels := requestLabels(tc.route, "GET", tc.class)
		if got := matchingSample(t, m, "nexusgate_requests_total", labels).counter; got != tc.count {
			t.Errorf("%v: %v requests, want %v", labels, got, tc.count)
		}
		if got := matchingSample(t, m, "nexusgate_request_duration_seconds", labels).count; got != uint64(tc.count) {
			t.Errorf("duration count %v, want %v", got, tc.count)
		}
	}
	if got := matchingSample(t, m, "nexusgate_requests_in_flight", map[string]string{}).gauge; got != 0 {
		t.Fatalf("in flight after completion: %v", got)
	}
}

func TestLabelsStayBoundedAcrossPathsHostsQueriesHeadersAndMethods(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer upstream.Close()
	m, handler := instrumented(t, upstream.URL, nil)
	for i := range 1000 {
		r := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/orders/%d?value=%d", i, i), nil)
		r.Host = fmt.Sprintf("host-%d.example", i)
		r.Header.Set("X-Request-ID", fmt.Sprintf("request-%d", i))
		handler.ServeHTTP(httptest.NewRecorder(), r)
	}
	for _, name := range []string{"nexusgate_requests_total", "nexusgate_request_duration_seconds"} {
		if got := len(samples(t, m, name)); got != 1 {
			t.Fatalf("%s has %d series for 1000 paths, want 1", name, got)
		}
	}
	labels := requestLabels("orders", "GET", "2xx")
	if got := matchingSample(t, m, "nexusgate_requests_total", labels).counter; got != 1000 {
		t.Fatalf("requests: %v", got)
	}
	for _, method := range []string{"FOO", "BAR", "get"} {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, "/orders/1", nil))
	}
	if got := matchingSample(t, m, "nexusgate_requests_total", requestLabels("orders", "OTHER", "2xx")).counter; got != 3 {
		t.Fatalf("OTHER requests: %v", got)
	}
	if got := len(samples(t, m, "nexusgate_requests_total")); got != 2 {
		t.Fatalf("series after unknown methods: %d", got)
	}
}

func TestUpstreamHeaderTimeoutAndUnreachable(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer upstream.Close()
	m, handler := instrumented(t, upstream.URL, func(o *proxy.Options) { o.UpstreamHeaderTimeout = 30 * time.Millisecond })
	r := httptest.NewRecorder()
	handler.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/payments/1", nil))
	if r.Code != http.StatusGatewayTimeout {
		t.Fatalf("header timeout: %d", r.Code)
	}
	if got := matchingSample(t, m, "nexusgate_upstream_errors_total", map[string]string{"route": "payments", "kind": "timeout"}).counter; got != 1 {
		t.Fatalf("timeouts: %v", got)
	}
	if got := matchingSample(t, m, "nexusgate_requests_total", requestLabels("payments", "GET", "5xx")).counter; got != 1 {
		t.Fatalf("5xx requests: %v", got)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	_ = listener.Close()
	m, handler = instrumented(t, "http://"+addr, nil)
	r = httptest.NewRecorder()
	handler.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/orders/1", nil))
	if r.Code != http.StatusBadGateway {
		t.Fatalf("unreachable: %d", r.Code)
	}
	if got := matchingSample(t, m, "nexusgate_upstream_errors_total", map[string]string{"route": "orders", "kind": "unreachable"}).counter; got != 1 {
		t.Fatalf("unreachable errors: %v", got)
	}
}

func waitForCompleted(t *testing.T, m *Metrics) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if s := samples(t, m, "nexusgate_request_duration_seconds"); len(s) > 0 && s[0].count > 0 {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("request did not finish")
}

func TestStreamingTracksWholeDurationAndInFlight(t *testing.T) {
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "first\n")
		w.(http.Flusher).Flush()
		<-release
		_, _ = io.WriteString(w, "last\n")
	}))
	t.Cleanup(upstream.Close)
	m, handler := instrumented(t, upstream.URL, nil)
	gateway := httptest.NewServer(handler)
	t.Cleanup(gateway.Close)
	t.Cleanup(unblock)
	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Get(gateway.URL + "/orders/1")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	reader := bufio.NewReader(res.Body)
	if line, err := reader.ReadString('\n'); err != nil || line != "first\n" {
		t.Fatalf("first chunk: %q, %v", line, err)
	}
	if got := matchingSample(t, m, "nexusgate_requests_in_flight", map[string]string{}).gauge; got != 1 {
		t.Fatalf("stream in flight: %v", got)
	}
	if got := len(samples(t, m, "nexusgate_requests_total")); got != 0 {
		t.Fatal("stream counted before completion")
	}
	if got := len(samples(t, m, "nexusgate_request_duration_seconds")); got != 0 {
		t.Fatal("duration observed before completion")
	}
	blockedStart := time.Now()
	time.Sleep(25 * time.Millisecond)
	minimum := time.Since(blockedStart)
	unblock()
	if body, err := io.ReadAll(reader); err != nil || string(body) != "last\n" {
		t.Fatalf("remaining stream: %q, %v", body, err)
	}
	waitForCompleted(t, m)
	if got := matchingSample(t, m, "nexusgate_request_duration_seconds", requestLabels("orders", "GET", "2xx")).duration; got < minimum.Seconds() {
		t.Fatalf("duration %v excludes blocked stream time %v", got, minimum)
	}
	if got := matchingSample(t, m, "nexusgate_requests_in_flight", map[string]string{}).gauge; got != 0 {
		t.Fatalf("completed stream in flight: %v", got)
	}
}

func TestIdleStreamCountsOneUpstreamError(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "first\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer upstream.Close()
	m, handler := instrumented(t, upstream.URL, func(o *proxy.Options) { o.UpstreamIdleTimeout = 30 * time.Millisecond })
	gateway := httptest.NewServer(handler)
	defer gateway.Close()
	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Get(gateway.URL + "/orders/1")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	_, err = io.ReadAll(res.Body)
	if err == nil {
		t.Fatal("idle stream was not cut off")
	}
	waitForCompleted(t, m)
	if got := matchingSample(t, m, "nexusgate_upstream_errors_total", map[string]string{"route": "orders", "kind": "idle"}).counter; got != 1 {
		t.Fatalf("idle errors: %v", got)
	}
	if got := matchingSample(t, m, "nexusgate_requests_total", requestLabels("orders", "GET", "2xx")).counter; got != 1 {
		t.Fatalf("aborted stream requests: %v", got)
	}
}

func TestClientGoneBeforeResponseIsNotASuccess(t *testing.T) {
	release := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer upstream.Close()
	defer close(release)
	m, handler := instrumented(t, upstream.URL, nil)

	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodGet, "/orders/1", nil).WithContext(ctx)
	time.AfterFunc(50*time.Millisecond, cancel)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)

	if got := matchingSample(t, m, "nexusgate_requests_total", requestLabels("orders", "GET", "4xx")).counter; got != 1 {
		t.Fatalf("client-gone request counted %v times as 4xx, want 1", got)
	}
	for _, s := range samples(t, m, "nexusgate_requests_total") {
		if s.labels["status_class"] == "2xx" {
			t.Fatalf("client-gone request was counted as a success: %v", s.labels)
		}
	}
}

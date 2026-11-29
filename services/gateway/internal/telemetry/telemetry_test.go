package telemetry

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/mhannan-dev/NexusGate/services/gateway/internal/admin"
)

func TestAdminScrapeIncludesGatewayRuntimeAndProcessMetrics(t *testing.T) {
	m := New()
	// Vectors expose a family once its first bounded label combination exists.
	m.requests.WithLabelValues("orders", "GET", "2xx").Inc()
	m.duration.WithLabelValues("orders", "GET", "2xx").Observe(.01)
	m.upstreamErrors.WithLabelValues("orders", "timeout").Inc()
	families, err := m.registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range families {
		if family.GetName() != "nexusgate_request_duration_seconds" {
			continue
		}
		buckets := family.Metric[0].GetHistogram().Bucket
		want := []float64{.001, .0025, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10}
		if len(buckets) != len(want) {
			t.Fatalf("buckets: %d, want %d", len(buckets), len(want))
		}
		for i, bucket := range buckets {
			if bucket.GetUpperBound() != want[i] {
				t.Errorf("bucket %d: %v, want %v", i, bucket.GetUpperBound(), want[i])
			}
		}
	}
	var ready atomic.Bool
	server := httptest.NewServer(admin.New(&ready, m.Handler()).Handler)
	defer server.Close()
	res, err := http.Get(server.URL + "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK || !strings.Contains(res.Header.Get("Content-Type"), "text/plain") {
		t.Fatalf("scrape: %d, %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	for _, name := range []string{"nexusgate_requests_total", "nexusgate_request_duration_seconds", "nexusgate_requests_in_flight", "nexusgate_upstream_errors_total", "go_goroutines", "process_start_time_seconds"} {
		if !strings.Contains(string(body), "# TYPE "+name+" ") {
			t.Errorf("missing metric %s", name)
		}
	}
	for _, sample := range []string{"nexusgate_request_duration_seconds_bucket{method=\"GET\",route=\"orders\",status_class=\"2xx\",le=\"0.001\"}", "nexusgate_request_duration_seconds_bucket{method=\"GET\",route=\"orders\",status_class=\"2xx\",le=\"10\"}"} {
		if !strings.Contains(string(body), sample) {
			t.Errorf("missing bucket %s", sample)
		}
	}
}

func TestRegistriesAreIndependent(t *testing.T) {
	first, second := New(), New()
	first.inFlight.Inc()
	families, err := second.registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range families {
		if family.GetName() == "nexusgate_requests_in_flight" && family.Metric[0].GetGauge().GetValue() != 0 {
			t.Fatal("independent registry shares gauge")
		}
	}
}

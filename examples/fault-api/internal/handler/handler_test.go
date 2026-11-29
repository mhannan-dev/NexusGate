package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type flushRecorder struct {
	*httptest.ResponseRecorder
	flushes int
}

type headerRecorder struct {
	*httptest.ResponseRecorder
	wroteHeader bool
}

func (r *headerRecorder) WriteHeader(code int) {
	r.wroteHeader = true
	r.ResponseRecorder.WriteHeader(code)
}

func (r *flushRecorder) Flush() {
	r.flushes++
	r.ResponseRecorder.Flush()
}

func TestEchoRequest(t *testing.T) {
	response := httptest.NewRecorder()
	New(Options{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/orders/7?view=full", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	var body echoResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode echo response: %v", err)
	}
	if body != (echoResponse{Method: "GET", Path: "/orders/7", Query: "view=full"}) {
		t.Fatalf("body = %#v", body)
	}
}

func TestDelay(t *testing.T) {
	var slept []time.Duration
	response := &headerRecorder{ResponseRecorder: httptest.NewRecorder()}
	New(Options{Sleep: func(_ context.Context, duration time.Duration) error {
		if response.wroteHeader {
			t.Error("response headers were written before the delay")
		}
		slept = append(slept, duration)
		return nil
	}}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/orders?delay=2ms", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if len(slept) != 1 || slept[0] != 2*time.Millisecond {
		t.Fatalf("sleep calls = %v, want [2ms]", slept)
	}
	if !response.wroteHeader {
		t.Fatal("response headers were not written after the delay")
	}
}

func TestDelayTooLong(t *testing.T) {
	response := httptest.NewRecorder()
	New(Options{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/orders?delay=5m", nil))
	assertBadParameter(t, response, "delay", "60s")
}

func TestFailurePercentages(t *testing.T) {
	for _, test := range []struct {
		query string
		want  int
	}{
		{query: "fail=100", want: http.StatusInternalServerError},
		{query: "fail=0", want: http.StatusOK},
	} {
		t.Run(test.query, func(t *testing.T) {
			response := httptest.NewRecorder()
			New(Options{IntN: func(int) int {
				t.Fatal("deterministic percentage must not use randomness")
				return 0
			}}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/payments?"+test.query, nil))
			if response.Code != test.want {
				t.Fatalf("status = %d, want %d", response.Code, test.want)
			}
		})
	}
}

func TestRandomFailurePercentage(t *testing.T) {
	for _, test := range []struct {
		random int
		want   int
	}{
		{random: 49, want: http.StatusInternalServerError},
		{random: 50, want: http.StatusOK},
	} {
		response := httptest.NewRecorder()
		New(Options{IntN: func(n int) int {
			if n != 100 {
				t.Fatalf("random bound = %d, want 100", n)
			}
			return test.random
		}}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/payments?fail=50", nil))
		if response.Code != test.want {
			t.Errorf("random=%d: status = %d, want %d", test.random, response.Code, test.want)
		}
	}
}

func TestChosenStatus(t *testing.T) {
	response := httptest.NewRecorder()
	New(Options{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/payments?status=503", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

func TestChosenStatusOverridesFailure(t *testing.T) {
	response := httptest.NewRecorder()
	New(Options{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/payments?fail=100&status=503", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

func TestStreamFlushesChunksAtInterval(t *testing.T) {
	var slept []time.Duration
	response := &flushRecorder{ResponseRecorder: httptest.NewRecorder()}
	New(Options{Sleep: func(_ context.Context, duration time.Duration) error {
		slept = append(slept, duration)
		return nil
	}}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/events?stream=5&interval=2ms", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got, want := response.Body.String(), "chunk 1/5\nchunk 2/5\nchunk 3/5\nchunk 4/5\nchunk 5/5\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
	if response.flushes != 5 {
		t.Fatalf("flushes = %d, want 5", response.flushes)
	}
	if len(slept) != 4 {
		t.Fatalf("sleep calls = %v, want four intervals", slept)
	}
	for _, duration := range slept {
		if duration != 2*time.Millisecond {
			t.Fatalf("sleep duration = %s, want 2ms", duration)
		}
	}
}

func TestStreamUsesDefaultInterval(t *testing.T) {
	var slept []time.Duration
	response := &flushRecorder{ResponseRecorder: httptest.NewRecorder()}
	New(Options{Sleep: func(_ context.Context, duration time.Duration) error {
		slept = append(slept, duration)
		return nil
	}}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/events?stream=2", nil))

	if response.flushes != 2 {
		t.Fatalf("flushes = %d, want 2", response.flushes)
	}
	if len(slept) != 1 || slept[0] != defaultTick {
		t.Fatalf("sleep calls = %v, want [%s]", slept, defaultTick)
	}
}

func TestSilentStreamGap(t *testing.T) {
	var slept []time.Duration
	response := &flushRecorder{ResponseRecorder: httptest.NewRecorder()}
	New(Options{Sleep: func(_ context.Context, duration time.Duration) error {
		slept = append(slept, duration)
		return nil
	}}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/events?stream=2&interval=40s", nil))

	if response.flushes != 2 {
		t.Fatalf("flushes = %d, want 2", response.flushes)
	}
	if len(slept) != 1 || slept[0] != 40*time.Second {
		t.Fatalf("sleep calls = %v, want [40s]", slept)
	}
}

func TestInvalidParameters(t *testing.T) {
	for _, test := range []struct {
		name  string
		query string
	}{
		{name: "delay malformed", query: "delay=nope"},
		{name: "delay negative", query: "delay=-1ms"},
		{name: "delay too long", query: "delay=60.001s"},
		{name: "fail malformed", query: "fail=abc"},
		{name: "fail below range", query: "fail=-1"},
		{name: "fail above range", query: "fail=101"},
		{name: "status malformed", query: "status=abc"},
		{name: "status below range", query: "status=99"},
		{name: "status informational", query: "status=103"},
		{name: "status switching protocols", query: "status=101"},
		{name: "status above range", query: "status=600"},
		{name: "stream malformed", query: "stream=abc"},
		{name: "stream below range", query: "stream=0"},
		{name: "stream above range", query: "stream=1001"},
		{name: "interval malformed", query: "interval=abc"},
		{name: "interval negative", query: "interval=-1ms"},
		{name: "interval too long", query: "interval=61s"},
		{name: "duplicate parameter", query: "fail=0&fail=100"},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			New(Options{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/orders?"+test.query, nil))
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
			param := strings.SplitN(test.query, "=", 2)[0]
			if !strings.Contains(response.Body.String(), param) {
				t.Fatalf("body %q does not name %q", response.Body.String(), param)
			}
		})
	}
}

func TestHealthzIgnoresFaultParameters(t *testing.T) {
	response := httptest.NewRecorder()
	New(Options{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz?fail=100&delay=bad&stream=0", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if response.Body.Len() != 0 {
		t.Fatalf("body = %q, want empty", response.Body.String())
	}
}

func assertBadParameter(t *testing.T, response *httptest.ResponseRecorder, parameter, detail string) {
	t.Helper()
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if !strings.Contains(response.Body.String(), parameter) || !strings.Contains(response.Body.String(), detail) {
		t.Fatalf("body = %q, want parameter %q and detail %q", response.Body.String(), parameter, detail)
	}
}

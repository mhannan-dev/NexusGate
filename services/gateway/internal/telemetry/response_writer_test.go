package telemetry

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type controlledWriter struct {
	*httptest.ResponseRecorder
	deadline time.Time
	flushErr error
}

func (w *controlledWriter) SetReadDeadline(deadline time.Time) error {
	w.deadline = deadline
	return nil
}
func (w *controlledWriter) FlushError() error { w.Flush(); return w.flushErr }

func TestResponseControllerUnwrapAndFlushing(t *testing.T) {
	wantErr := errors.New("flush failed")
	underlying := &controlledWriter{ResponseRecorder: httptest.NewRecorder(), flushErr: wantErr}
	w := &responseWriter{ResponseWriter: underlying}
	if w.Unwrap() != underlying {
		t.Fatal("Unwrap did not return underlying writer")
	}
	controller := http.NewResponseController(w)
	deadline := time.Now().Add(time.Second)
	if err := controller.SetReadDeadline(deadline); err != nil || underlying.deadline != deadline {
		t.Fatalf("read deadline did not unwrap: %v", err)
	}
	if err := controller.Flush(); !errors.Is(err, wantErr) {
		t.Fatalf("flush error: %v", err)
	}
	if !underlying.Flushed || w.status != http.StatusOK {
		t.Fatal("Flush did not flush or record implicit 200")
	}
	underlying.flushErr = nil
	w.Flush()
}

var _ http.Flusher = (*responseWriter)(nil)

func TestResponseWriterStatusAndContentSniffing(t *testing.T) {
	for _, tc := range []struct {
		name  string
		write func(*responseWriter)
		want  int
	}{
		{"implicit status", func(w *responseWriter) { _, _ = w.Write([]byte("<html>test</html>")) }, 200},
		{"first final status wins", func(w *responseWriter) { w.WriteHeader(201); w.WriteHeader(500) }, 201},
		{"informational then final", func(w *responseWriter) { w.WriteHeader(103); w.WriteHeader(202) }, 202},
		{"protocol switch", func(w *responseWriter) { w.WriteHeader(101) }, 101},
	} {
		t.Run(tc.name, func(t *testing.T) {
			underlying := httptest.NewRecorder()
			w := &responseWriter{ResponseWriter: underlying}
			tc.write(w)
			if w.status != tc.want {
				t.Fatalf("status %d, want %d", w.status, tc.want)
			}
			if tc.name == "implicit status" && underlying.Header().Get("Content-Type") != "text/html; charset=utf-8" {
				t.Fatalf("content sniffing lost: %s", underlying.Header().Get("Content-Type"))
			}
		})
	}
}

func TestMethodAndStatusNormalization(t *testing.T) {
	for _, method := range []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"} {
		if normalizeMethod(method) != method {
			t.Errorf("normalized standard method %s", method)
		}
	}
	for _, method := range []string{"FOO", "CONNECT", "TRACE", "get", ""} {
		if normalizeMethod(method) != "OTHER" {
			t.Errorf("unbounded method: %s", method)
		}
	}
	for status, want := range map[int]string{0: "2xx", 101: "1xx", 200: "2xx", 302: "3xx", 404: "4xx", 502: "5xx", 799: "5xx"} {
		if got := statusClass(status, false); got != want {
			t.Errorf("status %d: %s, want %s", status, got, want)
		}
	}
	// A client that left before anything was written is not a success; a written status wins.
	if got := statusClass(0, true); got != "4xx" {
		t.Errorf("client gone before a response: %s, want 4xx", got)
	}
	if got := statusClass(200, true); got != "2xx" {
		t.Errorf("client gone after a 200: %s, want 2xx", got)
	}
	m := New()
	m.UpstreamError(nil, "arbitrary error text")
	if len(samples(t, m, "nexusgate_upstream_errors_total")) != 0 {
		t.Fatal("unknown error kind created a series")
	}
}

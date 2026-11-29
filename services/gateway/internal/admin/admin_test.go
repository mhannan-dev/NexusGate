package admin

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestHealth(t *testing.T) {
	var ready atomic.Bool
	server := New(&ready, nil)
	for _, state := range []bool{false, true, false} {
		ready.Store(state)
		for _, path := range []string{"/health/live", "/health/ready"} {
			r := httptest.NewRecorder()
			server.Handler.ServeHTTP(r, httptest.NewRequest(http.MethodGet, path, nil))
			want := http.StatusOK
			if path == "/health/ready" && !state {
				want = http.StatusServiceUnavailable
			}
			if r.Code != want {
				t.Fatalf("%s ready=%v: %d, want %d", path, state, r.Code, want)
			}
		}
	}
}

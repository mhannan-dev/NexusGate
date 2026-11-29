// Package handler implements the fault-api HTTP behavior.
package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
)

const (
	maxDelay    = 60 * time.Second
	defaultTick = 100 * time.Millisecond
)

// Options configures the handler's injectable dependencies.
type Options struct {
	// Sleep waits for a fault delay or stream interval.
	Sleep func(context.Context, time.Duration) error
	// IntN selects a value in [0, n) for probabilistic failures.
	IntN func(int) int
}

type requestFaults struct {
	delay    time.Duration
	fail     *int
	status   *int
	stream   *int
	interval time.Duration
}

type echoResponse struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Query  string `json:"query"`
}

type handler struct {
	sleep func(context.Context, time.Duration) error
	intN  func(int) int
}

// New creates an HTTP handler with the supplied dependencies or production defaults.
func New(options Options) http.Handler {
	sleep := options.Sleep
	if sleep == nil {
		sleep = sleepContext
	}
	intN := options.IntN
	if intN == nil {
		intN = rand.IntN
	}

	return handler{sleep: sleep, intN: intN}
}

func (h handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/healthz" && r.Method == http.MethodGet {
		w.WriteHeader(http.StatusOK)
		return
	}

	faults, err := parseFaults(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if faults.delay > 0 {
		if err := h.sleep(r.Context(), faults.delay); err != nil {
			return
		}
	}

	status := http.StatusOK
	failed := false
	if faults.fail != nil {
		switch *faults.fail {
		case 100:
			status, failed = http.StatusInternalServerError, true
		case 0:
		default:
			if h.intN(100) < *faults.fail {
				status, failed = http.StatusInternalServerError, true
			}
		}
	}
	if faults.status != nil {
		status = *faults.status
		failed = false
	}

	if faults.stream != nil {
		h.stream(w, r, status, *faults.stream, faults.interval)
		return
	}
	if failed {
		http.Error(w, "injected failure", status)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(echoResponse{
		Method: r.Method,
		Path:   r.URL.Path,
		Query:  r.URL.RawQuery,
	})
}

func (h handler) stream(w http.ResponseWriter, r *http.Request, status, count int, interval time.Duration) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming is not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	for chunk := 1; chunk <= count; chunk++ {
		if _, err := fmt.Fprintf(w, "chunk %d/%d\n", chunk, count); err != nil {
			return
		}
		flusher.Flush()
		if chunk < count && interval > 0 {
			if err := h.sleep(r.Context(), interval); err != nil {
				return
			}
		}
	}
}

func parseFaults(r *http.Request) (requestFaults, error) {
	query := r.URL.Query()
	faults := requestFaults{interval: defaultTick}

	if value, ok, err := oneValue(query, "delay"); err != nil {
		return faults, err
	} else if ok {
		duration, err := time.ParseDuration(value)
		if err != nil || duration < 0 || duration > maxDelay {
			return faults, fmt.Errorf("invalid delay: must be a Go duration from 0 to 60s")
		}
		faults.delay = duration
	}

	if value, ok, err := oneValue(query, "fail"); err != nil {
		return faults, err
	} else if ok {
		percentage, err := strconv.Atoi(value)
		if err != nil || percentage < 0 || percentage > 100 {
			return faults, fmt.Errorf("invalid fail: must be an integer from 0 to 100")
		}
		faults.fail = &percentage
	}

	if value, ok, err := oneValue(query, "status"); err != nil {
		return faults, err
	} else if ok {
		status, err := strconv.Atoi(value)
		// 1xx is informational and cannot be the final response, so it is refused.
		if err != nil || status < 200 || status > 599 {
			return faults, fmt.Errorf("invalid status: must be an integer from 200 to 599")
		}
		faults.status = &status
	}

	if value, ok, err := oneValue(query, "stream"); err != nil {
		return faults, err
	} else if ok {
		count, err := strconv.Atoi(value)
		if err != nil || count < 1 || count > 1000 {
			return faults, fmt.Errorf("invalid stream: must be an integer from 1 to 1000")
		}
		faults.stream = &count
	}

	if value, ok, err := oneValue(query, "interval"); err != nil {
		return faults, err
	} else if ok {
		duration, err := time.ParseDuration(value)
		if err != nil || duration < 0 || duration > maxDelay {
			return faults, fmt.Errorf("invalid interval: must be a Go duration from 0 to 60s")
		}
		faults.interval = duration
	}

	return faults, nil
}

func oneValue(query map[string][]string, name string) (string, bool, error) {
	values, ok := query[name]
	if !ok {
		return "", false, nil
	}
	if len(values) != 1 {
		return "", true, fmt.Errorf("invalid %s: must be provided once", name)
	}
	return values[0], true, nil
}

func sleepContext(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

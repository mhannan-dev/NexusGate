package telemetry

import (
	"net/http"
	"time"

	"github.com/mhannan-dev/NexusGate/services/gateway/internal/routing"
)

// RoutedHandler exposes the same immutable route lookup used to forward a request.
type RoutedHandler interface {
	http.Handler
	Route(*http.Request) *routing.Route
}

// Wrap measures the whole request, including streamed bodies and aborted responses.
func (m *Metrics) Wrap(next RoutedHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		route, method := routeID(next.Route(r)), normalizeMethod(r.Method)
		writer := &responseWriter{ResponseWriter: w}
		m.inFlight.Inc()
		defer func() {
			m.inFlight.Dec()
			class := statusClass(writer.status, r.Context().Err() != nil)
			m.requests.WithLabelValues(route, method, class).Inc()
			m.duration.WithLabelValues(route, method, class).Observe(time.Since(started).Seconds())
		}()
		next.ServeHTTP(writer, r)
	})
}

// UpstreamError records only the fixed error kinds and a configured route's ID.
func (m *Metrics) UpstreamError(route *routing.Route, kind string) {
	switch kind {
	case "unreachable", "timeout", "idle":
		m.upstreamErrors.WithLabelValues(routeID(route), kind).Inc()
	}
}

func routeID(route *routing.Route) string {
	if route == nil {
		return "unmatched"
	}
	return route.ID
}

func normalizeMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions:
		return method
	default:
		return "OTHER"
	}
}

// statusClass maps the status the handler wrote to its class. When nothing was written, net/http
// sends 200 for a handler that simply returned; but if the client had already gone, nothing was
// sent at all, so the request counts as a client-side failure (like nginx's 499) rather than a
// success.
func statusClass(status int, clientGone bool) string {
	if status == 0 {
		if clientGone {
			return "4xx"
		}
		status = http.StatusOK
	}
	class := status / 100
	if class < 1 || class > 5 {
		class = 5
	}
	return [...]string{"", "1xx", "2xx", "3xx", "4xx", "5xx"}[class]
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

// Unwrap lets ResponseController reach deadlines, flushing and hijacking on the real writer.
func (w *responseWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *responseWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	// Informational responses do not commit the final status, except a protocol switch.
	if status >= 200 || status == http.StatusSwitchingProtocols {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *responseWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	// Leave the implicit WriteHeader to the real writer so content sniffing still works.
	return w.ResponseWriter.Write(body)
}

func (w *responseWriter) FlushError() error {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *responseWriter) Flush() { _ = w.FlushError() }

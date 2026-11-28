// Package proxy implements the gateway's request handler.
package proxy

import (
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// RoutePrefix is the only path prefix the gateway forwards in this version.
const RoutePrefix = "/proxy/"

// Options configures the handler. Timeouts are fields so tests can use milliseconds.
type Options struct {
	// Upstream is the validated origin (scheme and host) that requests are sent to.
	Upstream *url.URL
	// MaxBodyBytes is the largest request body that is forwarded.
	MaxBodyBytes int64
	// ClientBodyTimeout bounds how long the client may take to send the request body.
	ClientBodyTimeout time.Duration
	// UpstreamDialTimeout bounds connecting to the upstream.
	UpstreamDialTimeout time.Duration
	// UpstreamHeaderTimeout bounds waiting for the upstream's response headers.
	UpstreamHeaderTimeout time.Duration
	// UpstreamIdleTimeout ends a streamed response when the upstream sends no data for this long.
	UpstreamIdleTimeout time.Duration
	// Logger receives operational events. It must never be given request bodies or header values.
	Logger *slog.Logger
}

// DefaultOptions returns the limits from the http-proxy spec.
func DefaultOptions(upstream *url.URL, logger *slog.Logger) Options {
	return Options{
		Upstream:              upstream,
		MaxBodyBytes:          1 << 20, // 1 MiB
		ClientBodyTimeout:     30 * time.Second,
		UpstreamDialTimeout:   5 * time.Second,
		UpstreamHeaderTimeout: 30 * time.Second,
		UpstreamIdleTimeout:   30 * time.Second,
		Logger:                logger,
	}
}

// Handler is the gateway's root handler. It is used directly as the server handler rather than
// through http.ServeMux, because ServeMux redirects paths containing ".." or "//" before a handler
// can reject or forward them.
type Handler struct {
	opts Options
}

// New returns the gateway handler.
func New(opts Options) *Handler {
	return &Handler{opts: opts}
}

// ServeHTTP rejects paths outside the proxy route. Forwarding is added by task 2.1 of the
// add-go-http-proxy-mvp change; until then proxy paths answer 501.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.EscapedPath(), RoutePrefix) {
		http.NotFound(w, r)
		return
	}
	http.Error(w, "proxying is not implemented yet", http.StatusNotImplemented)
}

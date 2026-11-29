// Package proxy implements the gateway's request handler.
package proxy

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/mhannan-dev/NexusGate/services/gateway/internal/routing"
)

// Options configures the handler. Timeouts are fields so tests can use milliseconds.
type Options struct {
	// Routes is the validated route table that chooses each request's upstream.
	Routes *routing.Table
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
	// ObserveUpstreamError receives the configured route and a fixed failure kind.
	ObserveUpstreamError func(*routing.Route, string)
}

// DefaultOptions returns the limits from the http-proxy spec.
func DefaultOptions(routes *routing.Table, logger *slog.Logger) Options {
	return Options{
		Routes:                routes,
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
	opts  Options
	proxy *httputil.ReverseProxy
}

type (
	cancelKey struct{}
	routeKey  struct{}
)

// RouteFromContext returns the route chosen for a request inside the proxy pipeline (Rewrite,
// ModifyResponse and the error handler), or nil. Handlers that wrap this one cannot see that
// context; they use Handler.Route instead.
func RouteFromContext(ctx context.Context) *routing.Route {
	r, _ := ctx.Value(routeKey{}).(*routing.Route)
	return r
}

// New returns the gateway handler.
func New(opts Options) *Handler {
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	h := &Handler{opts: opts}

	transport := &http.Transport{
		// Never route upstream traffic through HTTP_PROXY or similar environment settings.
		Proxy:       nil,
		DialContext: (&net.Dialer{Timeout: opts.UpstreamDialTimeout, KeepAlive: 30 * time.Second}).DialContext,
		// Bounds the wait for response headers only; streamed bodies have no overall deadline.
		ResponseHeaderTimeout: opts.UpstreamHeaderTimeout,
		// Relay bodies exactly as the upstream sends them instead of transparently decompressing.
		DisableCompression:  true,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
	}

	h.proxy = &httputil.ReverseProxy{
		Rewrite:        h.rewrite,
		Transport:      transport,
		FlushInterval:  -1, // flush every chunk to the client as soon as it is copied
		ModifyResponse: h.watchIdleBody,
		ErrorHandler:   h.handleUpstreamError,
		ErrorLog:       slog.NewLogLogger(opts.Logger.Handler(), slog.LevelWarn),
	}
	return h
}

// ServeHTTP rejects dot segments, chooses a route, validates the body, then forwards the request
// to the route's upstream.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	escaped := r.URL.EscapedPath()
	// Dot segments are rejected before matching, so they can never steer a request into a route.
	if hasDotSegment(escaped) {
		http.Error(w, "path must not contain . or .. segments", http.StatusBadRequest)
		return
	}
	route := h.opts.Routes.Match(r.Host, escaped, r.Method)
	if route == nil {
		http.NotFound(w, r)
		return
	}

	if !h.bufferBody(w, r) {
		return
	}

	// A cancelable context without a deadline: the idle-body watcher cancels it when a streamed
	// response goes quiet, and nothing else limits the total duration of a response.
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	ctx = context.WithValue(ctx, cancelKey{}, cancel)
	ctx = context.WithValue(ctx, routeKey{}, route)
	h.proxy.ServeHTTP(w, r.WithContext(ctx))
}

// Route returns the route ServeHTTP chooses for r, or nil when none matches. Wrapping handlers,
// such as metrics, use it to label requests; the lookup does not allocate.
func (h *Handler) Route(r *http.Request) *routing.Route {
	if hasDotSegment(r.URL.EscapedPath()) {
		return nil
	}
	return h.opts.Routes.Match(r.Host, r.URL.EscapedPath(), r.Method)
}

// bufferBody reads the request body into memory, enforcing the size limit and the client read
// deadline, so that the upstream is never contacted for a rejected body. It reports whether the
// request may continue; when it returns false a response has already been written.
func (h *Handler) bufferBody(w http.ResponseWriter, r *http.Request) bool {
	if r.ContentLength > h.opts.MaxBodyBytes {
		http.Error(w, "request body is too large", http.StatusRequestEntityTooLarge)
		return false
	}

	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(h.opts.ClientBodyTimeout))
	// When the client declares a length (already checked against the limit), allocate the whole
	// buffer once instead of letting it grow and copy repeatedly. The extra MinRead bytes let
	// ReadFrom detect the end of the body without one last reallocation.
	var buf bytes.Buffer
	if r.ContentLength > 0 {
		buf.Grow(int(r.ContentLength) + bytes.MinRead)
	}
	_, err := buf.ReadFrom(http.MaxBytesReader(w, r.Body, h.opts.MaxBodyBytes))
	body := buf.Bytes()
	if err != nil {
		// Keep the expired deadline: after the handler returns, the server tries to drain the
		// unread body before replying, and clearing the deadline would make it wait forever for a
		// stalled client instead of sending the error and closing the connection.
		var tooLarge *http.MaxBytesError
		switch {
		case errors.As(err, &tooLarge):
			http.Error(w, "request body is too large", http.StatusRequestEntityTooLarge)
		case errors.Is(err, os.ErrDeadlineExceeded):
			http.Error(w, "timed out reading the request body", http.StatusRequestTimeout)
		default:
			http.Error(w, "could not read the request body", http.StatusBadRequest)
		}
		return false
	}
	_ = rc.SetReadDeadline(time.Time{})

	if len(body) == 0 {
		r.Body = http.NoBody
	} else {
		r.Body = io.NopCloser(bytes.NewReader(body))
	}
	r.ContentLength = int64(len(body))
	r.TransferEncoding = nil
	return true
}

// hasDotSegment reports whether any segment of an escaped path is "." or ".." once decoded,
// including segments hidden behind an encoded slash (%2F).
func hasDotSegment(escapedPath string) bool {
	for segment := range strings.SplitSeq(escapedPath, "/") {
		decoded, err := url.PathUnescape(segment)
		if err != nil {
			return true // malformed escapes are rejected together with dot segments
		}
		for part := range strings.SplitSeq(decoded, "/") {
			if part == "." || part == ".." {
				return true
			}
		}
	}
	return false
}

// rewrite builds the outbound request. The scheme and host always come from the matched route, so
// request data can only ever become a path or query on that route's upstream. With Rewrite,
// ReverseProxy has already removed hop-by-hop headers and inbound Forwarded / X-Forwarded-*.
func (h *Handler) rewrite(pr *httputil.ProxyRequest) {
	route := RouteFromContext(pr.In.Context())
	rest := route.UpstreamPath(pr.In.URL.EscapedPath())
	decoded, err := url.PathUnescape(rest)
	if err != nil {
		decoded = rest // unreachable: ServeHTTP rejects malformed escapes
	}
	pr.Out.URL.Scheme = route.Upstream.Scheme
	pr.Out.URL.Host = route.Upstream.Host
	pr.Out.URL.Path = decoded
	pr.Out.URL.RawPath = rest
	pr.Out.URL.RawQuery = pr.In.URL.RawQuery
	pr.Out.Host = "" // send the upstream's host, not the client's
}

// handleUpstreamError maps transport failures to 502 or 504. It logs the error but never request
// bodies or header values.
func (h *Handler) handleUpstreamError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, context.Canceled) && r.Context().Err() != nil {
		return // the client went away; there is nobody to answer
	}
	status := http.StatusBadGateway
	kind := "unreachable"
	if isTimeout(err) {
		status = http.StatusGatewayTimeout
		kind = "timeout"
	}
	if h.opts.ObserveUpstreamError != nil {
		h.opts.ObserveUpstreamError(RouteFromContext(r.Context()), kind)
	}
	h.opts.Logger.Warn("upstream request failed",
		"method", r.Method, "status", status, "error", err.Error())
	http.Error(w, http.StatusText(status), status)
}

// isTimeout reports whether err means the upstream did not answer in time. Failing to connect is
// reported as unreachable (502), even when the dial itself timed out.
func isTimeout(err error) bool {
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == "dial" {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

// watchIdleBody wraps the upstream response body so that the request is cancelled when the
// upstream sends no data for UpstreamIdleTimeout. Cancelling unblocks the pending read, and
// ReverseProxy then aborts the client response instead of sending a second status.
func (h *Handler) watchIdleBody(resp *http.Response) error {
	cancel, ok := resp.Request.Context().Value(cancelKey{}).(context.CancelFunc)
	if !ok {
		return nil
	}
	body := &idleTimeoutBody{
		body:    resp.Body,
		timeout: h.opts.UpstreamIdleTimeout,
	}
	body.timer = time.AfterFunc(h.opts.UpstreamIdleTimeout, func() {
		body.mu.Lock()
		if body.closed || body.expired {
			body.mu.Unlock()
			return
		}
		body.expired = true
		body.mu.Unlock()
		if resp.Request.Context().Err() == nil && h.opts.ObserveUpstreamError != nil {
			h.opts.ObserveUpstreamError(RouteFromContext(resp.Request.Context()), "idle")
		}
		cancel()
	})
	resp.Body = body
	return nil
}

type idleTimeoutBody struct {
	mu      sync.Mutex
	closed  bool
	expired bool
	body    io.ReadCloser
	timeout time.Duration
	timer   *time.Timer
}

func (b *idleTimeoutBody) Read(p []byte) (int, error) {
	n, err := b.body.Read(p)
	b.mu.Lock()
	defer b.mu.Unlock()
	if err != nil {
		b.closed = true
		b.timer.Stop()
	} else if n > 0 && !b.closed && !b.expired {
		b.timer.Reset(b.timeout)
	}
	return n, err
}

func (b *idleTimeoutBody) Close() error {
	b.mu.Lock()
	b.closed = true
	b.timer.Stop()
	b.mu.Unlock()
	return b.body.Close()
}

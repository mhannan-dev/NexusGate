# Design

## Context

The repository contains planning documents only; there is no application code. `NexusGate.md` now specifies Go for both the data plane and the control plane, with the data plane built on the Go standard library rather than a web framework. The local toolchain is Go 1.27 with golangci-lint v2. See proposal.md for motivation and specs/http-proxy/spec.md for the required behavior.

## Goals / Non-Goals

**Goals:**
- Keep the first gateway small, dependency-free, and covered by integration tests that run in seconds.
- Make every limit and timeout in the spec testable without real 5- or 30-second waits.
- Lay out the module so later routing, policy, and configuration work extends it rather than restructuring it.

**Non-Goals:**
- Dynamic routes, multiple upstreams, authentication, rate limiting, health or metrics endpoints, graceful shutdown tuning, TLS, or containerization.
- Adding or trusting `Forwarded` / `X-Forwarded-*` headers; that belongs with the trusted-proxy policy in a later change.

## Decisions

- **Module layout.** Create a Go module at `services/gateway/` (module path `github.com/nexusgate/nexusgate/services/gateway`, adjustable once the repository is published) with `cmd/gateway/main.go` for wiring and `internal/config` (upstream validation) and `internal/proxy` (handler) packages. Add `go.work` at the repository root listing `./services/gateway`, so the control plane can join the workspace later. Alternative: a single `main` package. Rejected because the config and proxy packages need focused tests and will grow in later changes.

- **Standard library only.** Use `net/http` for serving and `net/http/httputil.ReverseProxy` for forwarding. `ReverseProxy` already removes hop-by-hop headers and `Connection`-listed headers in both directions, uses an `http.Transport` that never follows redirects, and supports immediate flushing. Alternatives: Gin or chi in the data plane, or a hand-written proxy loop. Rejected because a framework adds nothing on a single route, and a hand-written loop would reimplement header and streaming rules the standard library already gets right.

- **Use `ReverseProxy.Rewrite`, not `Director`.** `Rewrite` sets the outbound URL from the validated origin and the remaining path, and clears the outbound `Host` so it matches the upstream. It also strips inbound `Forwarded` and `X-Forwarded-*` headers by default, so client-supplied values are not passed upstream. The gateway does not call `SetXForwarded` in this change. Alternative: `Director`. Rejected because it appends to client-supplied `X-Forwarded-For` and is the legacy hook.

- **Do not route through `http.ServeMux`.** `ServeMux` cleans paths and answers non-canonical paths (for example `..` or `//`) with redirects before the handler sees them, which would contradict the spec's `400` and double-slash scenarios. The server's root handler is the proxy handler itself. It checks for the `/proxy/` prefix on `r.URL.EscapedPath()` and returns `404` for anything else.

- **Path handling.** Take the escaped remaining path after `/proxy`, split it on `/`, and reject with `400` if any segment equals `.` or `..` after percent-decoding that segment alone. The outbound URL keeps the validated scheme and host and uses the remaining path (`Path` plus `RawPath`, so encoding is preserved) and the original `RawQuery`. Because the authority always comes from configuration, a path such as `//evil.example/x` is only a path.

- **Upstream validation.** Parse with `net/url`. Require scheme `http`, an empty `User`, `RawQuery`, and `Fragment`, a path of `""` or `/`, and a port. Parse the host with `netip.ParseAddr` and require `IsLoopback()`. Hostnames are rejected without DNS lookups, so startup never depends on resolver behavior.

- **Request body limit.** If `Content-Length` exceeds 1 MiB, return `413` immediately. Otherwise read the body through `http.MaxBytesReader` (1 MiB) into memory before proxying; a `*http.MaxBytesError` maps to `413`. The buffered bytes become the outbound body with an exact `ContentLength`. Buffering means the upstream is never contacted for an oversized body, including chunked uploads. Alternative: stream the request body. Rejected for this change because a mid-stream overflow could not be turned into a clean `413`.

- **Client timeouts.** Set `http.Server.ReadHeaderTimeout` to 5 s. On a header timeout, Go closes the connection without a response, which the spec reflects. Before reading the body, set a 30 s read deadline with `http.NewResponseController(w).SetReadDeadline`. A deadline error while reading maps to `408`. Then clear the deadline. Leave `ReadTimeout` and `WriteTimeout` at zero so they cannot cut off long streamed responses. Set `IdleTimeout` to 60 s for keep-alive connections.

- **Upstream timeouts.** Configure the proxy's `http.Transport` with `ResponseHeaderTimeout` of 30 s and a dial timeout of 5 s, and set no overall deadline. In particular, do not use `http.Client.Timeout` or a request-context deadline, because either one would end long streams. For the body idle timeout, give each outbound request a cancelable context (`context.WithCancel`, which has no deadline). `ModifyResponse` then wraps `resp.Body` in a reader that resets a 30 s timer on every successful read. When the timer fires, it cancels that context. Cancellation unblocks any in-flight read, and the resulting error makes `ReverseProxy` abort the client response.

- **Error mapping.** A custom `ReverseProxy.ErrorHandler` returns `504` for timeout errors (`net.Error` with `Timeout()`, or `context.DeadlineExceeded`) and `502` for all other transport errors. It logs with `log/slog` and never includes request bodies or header values.

- **Streaming.** Set `ReverseProxy.FlushInterval` to `-1` so each chunk is flushed to the client as soon as it is copied.

- **Testable configuration.** `internal/proxy` exposes a constructor taking an options struct that holds the upstream URL, body limit, header and body timeouts, and the upstream header and idle timeouts. `main` fills it with the spec values and listens on `127.0.0.1:8080`. Tests construct the handler with millisecond timeouts, serve it from `httptest.NewServer` (ephemeral loopback ports), and use `httptest` upstreams that record whether they were called.

## Risks / Trade-offs

- [The request body is buffered, not streamed end to end] → The 1 MiB cap bounds memory per request; end-to-end streaming can come with a later change that needs larger uploads.
- [Streams quiet for 30 s are terminated] → This is acceptable for HTTP APIs, but long-lived AI or server-sent event streams will need per-route idle timeouts or heartbeats. Revisit this in the AI gateway change.
- [There is no concurrency cap] → A local flood can exhaust file descriptors. Concurrency limits are planned with the rate-limiting work, and the loopback-only bind limits exposure until then.
- [Header-timeout connections close without a `408`] → This is standard Go behavior and the spec states it. Slow-body clients still receive `408`.
- [`ReverseProxy` behavior changes across Go releases] → Integration tests cover hop-by-hop stripping, redirects, and forwarding headers, so a toolchain change that breaks the spec fails CI.

## Migration Plan

There is no deployed service or data. Delete `openspec/changes/add-rust-http-proxy-mvp/` once this change is approved, so that only one change adds `http-proxy`. Rollback before release means removing `services/gateway/` and `go.work`.

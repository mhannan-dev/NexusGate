# Design

## Context

See proposal.md for motivation and specs/gateway-observability/spec.md for behavior. The gateway has a traffic listener and a `ReverseProxy` handler with an error handler that already distinguishes `502` and `504`, and an idle-body watcher. The owner chose `prometheus/client_golang` over hand-written exposition.

## Goals / Non-Goals

**Goals:**
- Health endpoints Compose and Kubernetes can probe, and metrics good enough for v0.2.0 benchmarks.
- Bounded label cardinality from day one.

**Non-Goals:**
- Tracing and OpenTelemetry (v0.7.0), upstream health checks (v0.6.0), authentication on the admin listener (loopback by default; protected in a later change before it is exposed).

## Decisions

- **Separate admin listener.** A second `http.Server` on `NEXUSGATE_ADMIN_ADDR` (default `127.0.0.1:9901`) with an `http.ServeMux` for `/health/live`, `/health/ready` and `/metrics`. Path cleaning by `ServeMux` is acceptable here because these are fixed paths. Alternative: reserved paths on the traffic listener. Rejected because they would shadow routes and expose metrics wherever traffic is exposed. In Compose the admin port stays unpublished; Prometheus reaches it over the Compose network.

- **Readiness state.** An `atomic.Bool` set to true after the route table loads and the traffic listener's `net.Listener` exists, and set to false at the start of shutdown, before `Server.Shutdown` drains connections. `/health/live` never checks it.

- **Metrics library and registry.** `prometheus/client_golang` with a dedicated `prometheus.Registry` (not the global default) containing the gateway's metrics plus the Go runtime and process collectors. A dedicated registry keeps tests isolated and avoids metrics from other packages.

- **Metrics.**
  - `nexusgate_requests_total` counter: `route`, `method`, `status_class`.
  - `nexusgate_request_duration_seconds` histogram: `route`, `method`, `status_class`; buckets from 1 ms to 10 s (0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10).
  - `nexusgate_requests_in_flight` gauge.
  - `nexusgate_upstream_errors_total` counter: `route`, `kind` (`unreachable`, `timeout`, `idle`).
  Duration covers the whole request including streaming the response. Alternative: time to first byte. Deferred; it can be added as a separate histogram if benchmarks need it.

- **Instrumentation point.** A wrapper around the proxy handler records method and route (from the request context, `unmatched` when routing found none) and a status-capturing `ResponseWriter` that still implements `http.Flusher` and `http.ResponseController` unwrapping, so streaming keeps working. The error handler and idle-body watcher increment the upstream-error counter with their kind.

- **Label normalization.** Methods outside GET, HEAD, POST, PUT, PATCH, DELETE and OPTIONS become `OTHER`; status codes become `1xx`–`5xx`. No path, host, query or header value is ever a label.

## Risks / Trade-offs

- [First dependency in the data plane] → One widely used library, pinned in `go.mod` and scanned by govulncheck in CI.
- [Wrapping `ResponseWriter` can break flushing] → The wrapper implements `Unwrap()` so `http.ResponseController` reaches the real writer; the existing streaming tests must still pass.
- [Admin listener without authentication] → Loopback by default and unpublished in Compose; authentication is required before it is ever exposed.

## Migration Plan

Additive. The new environment variable has a safe default.

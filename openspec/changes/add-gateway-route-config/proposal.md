# Proposal

## Why

The v0.1.0 gateway forwards one prefix (`/proxy/`) to one upstream named in an environment variable. A real gateway routes many paths and hosts to different services, and v0.2.0 must run in Docker, where upstreams are reached by container name (`orders:9001`) rather than a loopback IP. This change replaces the single upstream with a route table loaded from a JSON file.

## What Changes

- **BREAKING:** `NEXUSGATE_UPSTREAM_URL` and the fixed `/proxy/` prefix are replaced by a JSON route file named in `NEXUSGATE_CONFIG`. A one-route file reproduces v0.1.0 behavior.
- Routes match by host (optional), path prefix on a segment boundary, and methods (optional). The longest matching prefix wins, then the higher priority.
- Each route has one upstream and an optional `strip_prefix`. Load balancing across several upstreams stays in v0.6.0.
- Ambiguous routes (same host, prefix and priority with overlapping methods) are rejected at startup.
- Upstreams come only from the operator's file, so hostnames and private addresses are allowed there; request data still never chooses the destination.
- The listen address becomes configurable (`NEXUSGATE_LISTEN_ADDR`, default `127.0.0.1:8080`), so the gateway can listen on `0.0.0.0` inside a container.
- All existing request rules stay: header stripping, body limit, timeouts, streaming, redirects and dot-segment rejection.

## Capabilities

### New Capabilities

- `gateway-routing`: Loading, validating and matching the route table, and choosing each request's upstream.

### Modified Capabilities

- `http-proxy`: The single-upstream, `/proxy/`-only and loopback-only requirements are replaced by routing and a configurable listener; dot-segment rejection now applies to every request path.

## Impact

- `services/gateway`: new `internal/routing` package, configuration loading, `cmd/gateway` wiring, tests and README.
- Anyone running v0.1.0 must create a route file; the README shows the one-route equivalent.
- No new dependencies (JSON uses the standard library).

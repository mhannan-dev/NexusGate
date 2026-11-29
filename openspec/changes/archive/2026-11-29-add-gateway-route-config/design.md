# Design

## Context

See proposal.md for motivation and the two spec deltas for behavior. The v0.1.0 gateway (`services/gateway`) has `internal/config` (validates one upstream URL), `internal/proxy` (path rules, body limit, `ReverseProxy` with `Rewrite`, timeouts) and `cmd/gateway`. The owner chose JSON for the route file because the management-api will publish JSON configuration snapshots over NATS in v0.4.0, so the same schema can carry over.

## Goals / Non-Goals

**Goals:**
- Route by host, path prefix and method from a validated file, with no change to v0.1.0's request-handling rules.
- Keep the route table immutable after load, so a later change can swap a new table atomically.

**Non-Goals:**
- Several upstreams per route, health checks or load balancing (v0.6.0).
- Reloading the file while running (v0.4.0 delivers configuration over NATS instead).
- Per-route timeouts or body limits (the global limits from v0.1.0 apply to every route).

## Decisions

- **File format.** One JSON object: `{"routes": [ ... ]}`. Each route: `id` (string, required, unique), `host` (string, optional, compared case-insensitively without the port), `path_prefix` (required, starts with `/`, no trailing slash except `/` itself), `methods` (optional list of upper-case method names), `priority` (integer, default 0), `strip_prefix` (bool, default false), `upstream` (required URL). Decoded with `json.Decoder.DisallowUnknownFields` so a misspelled field fails loudly. Alternative: YAML. Rejected by the owner in favor of JSON.

- **Upstream validation.** Parse with `net/url`; require `http`, a host and a port, and reject user information, a path other than empty or `/`, a query and a fragment. Hostnames and private IPs are allowed because only the operator writes this file; requests still cannot choose the destination. SSRF rules for upstreams registered through the management-api come with v0.3.0. Alternative: keep v0.1.0's numeric-loopback rule. Rejected because container names would be impossible.

- **Matching.** Build an immutable `routing.Table` at startup: routes grouped by host (an empty host means any host), each group sorted by prefix length descending, then priority descending. A lookup tries the request's host group, then the any-host group, and returns the first route whose prefix matches on a segment boundary (`path == prefix` or `strings.HasPrefix(path, prefix+"/")`, with `/` matching everything) and whose methods allow the request. Matching uses the escaped path, after the dot-segment check. Alternative: a radix tree. Rejected for now: route counts in v0.2.0 are small, and a sorted slice is easy to verify; the `Table` interface allows a tree later.

- **Ambiguity check.** At load, any two routes with equal host, equal prefix and equal priority whose method sets overlap (an empty set overlaps everything) fail validation with both ids in the error.

- **Path rewriting.** With `strip_prefix`, the upstream path is the escaped path minus the prefix, or `/` when nothing remains; otherwise the path is unchanged. `Path` and `RawPath` are both set so encoding is preserved, as in v0.1.0. The chosen route is carried to `Rewrite` through the request context.

- **Proxy wiring.** One `httputil.ReverseProxy` and one `http.Transport` serve all routes; `Rewrite` reads the route from the context and sets the scheme and host from that route's upstream. A shared transport keeps one connection pool keyed by host. The existing body limit, timeouts, error mapping and idle-body watcher are unchanged.

- **Listener.** `NEXUSGATE_LISTEN_ADDR` (default `127.0.0.1:8080`) is validated with `net.SplitHostPort`. The default stays loopback; Compose publishes the container port only on the host's `127.0.0.1`.

## Risks / Trade-offs

- [The gateway can now be pointed at any host] → Only the operator's file decides upstreams, and the default listener is still loopback. The management-api's SSRF checks (v0.3.0) apply before configuration from tenants reaches gateways.
- [Breaking change for v0.1.0 users] → The README shows the one-route file that reproduces v0.1.0, and the error for a missing `NEXUSGATE_CONFIG` points to it.
- [Linear lookup] → Fine for tens of routes; a benchmark guards the hot path, and the `Table` type can switch to a tree without changing callers.

## Migration Plan

Release as v0.2.0. Remove `NEXUSGATE_UPSTREAM_URL` support in the same release. Roll back by deploying v0.1.0 with its environment variable.

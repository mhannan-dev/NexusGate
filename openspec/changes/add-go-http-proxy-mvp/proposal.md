# Proposal

## Why

NexusGate needs a working data-plane foundation before its control plane, dashboard, and distributed services can be built. The project stack has moved from Rust to Go for the gateway (see `NexusGate.md`), so the first proxy slice must be re-planned in Go. A small local HTTP proxy proves the core request-forwarding path while staying testable on a developer machine.

This change supersedes `add-rust-http-proxy-mvp`, which plans the same capability in Rust and should be removed rather than implemented.

## What Changes

- Add a Go gateway service that forwards requests from one local proxy route (`/proxy/`) to one upstream configured at startup.
- Restrict the upstream to a numeric loopback HTTP origin; never let request data select or change the destination.
- Preserve request method, remaining path, query, body, and end-to-end headers; relay upstream status, end-to-end headers, and a streamed body.
- Remove hop-by-hop headers in both directions and relay upstream redirects without following them.
- Reject malformed proxy paths (missing trailing slash, dot segments) before contacting the upstream.
- Enforce a 1 MiB request-body limit (`413`), client read timeouts (`408`), an upstream response-header deadline (`504`), an upstream body idle timeout, and map unreachable upstreams to `502`.
- Bind the listener to `127.0.0.1:8080` only.
- Add integration tests that run against a local test upstream on ephemeral ports.

## Capabilities

### New Capabilities

- `http-proxy`: Forward requests through a single locally configured route to a single loopback upstream, with bounded size, timeouts, and safe header handling.

### Modified Capabilities

None.

## Impact

- Adds the gateway service as a Go module under `services/gateway/` and a `go.work` workspace file at the repository root.
- Uses only the Go standard library for serving and proxying; no third-party runtime dependencies.
- Adds integration tests and a service README. No control plane, database, Redis, NATS, dashboard, AI, health, metrics, or deployment components are included.
- `add-rust-http-proxy-mvp` becomes obsolete; both changes add `http-proxy`, so only one of them may be archived.

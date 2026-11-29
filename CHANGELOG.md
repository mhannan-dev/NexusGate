# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Removed

- **Breaking.** Gateway: `NEXUSGATE_UPSTREAM_URL` is replaced by `NEXUSGATE_CONFIG`, the path of a JSON route file. A one-route file reproduces v0.1.0 (see `services/gateway/README.md`); the only difference is that `/proxy` without a trailing slash now reaches the upstream as `/` instead of returning `404`.

### Security

- Require Go 1.27.4, fixing GO-2026-6859 (HTTP/1 server crash through a `MaxBytesReader` race, reachable from the gateway's body limit) and GO-2026-6809 (compromised intermediate certificates).
- Upgrade `quic-go` to v0.59.1 in the control plane (GO-2026-5676).
- Control plane: at most one argon2id password check per CPU runs at once, so a login burst cannot exhaust memory; excess logins get `503 busy` with `Retry-After`.
- Control plane: `NEXUSGATE_CP_ADDR` must be a loopback address.
- CI: `govulncheck` scans both Go modules on every push, including test-only dependencies; Dependabot proposes weekly dependency updates.

### Added

- Gateway: routing by host, path prefix (segment boundary) and method from a JSON route file, with priority, `strip_prefix`, strict validation (unknown fields, ambiguous routes and invalid upstreams stop startup) and allocation-free lookup. Upstreams may be host names such as container names.
- Gateway: `NEXUSGATE_LISTEN_ADDR` sets the listener address (default `127.0.0.1:8080`).
- Gateway: separate admin listener (`NEXUSGATE_ADMIN_ADDR`, default `127.0.0.1:9901`) with `/health/live`, `/health/ready` (false while shutting down) and Prometheus `/metrics`: `nexusgate_requests_total`, `nexusgate_request_duration_seconds`, `nexusgate_requests_in_flight` and `nexusgate_upstream_errors_total`, labelled only by route id, normalized method, status class and error kind. Uses `prometheus/client_golang`, the gateway's first third-party dependency.
- Dashboard: sign-in with the management API (`POST /api/v1/auth/login`, `GET /api/v1/auth/me`) through the Vite proxy; the token stays in memory, dashboard routes require a session, and the mock preview remains available.
- Control plane: PostgreSQL integration test for migration, seeding and login (testcontainers-go, build tag `integration`), run in CI.
- `control-plane-auth` spec, from the archived `add-control-plane-password-login` change.

### Changed

- **Breaking (development paths).** The control plane is renamed to the management API: `services/control-plane/` is now `services/management-api/`, with Go module `github.com/mhannan-dev/NexusGate/services/management-api` and command `cmd/management-api`. API endpoints, environment variables (`NEXUSGATE_CP_ADDR` and the others), the JWT issuer and the database schema are unchanged.
- Management API: authentication policy (`internal/auth.Service`) is separated from Gin HTTP handling (`internal/httpapi`); behavior is unchanged.
- Gateway: request bodies with a declared length are read into a buffer sized once, cutting memory per 512 KiB request by about 45%.
- `NexusGate.md`: glossary, consumers in the data model, history-preserving data rules, missing management endpoints, and the design decisions to settle before v0.3–v1.x.

## [0.1.0] - 2026-11-28

The first release: a loopback-only HTTP reverse proxy, a password login API for the control plane, and a dashboard UI prototype.

### Added

**Gateway** (`services/gateway`, Go standard library only)

- Forwards requests under `/proxy/` to one upstream set in `NEXUSGATE_UPSTREAM_URL`, preserving method, encoded path, query, body and end-to-end headers. The destination always comes from configuration.
- Accepts only a numeric loopback HTTP upstream with an explicit port, and listens only on `127.0.0.1:8080`.
- Rejects paths outside `/proxy/` (`404`) and `.` or `..` segments, including percent-encoded ones (`400`), without contacting the upstream.
- Limits request bodies to 1 MiB (`413`, also for chunked bodies) and slow clients (5 s for headers, 30 s for the body, `408`).
- Returns `502` when the upstream is unreachable and `504` when it does not send headers within 30 s; cuts off a streamed response that is silent for 30 s.
- Removes hop-by-hop and `Connection`-listed headers in both directions, does not pass `Forwarded` or `X-Forwarded-*` upstream, relays redirects without following them, and streams responses chunk by chunk.

**Control plane** (`services/control-plane`)

- `users` table (goose migration) with case-insensitive unique email and argon2id password hashes.
- `POST /api/v1/auth/login` returning a 15-minute HS256 access token, and `GET /api/v1/auth/me`.
- `migrate`, `seed` and `serve` commands. The seeder has no default password; it generates one and prints it once when none is configured.

**Dashboard** (`apps/dashboard`)

- UI prototype with mock data: overview charts, routes, services, API keys, policies, configuration publishing, audit log, account settings, toast notifications, and light and dark themes.

**Project**

- Specification and roadmap (`NexusGate.md`), Apache-2.0 license, README and changelog.
- Go workspace (`go.work`), `compose.yml` with PostgreSQL bound to `127.0.0.1` (port configurable per Compose project), and `.env.example`.
- OpenSpec project rules, the `http-proxy` spec, and changes for control-plane login and the GateMart demo.
- CI: OpenSpec validation; gofmt, vet, golangci-lint and race tests for both Go services; sqlc drift check; dashboard build.
- `AGENTS.md` and task briefs for coding agents, including rules for running several agents in parallel.

### Security

- Login returns the same `401` for an unknown email and a wrong password, with equal response time.
- Tokens accept only HS256 with the expected issuer, audience and expiry, so `alg: none` tokens are rejected.
- The control plane refuses a JWT signing secret shorter than 32 bytes or with fewer than 10 distinct characters.
- Configuration errors never echo a password from the upstream URL or the signing secret.

[Unreleased]: https://github.com/mhannan-dev/NexusGate/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/mhannan-dev/NexusGate/releases/tag/v0.1.0

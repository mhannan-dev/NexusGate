# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Project specification and release roadmap (`NexusGate.md`).
- OpenSpec change `add-go-http-proxy-mvp`, planning the v0.1.0 loopback-only HTTP proxy.
- Apache-2.0 license, README, and CI workflow.
- Repository layout from `NexusGate.md`: Go workspace (`go.work`) with gateway and control-plane modules, AI service project file, and placeholder directories.
- Dashboard UI prototype (`apps/dashboard`) with mock data: overview charts, routes, services, API keys, policies, configuration publishing, audit log, account settings, toast notifications, and light and dark themes.
- Control plane: `users` table, argon2id password hashing, `POST /api/v1/auth/login`, `GET /api/v1/auth/me`, and `migrate`, `seed` and `serve` commands.
- `compose.yml` with PostgreSQL bound to 127.0.0.1 (host port 55432, configurable per Compose project), and `.env.example`.
- AGENTS.md rules for running several agents in parallel: one git worktree, Compose project and port set per agent.
- OpenSpec project rules in `openspec/config.yaml`, and changes `add-control-plane-password-login` and `add-gatemart-demo`.
- CI jobs for the control plane (gofmt, sqlc diff, vet, golangci-lint, race tests) and the dashboard build.

### Changed

- Stack rule: the NexusGate core has no PHP dependencies; demo applications in `examples/` may use any stack. Planned demos are GateMart (Laravel marketplace) and fault-api.
- `examples/` is excluded from GitHub language statistics, and sqlc output is marked as generated.

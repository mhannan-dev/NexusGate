# Proposal

## Why

The dashboard needs authenticated administrators before any management feature (routes, keys, configuration) can be built safely. The roadmap placed the control plane at v0.3.0; password login was built ahead of that milestone so the dashboard's sign-in screen has a real API to target. This change records that work and the remaining verification.

## What Changes

- Add the `users` table (goose migration) with case-insensitive unique email, nullable password hash for future single sign-on users, and an active or disabled status.
- Add sqlc-generated queries for looking up users and recording the last login.
- Add `POST /api/v1/auth/login`, which verifies an argon2id password hash and returns a short-lived HS256 JWT access token.
- Add `GET /api/v1/auth/me`, which returns the signed-in user for a valid bearer token.
- Add `GET /health/live`.
- Add `control-plane migrate`, `control-plane seed` and `control-plane serve` commands. The seeder creates an admin user and never contains a default password.
- Add a PostgreSQL service to `compose.yml` and settings to `.env.example`.

## Capabilities

### New Capabilities

- `control-plane-auth`: Password login for dashboard administrators, bearer-token verification, and admin user seeding.

### Modified Capabilities

None.

## Impact

- Adds the control-plane service code under `services/control-plane/` and its dependencies (Gin, pgx, goose, golang-jwt, golang.org/x/crypto, google/uuid).
- Adds `compose.yml` (PostgreSQL 17 bound to 127.0.0.1) and `.env.example` at the repository root.
- The dashboard is not yet connected to this API; that is a later change.
- Out of scope: login rate limiting, refresh tokens, server-side logout, organizations and roles.

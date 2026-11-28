# Design

## Context

See proposal.md for motivation and specs/control-plane-auth/spec.md for behavior. NexusGate.md calls for a standards-based identity provider eventually; this change adds local password login first so the dashboard can authenticate before an identity provider is integrated. The `users` table keeps a nullable `password_hash` and an `identity_subject` column for that later step.

## Goals / Non-Goals

**Goals:**
- A small, testable login path that follows OWASP guidance for password storage and token handling.
- Handlers testable without PostgreSQL.

**Non-Goals:**
- Organizations, memberships and roles; login rate limiting; refresh tokens; token revocation; identity-provider login.

## Decisions

- **argon2id with the OWASP minimum parameters (m=19 MiB, t=2, p=1), encoded in PHC format.** The encoding stores the parameters with each hash, so they can be raised later without breaking existing hashes. Alternative: bcrypt. Rejected because argon2id is OWASP's first recommendation and has no 72-byte input limit.
- **Constant-time behavior for unknown users.** An unknown email is checked against a precomputed dummy hash before returning the same `401`. Alternative: return early. Rejected because the response-time difference reveals which emails exist.
- **Short-lived HS256 JWT access tokens (15 minutes by default, 1 minute to 24 hours allowed).** Verification pins the algorithm to HS256 and requires issuer, audience and expiry. Alternative: opaque session tokens in PostgreSQL. Rejected for now because the dashboard needs only a stateless check; server-side revocation is listed as follow-up work. The secret must be at least 32 bytes and contain at least 10 distinct characters, which rejects placeholders such as `AAAA...` that pass a length check alone.
- **sqlc for queries and goose for migrations, embedded in the binary.** One binary runs `migrate`, `seed` and `serve`, so deployments need no extra files. Alternative: an ORM such as GORM. Rejected because NexusGate.md chooses explicit SQL.
- **`UserStore` interface in the auth package.** Handlers depend on the three queries they use, which lets tests use an in-memory store. Alternative: tests against PostgreSQL only. Rejected for unit tests; a PostgreSQL integration test remains a task.
- **Bounded password checks.** Each argon2id check allocates 19 MiB, so concurrent checks are limited to one per CPU (at least two); a login that waits more than 5 s for a slot gets `503 busy` with `Retry-After`. Unknown emails take a slot too, so timing stays equal. Alternative: a global request rate limit. Rejected as the only guard because it bounds requests, not memory.
- **Loopback-only listener.** `NEXUSGATE_CP_ADDR` must be a numeric loopback address until authentication rate limits and TLS exist. Alternative: warn but allow any address. Rejected because a single misconfiguration would expose the login API.
- **Standard error body** `{"error": {"code", "message"}}` for every failure, including unknown routes.
- **Seeder with no default password.** It reads the password from the environment or generates one and prints it once. Alternative: a fixed development password. Rejected because fixed passwords end up in real environments.

## Risks / Trade-offs

- [No login rate limiting] → Brute-force attempts are limited only by argon2id cost. Rate limiting is planned with the gateway's Redis work, and the listener binds to 127.0.0.1 by default.
- [Stateless tokens cannot be revoked before expiry] → Keep the default lifetime short (15 minutes); add revocation or refresh tokens in a later change.
- [Built ahead of the roadmap] → The gateway v0.1 change is unaffected; the control plane's other features stay in v0.3.0.

## Migration Plan

`control-plane migrate` creates the `users` table; `goose down` drops it. There is no existing data.

# Tasks

## 1. Database and Model

- [x] 1.1 Add the goose migration for the `users` table with a case-insensitive unique email index. Verify that `sqlc generate` parses the schema without errors.
- [x] 1.2 Add sqlc queries and generate `internal/store`. Verify that `go build ./...` succeeds and that API responses use `UserResponse`, which has no password field.

## 2. Authentication

- [x] 2.1 Implement argon2id hashing and verification. Verify with unit tests for correct and wrong passwords, unique salts and malformed hashes.
- [x] 2.2 Implement HS256 token issuing and verification. Verify with unit tests for expiry, wrong secret, wrong audience and `alg: none`.
- [x] 2.3 Implement the login, `me` and auth-middleware handlers with the standard error body. Verify with `httptest` tests covering every scenario in the spec.

## 3. Commands and Configuration

- [x] 3.1 Add `migrate`, `seed` and `serve` commands with environment configuration. Verify that missing or invalid settings produce clear errors and a non-zero exit code.
- [x] 3.2 Add `compose.yml` (PostgreSQL bound to 127.0.0.1), `.env.example` and `services/control-plane/README.md`. Verify that each documented command matches the implementation.

## 4. Verification

- [x] 4.1 Run `migrate`, `seed` and `serve` against PostgreSQL from `compose.yml`, then log in and call `/api/v1/auth/me` with `curl`. Verify that the responses match the README examples.
- [x] 4.2 Add an integration test that runs the migration and the login flow against PostgreSQL (testcontainers-go). Verify that `go test -race ./...` passes with Docker running.
- [x] 4.3 Add a control-plane CI job running gofmt, go vet, golangci-lint and `go test -race`. Verify that it passes on GitHub Actions.

## Workflow follow-up

- Connect the dashboard login page to this API in a later change.
- Archive this change after 4.1 and 4.2 pass.

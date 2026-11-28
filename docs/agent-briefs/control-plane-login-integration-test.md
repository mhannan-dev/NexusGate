# Brief: Control-plane login integration test

**Agent:** Codex.
**Directory:** `services/control-plane/` only (and the task checkbox in the change's `tasks.md`).
**Status:** Tasks 1.1–4.1 are done; the login flow was verified manually against PostgreSQL. This brief automates that check.

## Setup (local agents only)

```bash
git -C E:/DockerProjects/NexusGate worktree add ../NexusGate-codex-cp -b test/control-plane-4.2-login-integration main
cd E:/DockerProjects/NexusGate-codex-cp
```

The test starts its own PostgreSQL with testcontainers, so it needs Docker running but no Compose project or fixed port.

## Prompt

```
Implement task 4.2 of openspec/changes/add-control-plane-password-login: an integration test that
runs the real migration and the login flow against PostgreSQL.

Read first:
- AGENTS.md
- openspec/changes/add-control-plane-password-login/proposal.md, design.md, tasks.md and
  specs/control-plane-auth/spec.md
- services/control-plane/README.md and the code under services/control-plane/internal/

Requirements:
- Change only services/control-plane/ and the 4.2 checkbox in that change's tasks.md.
- Use testcontainers-go with its postgres module and the postgres:17-alpine image. These are the
  only new dependencies allowed.
- Put the test behind the build tag `integration`, so `go test ./...` stays fast and needs no Docker.
- Never use a fixed host port or the Compose database; testcontainers picks a free port.
- In the test: start PostgreSQL, run database.Migrate (twice, to prove it is repeatable), run
  users.SeedAdmin with a known password, serve httpapi.NewRouter with httptest, then check:
  - login with the seeded credentials returns 200 and a token;
  - the same email in different letter case also logs in;
  - /api/v1/auth/me with that token returns the seeded user;
  - last_login_at is set in the database after login;
  - a wrong password and an unknown email both return 401 invalid_credentials;
  - a second SeedAdmin call returns Created=false and leaves the password hash unchanged.
- Do not change production code unless the test exposes a bug. If it does, describe the bug.

Verify, and report both outputs:
- go test -race -tags integration ./...   (Docker running)
- go test -race ./...                      (must still pass without Docker)
Also run gofmt -l ., go vet ./... and golangci-lint run ./... in services/control-plane.
Then mark task 4.2 [x].
```

## Done when

- Task 4.2 is `[x]`, and both test commands pass.
- The only new dependencies are testcontainers-go and its postgres module.

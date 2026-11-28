# Brief: Control-plane login integration test

**Agent:** Codex.
**Directory:** `services/control-plane/` only (and the task checkbox in the change's `tasks.md`).

## Prompt

```
Implement task 4.2 of openspec/changes/add-control-plane-password-login: an integration test that
runs the real migration and the login flow against PostgreSQL.

Before writing code, read:
- AGENTS.md
- openspec/changes/add-control-plane-password-login/proposal.md, design.md, tasks.md and
  specs/control-plane-auth/spec.md
- services/control-plane/README.md

Requirements:
- Use testcontainers-go with the postgres:17-alpine image. Add only testcontainers-go and its
  postgres module as new dependencies.
- Put the test behind the build tag `integration` so `go test ./...` stays fast and needs no Docker.
  Run it with: go test -race -tags integration ./...
- In the test: start PostgreSQL, run database.Migrate, run users.SeedAdmin with a known password,
  start the router with httptest, then check:
  - login with the seeded credentials returns 200 and a token;
  - /api/v1/auth/me with that token returns the seeded user;
  - last_login_at is set in the database after login;
  - a second SeedAdmin call reports Created=false and does not change the password hash;
  - an email in different letter case still logs in.
- Do not change production code unless the test exposes a bug; if it does, describe the bug in the
  pull request.

Branch: test/control-plane-4.2-login-integration
Verify: go test -race -tags integration ./... passes with Docker running, and go test -race ./...
still passes without Docker. Paste both outputs into the pull request, then mark task 4.2 [x].
```

## Done when

- Task 4.2 is `[x]`, and both test commands pass.
- No new dependencies other than testcontainers-go.

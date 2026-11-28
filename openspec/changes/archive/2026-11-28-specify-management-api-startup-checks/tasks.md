# Tasks

## 1. Coverage

- [x] 1.1 Confirm the secret and token-lifetime scenarios are covered by `internal/config` tests (`TestLoadServerRejectsWeakSecrets`, `TestLoadServerAcceptsRandomSecrets`, `TestLoadServerDefaultsAndTokenTTL`). Verify with `go test -run 'TestLoadServer' ./internal/config/`.
- [x] 1.2 Add `internal/httpapi/health_test.go` covering `GET /health/live` without a token. Verify with `go test -race ./...`.
- [x] 1.3 Run `openspec validate --all --strict`. Verify it passes.

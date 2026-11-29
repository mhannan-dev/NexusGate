# Tasks

## 1. Separate authentication responsibilities

- [x] 1.1 Refactor `services/control-plane/` so `internal/auth/` owns transport-independent authentication policy, `internal/httpapi/` owns Gin handlers/middleware/DTOs, the generated sqlc store remains the database implementation, and `cmd/control-plane/` wires them explicitly. Preserve existing API behavior, retain all HTTP and PostgreSQL regression scenarios, add service and HTTP failure-path tests, and update the service README. Verify from `services/control-plane/` that `gofmt -l .` prints nothing, `go vet -tags integration ./...`, `golangci-lint run --build-tags integration ./...`, `go test -race -count=1 ./...`, and `go test -race -count=1 -tags integration ./...` pass with Docker for the tagged run; verify `go list -deps ./internal/auth` includes neither Gin nor `internal/httpapi`; verify `openspec validate --all --strict` from the repository root.

## Workflow follow-up

- Keep the approved task 4.2 and CI prerequisite commits separate from this refactor; a human reviews and merges.
- Do not push, merge or archive automatically.

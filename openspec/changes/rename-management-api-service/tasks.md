# Tasks

## 1. Rename the management service

- [x] 1.1 Rename `services/control-plane/` and its command/module/imports to `services/management-api/` and `cmd/management-api/`; update `go.work`, the existing job in `.github/workflows/ci.yml`, `README.md`, `NexusGate.md`, `AGENTS.md`, `.env.example`, current `docs/agent-briefs/` references and `openspec/config.yaml`. Preserve existing API/config/token contracts, dependencies, generated store/SQL contents and historical OpenSpec/changelog identifiers. Document migration paths and retain the complete unit/HTTP/PostgreSQL tests. Verify in `services/management-api/`: `gofmt -l .` prints nothing; `go build ./...`, `go vet -tags integration ./...`, `golangci-lint run --build-tags integration ./...`, `go test -race -count=1 ./...`, and `go test -race -count=1 -tags integration ./...` pass (Docker for the tagged run); invoking the renamed CLI without arguments prints `usage: management-api <command>` and exits nonzero. From the repository root verify `openspec validate --all --strict`, parse `.github/workflows/ci.yml` as YAML, and compare generated store/SQL/schema bytes and unrelated CI jobs to the parent; scan active build/import/config references for stale old paths.

## Workflow follow-up

- Review the rename after its auth-layer and integration/CI prerequisite commits.
- Do not push, merge or archive automatically.

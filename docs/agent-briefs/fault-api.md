# Brief: fault-api demo upstream (v0.2.0)

**Agent:** GitHub Copilot (agent mode in VS Code, or the Copilot coding agent through a GitHub issue).
**Change:** `openspec/changes/add-fault-api-and-container-stack`, tasks 1.1–1.2 only.
**Directory:** `examples/fault-api/` and one line in `go.work`.
**Order:** Can start now; it does not depend on any other open branch. The Docker and Compose tasks (2.x, 3.x) come later, once the gateway health endpoints and the management-api rename are on `main`.

## Setup

```bash
git -C E:/DockerProjects/NexusGate worktree add ../NexusGate-copilot-fault -b feat/fault-api-1.1-1.2 main
cd E:/DockerProjects/NexusGate-copilot-fault
```

Open that folder in its own VS Code window. No database needed. Tests use `httptest`; a manual run listens on `127.0.0.1:9100`. The Copilot coding agent (cloud) skips this block.

## Prompt

```
Implement tasks 1.1 and 1.2 of openspec/changes/add-fault-api-and-container-stack: the fault-api
demo upstream. Do not start the Docker or Compose tasks.

Read first:
- AGENTS.md
- NexusGate.md, section 9 "Demo applications"
- the change's proposal.md, design.md and specs/fault-api/spec.md

Requirements:
- New Go module in examples/fault-api (module path
  github.com/mhannan-dev/NexusGate/examples/fault-api), standard library only, with
  cmd/fault-api and an internal handler package. Add ./examples/fault-api to go.work; the human
  owner approves that one-line change to go.work.
- Listen on FAULT_API_ADDR, default 127.0.0.1:9100.
- Behavior exactly as the spec: JSON echo of method, path and query; delay (Go duration, at most
  60s, applied before headers); fail (0-100, percentage of 500s, with 0 and 100 deterministic);
  status (200-599); stream (1-1000 chunks, each flushed) with interval (default 100ms, at most
  60s); 400 naming the parameter for invalid values; /healthz returns 200 and ignores fault
  parameters.
- A "healthcheck" subcommand that requests /healthz on FAULT_API_ADDR and exits 0 or 1.
- Tests for every spec scenario, using millisecond durations so the suite stays fast. Use an
  injectable clock or sleep function rather than real 2s or 40s waits.
- examples/fault-api/README.md with each parameter and a curl example.

Verify, and paste each output (in examples/fault-api):
- gofmt -l .   (prints nothing)
- go vet ./...
- golangci-lint run ./...
- go test -race -count=1 ./...
- each README curl command against go run ./cmd/fault-api
- openspec validate --all --strict   (repository root)
Then mark tasks 1.1 and 1.2 [x] and commit with a message body listing the change and its
verification. Do not push and do not merge.
```

## Done when

- Tasks 1.1–1.2 are `[x]`, and `curl "http://127.0.0.1:9100/orders?delay=1s&status=503"` answers `503` after one second.

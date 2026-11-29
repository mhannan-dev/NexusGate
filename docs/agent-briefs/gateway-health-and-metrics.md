# Brief: Gateway health and metrics (v0.2.0)

**Agent:** Codex.
**Change:** `openspec/changes/add-gateway-health-and-metrics`.
**Directory:** `services/gateway/` only, plus the documentation files named in task 3.1.
**Order:** All tasks can start now: `add-gateway-route-config` is on `main` (commit `c7bce61`), so route ids are available for task 2.2. Start from the current `main`.

## Setup

```bash
git -C E:/DockerProjects/NexusGate worktree add ../NexusGate-codex-metrics -b feat/gateway-health-metrics main
cd E:/DockerProjects/NexusGate-codex-metrics
```

No database needed. Tests listen on `127.0.0.1:0`; never bind the fixed ports 8080 or 9901 in tests.

## Prompt

```
Implement openspec/changes/add-gateway-health-and-metrics in services/gateway.

Read first:
- AGENTS.md
- the change's proposal.md, design.md, tasks.md and specs/gateway-observability/spec.md
- services/gateway/README.md and the code under services/gateway/

Approvals from the human owner for this change only:
- Adding github.com/prometheus/client_golang to services/gateway/go.mod (the owner chose it over a
  hand-written exposition format).
- Task 3.1's edits to AGENTS.md, NexusGate.md and openspec/config.yaml where they describe the
  gateway as standard-library only. Change nothing else in those files.

Constraints:
- Follow design.md: a separate admin http.Server on NEXUSGATE_ADMIN_ADDR (default
  127.0.0.1:9901); readiness flag false before Shutdown drains; a dedicated prometheus.Registry
  (never the global one); the four metrics with exactly the names, labels and buckets in design.md.
- Labels may only be configured route ids, "unmatched", normalized methods (OTHER for the rest),
  status classes and the error kinds unreachable, timeout and idle. Never a path, host, query or
  header value.
- The status-capturing ResponseWriter must implement Unwrap() so http.ResponseController and
  flushing still work; the existing streaming and idle-timeout tests must keep passing.
- Every scenario in the spec needs a test.

Route ids (task 2.2), now on main:
- The wrapper runs outside proxy.Handler.ServeHTTP, so it cannot read the route that ServeHTTP
  stores in the request context. Use the exported method (*proxy.Handler).Route(r), which matches
  the same table without allocating; nil means "unmatched".
- Inside internal/proxy (error handler, idle-body watcher), use proxy.RouteFromContext(ctx).
- Handler.Route currently still matches paths that ServeHTTP rejects with 400 for dot segments
  (for example /orders/a/../b). Make it return nil for those, with a test, so requests rejected
  before routing are counted as "unmatched".
- Use NEXUSGATE_LISTEN_ADDR from internal/config as the traffic address the admin address must
  differ from.

Order: tasks 1.1, 2.1, 2.2, 3.1, 3.2, one commit each.

After each task run its verification and mark it [x]. Before finishing, run in services/gateway:
gofmt -l . (prints nothing), go vet ./..., golangci-lint run ./..., go test -race -count=1 ./...,
and govulncheck ./... (no vulnerabilities, including client_golang's dependencies); and
openspec validate --all --strict from the repository root. Paste each output.

Commit messages need a body listing the change and its verification. Do not push and do not merge.
```

## Done when

- All five tasks are `[x]`; `go.mod` adds only `prometheus/client_golang` and its dependencies.
- `curl http://127.0.0.1:9901/metrics` on a running gateway shows the four `nexusgate_` metrics.

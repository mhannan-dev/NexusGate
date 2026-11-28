# Brief: Gateway v0.1.0 HTTP proxy

**Agent:** Claude Code or Codex. Assign all tasks to one agent, in order.
**Directory:** `services/gateway/` only (and the task checkboxes in the change's `tasks.md`).

## Prompt

```
Implement the OpenSpec change openspec/changes/add-go-http-proxy-mvp, tasks 1.1 to 4.2, in order.

Before writing code, read:
- AGENTS.md
- openspec/changes/add-go-http-proxy-mvp/proposal.md, design.md and specs/http-proxy/spec.md

Constraints:
- Change only services/gateway/ and the checkboxes in that change's tasks.md.
- Use the Go standard library only (net/http, net/http/httputil). Add no third-party modules.
- Follow every decision in design.md: ReverseProxy.Rewrite (not Director), no http.ServeMux,
  Transport.ResponseHeaderTimeout (not http.Client.Timeout), FlushInterval -1, injectable timeouts
  and listener for tests.
- Every scenario in spec.md needs a test.

Work in this order, one branch and pull request per task group:
- feat/gateway-1-foundation      tasks 1.1–1.3
- feat/gateway-2-forwarding      tasks 2.1–2.3
- feat/gateway-3-upstream-errors tasks 3.1–3.2
- docs/gateway-4-readme-checks   tasks 4.1–4.2

Each task lists its verification. Run it, paste the output into the pull request, and only then mark
the task [x]. If the spec and design disagree, stop and report it.
```

## Done when

- All ten tasks are `[x]` and `openspec validate --all --strict` passes.
- `gofmt -l .` prints nothing; `go vet`, `golangci-lint run` and `go test -race ./...` pass in `services/gateway`.
- The CI "Gateway (Go)" job runs its Go steps (no longer skipped) and passes.

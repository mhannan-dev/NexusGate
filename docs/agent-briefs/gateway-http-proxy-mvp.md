# Brief: Gateway v0.1.0 HTTP proxy

**Agent:** Claude Code or Codex. Assign all remaining tasks to one agent, in order.
**Directory:** `services/gateway/` only (and the task checkboxes in the change's `tasks.md`).
**Status:** Tasks 1.1–1.3 are done (config validation, `main.go`, handler skeleton). Start at 2.1.

## Setup (local agents only)

```bash
git -C E:/DockerProjects/NexusGate worktree add ../NexusGate-codex -b feat/gateway-2-forwarding main
cd E:/DockerProjects/NexusGate-codex
```

The gateway needs no database. Tests listen on `127.0.0.1:0`. Only one agent at a time may run the gateway binary on `127.0.0.1:8080`.

## Prompt

```
You are implementing the NexusGate gateway. Continue the OpenSpec change
openspec/changes/add-go-http-proxy-mvp from task 2.1 through task 4.2, in order.
Tasks 1.1-1.3 are already done; do not redo them.

Read first:
- AGENTS.md (rules, directory ownership, verification commands)
- openspec/changes/add-go-http-proxy-mvp/proposal.md, design.md, tasks.md and specs/http-proxy/spec.md
- services/gateway/internal/proxy/proxy.go, internal/config/config.go, cmd/gateway/main.go

Constraints:
- Change only services/gateway/ and the checkboxes in that change's tasks.md.
- Go standard library only. Add no modules to go.mod.
- Follow design.md exactly: httputil.ReverseProxy with Rewrite (not Director); no http.ServeMux;
  Transport.ResponseHeaderTimeout and a 5 s dial timeout (never http.Client.Timeout or a request
  deadline); FlushInterval -1; per-request cancelable context plus a ModifyResponse body wrapper for
  the idle timeout; ErrorHandler mapping timeouts to 504 and other errors to 502; http.MaxBytesReader
  plus an early Content-Length check for 413; ResponseController.SetReadDeadline for the 408 body
  timeout.
- Replace the temporary 501 in proxy.ServeHTTP with real forwarding.
- Every scenario in spec.md needs a test. Use httptest upstreams that record whether they were
  called, and millisecond timeouts through proxy.Options.
- Never log request bodies or header values.

Work in task groups, one commit per group:
- tasks 2.1-2.3: forwarding, body limit and read timeout, headers, redirects, streaming
- tasks 3.1-3.2: upstream timeouts and error mapping
- tasks 4.1-4.2: services/gateway/README.md and the full check run

After each task, run its verification, then mark it [x] in tasks.md. If spec.md and design.md
disagree, stop and report the conflict instead of choosing.

Before finishing, run in services/gateway: gofmt -l . (must print nothing), go vet ./...,
golangci-lint run ./..., go test -race -count=1 ./... and, from the repository root,
openspec validate --all --strict. Report each command's output.
```

## Done when

- Tasks 2.1–4.2 are `[x]` and `openspec validate --all --strict` passes.
- `gofmt`, `go vet`, `golangci-lint` and `go test -race` pass in `services/gateway`.
- `go.mod` still has no `require` lines.
- The CI "Gateway (Go)" job passes.

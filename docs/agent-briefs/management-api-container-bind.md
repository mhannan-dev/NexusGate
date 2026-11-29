# Brief: Management API container bind opt-in

**Agent:** Codex.
**Change:** `openspec/changes/add-fault-api-and-container-stack`, task 2.2 only.
**Directory:** `services/management-api/` only (plus the task checkbox in that change's `tasks.md`).
**Order:** Can start now from `main`; it does not depend on any open branch. Task 2.1 (Dockerfiles) comes after the metrics and fault-api branches are merged.

## Setup

```bash
git -C E:/DockerProjects/NexusGate worktree add ../NexusGate-codex-bind -b feat/management-api-2.2-container-bind main
cd E:/DockerProjects/NexusGate-codex-bind
```

No database needed: the change is in configuration parsing. Tests never bind fixed ports.

## Prompt

```
Implement task 2.2 of openspec/changes/add-fault-api-and-container-stack in
services/management-api: the container bind opt-in for NEXUSGATE_CP_ADDR.

Read first:
- AGENTS.md
- the change's proposal.md and design.md, and
  specs/control-plane-auth/spec.md (MODIFIED "Listen only on loopback")
- openspec/specs/control-plane-auth/spec.md (the current requirement)
- services/management-api/internal/config/ and its tests

Requirements:
- Keep the current rule: NEXUSGATE_CP_ADDR must be a numeric loopback IP and port.
- New: when NEXUSGATE_ALLOW_CONTAINER_BIND is exactly "true", also accept the all-interfaces
  addresses 0.0.0.0:<port> and [::]:<port>. Nothing else changes: a specific non-loopback IP
  (for example 192.168.1.10:8081), ":8081" and host names stay refused even with the flag.
- Any other value of NEXUSGATE_ALLOW_CONTAINER_BIND ("1", "TRUE", "yes") is a configuration
  error that names the variable, so a typo never silently changes the bind policy.
- When the opt-in is used, serve logs one warning at startup saying the API listens on all
  interfaces and must only be published on the host's loopback. Never log secrets.
- Error messages name NEXUSGATE_CP_ADDR or NEXUSGATE_ALLOW_CONTAINER_BIND and the rejected value.
- Document the variable in services/management-api/README.md (security notes). Do not edit
  .env.example or compose.yml; task 3.1 does that.
- Table-driven tests for every scenario in the MODIFIED requirement, the invalid flag values,
  and IPv6 ([::1] allowed without the flag, [::] only with it).

Verify, and paste each output (in services/management-api):
- gofmt -l .   (prints nothing)
- go vet -tags integration ./...
- golangci-lint run --build-tags integration ./...
- go test -race -count=1 ./...
- openspec validate --all --strict   (repository root)
Mark task 2.2 [x] only when these pass. One commit with a body listing the change and its
verification. Do not push and do not merge.
```

## Done when

- Task 2.2 is `[x]`; `0.0.0.0:8081` is refused without the flag and accepted with it; `192.168.1.10:8081` is refused either way.

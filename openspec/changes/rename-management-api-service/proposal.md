# Proposal

## Why

The management service handles authentication and gateway administration, and the owner selected `management-api` as its concrete service name. Align source paths, developer commands, CI and current documentation with that name.

## What Changes

- **BREAKING (development paths):** Rename `services/control-plane/` to `services/management-api/`, its Go module/import prefix accordingly, and `cmd/control-plane/` to `cmd/management-api/`. Local scripts must use the new command path and executable name.
- Update the Go workspace, the existing CI job's identifier/display name/paths, current documentation, agent directory guidance and OpenSpec project context.
- Keep the HTTP API, authentication policy, database schema, ports, environment variables, JWT issuer/audience and dependency versions unchanged.
- Preserve historical changelog entries and existing OpenSpec change/spec identifiers and artifacts; document the old paths as migration guidance.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This is a source/tooling rename with no change to the management API behavior specified by the existing auth contract. Set `skip_specs: true` rather than introducing a redundant behavior spec.

## Impact

Scope: `services/control-plane/` -> `services/management-api/`, `go.work`, `.github/workflows/ci.yml`, `README.md`, `NexusGate.md`, `AGENTS.md`, `.env.example`, current `docs/agent-briefs/` references, `openspec/config.yaml`, and this change's planning files. The user's instruction to use `management-api` authorizes the root/configuration path changes necessary for this rename.

The branch is stacked on the auth-layer refactor and its approved integration-test/CI prerequisites. Other worktrees, including in-progress security and dependency edits on main, are left alone. No automatic push, merge or archive.

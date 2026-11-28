# Proposal

## Why

Starting NexusGate on Windows currently requires separate shells and environment setup for the gateway, management API and dashboard. The owner requested a root `run.ps1` that starts all three together.

## What Changes

- Add a PowerShell 5.1-compatible root runner with optional dotenv loading, prerequisite/configuration checks, isolated Compose PostgreSQL startup, migrations and optional admin seeding.
- Build the Go services, start them alongside the Vite dashboard on loopback, and stop only the runner's own process trees when a child exits or Ctrl+C is pressed.
- Add `-Check` and `-SkipDatabase` options, plus documentation and dependency-free PowerShell checks.
- Retain PostgreSQL/data after shutdown; never stop existing listeners or unrelated containers. Preserve application behavior and dependencies.

## Capabilities

### New Capabilities

None. Developer tooling only; set `skip_specs: true`.

### Modified Capabilities

None. Gateway, management API and dashboard contracts are unchanged.

## Impact

Scope: root `run.ps1`, its README instructions, `tests/dev/run.tests.ps1`, and this OpenSpec change. The request explicitly authorizes the root runner and necessary usage documentation. This audit branch starts from current main and supports either the current services/control-plane layout or the pending services/management-api rename. The user-provided untracked runner is preserved in the audit worktree under ignored tmp; other worktrees are untouched. No push, merge or archive.

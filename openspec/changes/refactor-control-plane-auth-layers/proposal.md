# Proposal

## Why

The control-plane auth handler currently combines HTTP responses, password checks, account policy, token issuing and database calls. Separate these responsibilities so authentication can be tested and reused without Gin as management features grow.

## What Changes

- Move Gin handlers, bearer middleware and response mapping into `internal/httpapi/`.
- Add a framework-independent auth service with small storage and token interfaces.
- Keep the generated sqlc store as the database implementation; wire store, service and handlers explicitly in `cmd/control-plane/`.
- Preserve the existing authentication API, cryptography, database schema and seeder behavior.
- Retain HTTP and PostgreSQL regression coverage and add direct service tests.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This is a pure refactor; `.openspec.yaml` sets `skip_specs: true`. The existing `add-control-plane-password-login` auth spec remains the behavioral contract.

## Impact

Implementation and documentation stay within `services/control-plane/`. No dependencies, generated SQL, schema, gateway, dashboard, workflow or root configuration changes are required.

This task branch includes the approved, unmerged password-login task 4.2 integration test and its CI follow-up. Those commits are a prerequisite so the same regression test can verify the refactor; they must be merged first or reviewed as a stacked branch. The main worktree's uncommitted module edits are left alone.

# Design

## Context

See proposal.md for motivation. The existing Go module, workspace entry, command directory and CI job point at `services/control-plane`. The auth-layer refactor and PostgreSQL tests are already present in this stacked branch. Existing JWTs use issuer `nexusgate-control-plane`; the listener setting is `NEXUSGATE_CP_ADDR`.

## Goals / Non-Goals

**Goals:** Consistent current source, CLI, CI and documentation names, with working builds and unchanged authentication behavior.

**Non-Goals:** Renaming historical OpenSpec changes/specs or git branches, rewriting released changelog entries, changing JWT claims or environment variables, introducing aliases/dependencies, or incorporating other worktrees' uncommitted security work.

## Decisions

- **Rename the module and command together.** Use `services/management-api`, module `github.com/mhannan-dev/NexusGate/services/management-api` and `cmd/management-api`; update imports, CLI usage and current references in the same task. Alternative: rename only the folder. Rejected because old imports and command names would leave the service naming inconsistent.
- **Preserve runtime compatibility identifiers.** Keep `NEXUSGATE_CP_ADDR`, the JWT issuer/audience, database settings and HTTP endpoints. Document why the old issuer remains. Alternative: replace every old string. Rejected because it would invalidate tokens and require configuration changes unrelated to the service name.
- **Update current guidance, retain historical artifacts.** Change root workspace/CI paths, agent directory ownership guidance, project context and current documentation. Retain changelog history and prior OpenSpec artifacts unchanged, with a migration note explaining the new paths. Alternative: rename all historical change/spec IDs and old branch references. Rejected because it breaks task history and links without improving the running service.
- **Keep CI checks and other jobs identical.** Rename the management job ID/display name and module paths; retain its tagged vet/lint and PostgreSQL integration step. Alternative: introduce a second job for the new path. Rejected because it duplicates checks and leaves an obsolete job.

## Risks / Trade-offs

- [A missed module path breaks builds] -> Scan the renamed Go source, module, workspace and CI, then run build, vet, lint and race tests from the new directory.
- [Moving generated code accidentally changes it] -> Move with git, never rewrite generated store files, and verify their contents and SQL/schema match the parent commit byte-for-byte.
- [A rename silently changes runtime contracts] -> Run retained unit/HTTP and PostgreSQL integration coverage; check the legacy issuer and environment key remain unchanged.
- [An old checkout or script uses the old command] -> Document both old-to-new paths and the new `go run ./cmd/management-api` invocation. Reverting the rename commit restores development paths without a data migration.
- [Other agents continue editing the old path on main] -> Work in a separate stacked worktree and report merge dependencies; do not rewrite or merge their edits.

## Migration Plan

After human review and merge, use `cd services/management-api` and `go run ./cmd/management-api <migrate|seed|serve>`. Rebuild local binaries with the new name. Retain existing environment settings, ports, database and tokens. Existing OpenSpec change names remain valid historical references; no archive operation is part of this change.

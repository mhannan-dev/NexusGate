# Tasks

## 1. Windows development runner

- [x] 1.1 Add root `run.ps1` to start gateway, management API and dashboard, with safe literal dotenv loading, loopback/configuration validation, explicit Compose project startup, migrations, optional seeding, dependency installation, per-run logs, preflight mode and cleanup limited to owned process trees. Update README usage and add `tests/dev/run.tests.ps1` covering configuration/precedence, invalid dotenv, preflight without side effects, failure cleanup and ownership. Verify PowerShell 5.1 AST parsing and `powershell -NoProfile -ExecutionPolicy Bypass -File tests/dev/run.tests.ps1`; manually smoke-test startup and child-exit cleanup with an isolated Codex Compose project with free configured loopback ports (never stop an existing owner). Verify `git diff --check` and root `openspec validate --all --strict`. Do not modify application code or dependencies.

## Workflow follow-up

- Human reviews and merges this branch without changing other agents' running services or worktrees.
- Do not push, merge or archive automatically.

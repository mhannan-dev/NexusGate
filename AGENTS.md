# Instructions for coding agents

These rules apply to every coding agent working in this repository (Codex, OpenCode, GitHub Copilot, Claude Code) and to human contributors. Project goals and architecture are in [NexusGate.md](NexusGate.md). Rules that every planned change must follow are in [openspec/config.yaml](openspec/config.yaml).

## How work is assigned

- Work comes from an OpenSpec task: `openspec/changes/<change>/tasks.md`, task `X.Y`. Do only that task.
- Before coding, read the change's `proposal.md`, `design.md` and `specs/**/spec.md`. If the task conflicts with the spec or design, stop and report the conflict instead of choosing.
- Use one branch per task, named `<type>/<area>-<task-id>-<short-description>`, for example `feat/gateway-2.1-proxy-handler`.
- Open one pull request per task. In the description, list the task ID, what changed, and the output of each verification command.
- Mark the task `[x]` in `tasks.md` only after every verification in its description passes.
- Never merge, force-push, or push to `main`. A human merges.

## Ownership by directory

Stay inside the directory your task names. Do not edit another area to make your task pass; report the problem instead.

| Directory | Contents | Stack |
|---|---|---|
| `services/gateway/` | Data-plane reverse proxy | Go standard library only, no third-party runtime dependencies |
| `services/control-plane/` | Management API | Go, Gin, pgx, sqlc, goose |
| `services/ai-service/` | AI gateway (planned) | Python, FastAPI |
| `apps/dashboard/` | Management UI | React, TypeScript, Vite, Tailwind CSS |
| `examples/gatemart/` | Demo marketplace upstream | Laravel, Filament, Sanctum, Laravel AI SDK |
| `examples/fault-api/` | Demo upstream with injected delays and failures | Go |
| `openspec/` | Plans and specs | Edit only the `tasks.md` checkbox of your task |

Changes to `NexusGate.md`, `openspec/config.yaml`, `.github/workflows/`, `go.work` and root files need explicit human approval.

## Hard rules

- The NexusGate core (`services/`, `apps/`) has no PHP dependencies. PHP is allowed only in `examples/`.
- Do not add a dependency that the design does not name without asking first.
- Do not edit generated code by hand. `services/control-plane/internal/store/` comes from `sqlc generate`.
- Never commit secrets, `.env` files, tokens or real personal data. Demo data is synthetic.
- Never log credentials, tokens, request bodies or secret values.
- Development listeners bind to `127.0.0.1`.
- Write tests for new behavior in the same pull request. Do not delete or weaken an existing test to make a change pass.

## Commands

Run the commands for the area you changed and include their output in the pull request.

**Go services** (`services/gateway`, `services/control-plane`):

```bash
gofmt -l .                      # must print nothing
go vet ./...
golangci-lint run ./...
go test -race -count=1 ./...
sqlc generate && git diff --exit-code   # control plane only, after changing db/queries or db/migrations
```

**Dashboard** (`apps/dashboard`):

```bash
npm ci
npm run build                   # type-checks and builds
```

**OpenSpec** (repository root):

```bash
openspec validate --all --strict
```

**GateMart** (`examples/gatemart`, once created):

```bash
composer install
./vendor/bin/pint --test
php artisan test
```

## Environment

- Development happens on Windows (PowerShell and Git Bash). CI runs on Linux. Use forward slashes in paths and avoid shell-specific syntax in scripts.
- Go 1.27+, Node 22+, PostgreSQL 17 through `docker compose up -d postgres`.
- Settings come from environment variables; see `.env.example`.

## Style

- Follow the conventions of the language and of the surrounding code.
- Use clear, descriptive names for files, folders, functions and variables; avoid unnecessary abbreviations.
- Comments explain why, not what.
- Error responses from the control plane use `{"error": {"code": "...", "message": "..."}}`.

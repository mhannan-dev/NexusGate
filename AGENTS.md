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
| `services/gateway/` | Data-plane reverse proxy | Go standard library HTTP proxy, prometheus/client_golang for metrics |
| `services/management-api/` | Management API | Go, Gin, pgx, sqlc, goose |
| `services/ai-service/` | AI gateway (planned) | Python, FastAPI |
| `apps/dashboard/` | Management UI | React, TypeScript, Vite, Tailwind CSS |
| `examples/gatemart/` | Demo marketplace upstream | Laravel, Filament, Sanctum, Laravel AI SDK |
| `examples/fault-api/` | Demo upstream with injected delays and failures | Go |
| `openspec/` | Plans and specs | Edit only the `tasks.md` checkbox of your task |

Changes to `NexusGate.md`, `openspec/config.yaml`, `.github/workflows/`, `go.work` and root files need explicit human approval.

## Working in parallel

Several agents may work on this machine at the same time. Cloud agents (Codex cloud tasks, the Copilot coding agent) run in their own sandboxes and do not share this machine's files, ports or Docker. Local agents (Claude Code, OpenCode, Codex CLI) do, so each one follows these rules.

**One git worktree per agent.** Never run two agents in the same folder. Create a separate working copy per task:

```bash
git worktree add ../NexusGate-<agent> -b <branch> main
# when the branch is merged:
git worktree remove ../NexusGate-<agent>
```

**One Docker Compose project and port set per agent.** The project name prefixes container and volume names, so each agent gets its own database. Set these in the worktree's `.env` (Compose reads it) and use the matching database URL:

| Agent | `COMPOSE_PROJECT_NAME` | `NEXUSGATE_POSTGRES_PORT` | `NEXUSGATE_CP_ADDR` |
|---|---|---|---|
| Claude Code | `nexusgate-claude` | `55432` | `127.0.0.1:8081` |
| OpenCode | `nexusgate-opencode` | `55442` | `127.0.0.1:8091` |
| Codex CLI | `nexusgate-codex` | `55452` | `127.0.0.1:8101` |
| Copilot in VS Code | `nexusgate-copilot` | `55462` | `127.0.0.1:8111` |

GateMart's own PostgreSQL (pgvector) for the OpenCode worktree uses `127.0.0.1:55443`, in a container named `gatemart-opencode-db`.

**Tests never use fixed ports or shared databases.** Go tests listen on `127.0.0.1:0` (`httptest`), and database integration tests start their own PostgreSQL with testcontainers. Only manual runs use the ports above.

**The gateway's listen address is fixed at `127.0.0.1:8080`** by the current spec, so only one agent can run the gateway binary manually at a time. Other agents verify gateway behavior through tests. Always call `127.0.0.1:8080`, not `localhost:8080`: `localhost` may resolve to `::1`, where another program can be listening. If the gateway fails with "address already in use", find the owner with `Get-NetTCPConnection -LocalPort 8080` (PowerShell) and do not stop it without asking.

**Leave other Docker projects alone.** This machine runs containers for other projects (for example `agroecofarm` and `paycore`). Only start, stop or remove containers and volumes of your own Compose project:

```bash
docker compose -p nexusgate-<agent> down        # your own project only
```

Never run `docker compose down -v` without `-p`, `docker system prune`, `docker volume prune`, or commands that stop all containers.

## Hard rules

- The NexusGate core (`services/`, `apps/`) has no PHP dependencies. PHP is allowed only in `examples/`.
- Do not add a dependency that the design does not name without asking first.
- Do not edit generated code by hand. `services/management-api/internal/store/` comes from `sqlc generate`.
- Never commit secrets, `.env` files, tokens or real personal data. Demo data is synthetic.
- Never log credentials, tokens, request bodies or secret values.
- Development listeners bind to `127.0.0.1`.
- Write tests for new behavior in the same pull request. Do not delete or weaken an existing test to make a change pass.

## Commands

Run the commands for the area you changed and include their output in the pull request.

**Go services** (`services/gateway`, `services/management-api`):

```bash
gofmt -l .                      # must print nothing
go vet ./...
golangci-lint run ./...
go test -race -count=1 ./...
sqlc generate && git diff --exit-code   # management API only, after changing db/queries or db/migrations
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
- Error responses from the management API use `{"error": {"code": "...", "message": "..."}}`.

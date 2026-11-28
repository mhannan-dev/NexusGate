# NexusGate

NexusGate is an early-stage, self-hosted API gateway project. Its goal is to provide one entry point for API services, with routing, traffic controls, configuration management, and observability.

> **Project status:** v0.1.0 is the first release: a loopback-only Go reverse proxy. The management backend has its first feature, a password login API. The React dashboard is a UI prototype backed by mock data and is not connected to the management backend yet.

## Repository layout

| Path | Contents | Status |
|---|---|---|
| [`services/gateway`](services/gateway/) | Go traffic gateway, standard library only | v0.1.0: single-upstream reverse proxy |
| [`services/control-plane`](services/control-plane/) | Go management backend: Gin, PostgreSQL, sqlc, goose | Login API |
| [`services/ai-service`](services/ai-service/) | Python/FastAPI AI gateway | Planned (v1.x) |
| [`apps/dashboard`](apps/dashboard/) | React management dashboard | UI prototype with mock data |
| [`examples/`](examples/) | Demo upstreams that run behind the gateway: GateMart (Laravel marketplace) and fault-api | Planned |
| [`contracts/`](contracts/), [`infrastructure/`](infrastructure/), [`tests/`](tests/), [`docs/`](docs/) | API contracts, deployment, cross-service tests, architecture docs | Empty placeholders |
| [`openspec/`](openspec/) | Specs of released behavior, and planned or in-progress changes | Active |

The NexusGate core has no PHP dependencies. Demo applications in `examples/` may use any stack and are excluded from GitHub's language statistics.

## What you can run today

### One PowerShell terminal

`run.ps1` builds and starts the gateway, management API and Vite dashboard in one
foreground terminal. Child windows stay hidden and logs are prefixed by service.
Each run has a private Vite cache and command lock, so another dashboard instance
on a different port is not disturbed. The project's Vite config is not modified.
It requires Go, Node/npm and Docker Desktop with the Linux engine running.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File ./run.ps1 -Check
powershell -NoProfile -ExecutionPolicy Bypass -File ./run.ps1 -Seed
```

The optional `-Seed` creates the first administrator using the existing seed
command. Without it, the runner applies migrations and starts the services only.
Missing dashboard dependencies are installed with `npm ci`.

Settings come from process environment first, then literal `KEY=value` lines in
the optional `.env` (`-EnvFile` selects another file). Matching quotes are stripped;
values are never executed or interpolated. Supported keys are `NEXUSGATE_*` and
`COMPOSE_PROJECT_NAME`. If the JWT secret is absent, the runner generates a
temporary one in memory; set it in `.env` to retain tokens across restarts.

Defaults are project `nexusgate-dev`, PostgreSQL port 55432, API
`127.0.0.1:8081`, gateway `127.0.0.1:8080`, and dashboard port 3000.
When working alongside other developers/agents, use your assigned Compose project
and database/API ports from AGENTS.md. `-DashboardPort` selects a different frontend
port (or set `NEXUSGATE_DASHBOARD_PORT` in `.env`). An explicit parameter takes
precedence. Busy listeners are left alone and reported as errors.

The gateway uses `NEXUSGATE_CONFIG` (default
`services/gateway/routes.example.json`), with relative paths resolved from the
repository root. Configure upstreams in that file separately; the runner does not
start demo upstreams or connect the dashboard prototype to the API. The API command
is found under `services/management-api` when available, otherwise `services/control-plane`.

`-SkipDatabase` uses an existing `NEXUSGATE_DATABASE_URL` without any Docker command.
`-Check` validates configuration syntax and prerequisites without starting or
installing anything; connection and port checks occur during actual startup.

Press **Ctrl+C** to stop this run's server process trees. A child exit or startup
failure also cleans up owned processes; existing services are never adopted or
terminated. PostgreSQL and its volume stay running. Logs and binaries remain under
ignored `tmp/dev-runner/<run-id>/`. There is no detached `-Stop`/PID-state mode.

### Gateway

The gateway routes requests to upstreams by host, path prefix and method, using a JSON route file read at startup. It listens on `127.0.0.1:8080` unless `NEXUSGATE_LISTEN_ADDR` says otherwise. It needs Go 1.27+:

```powershell
$env:NEXUSGATE_CONFIG = 'services/gateway/routes.example.json'
go run ./services/gateway/cmd/gateway
```

See [`services/gateway/README.md`](services/gateway/README.md) for the route file format, limits and a two-upstream smoke test.

### Dashboard prototype

The dashboard prototype in [`apps/dashboard`](apps/dashboard/) demonstrates the intended management experience for routes, services, API keys, policies, configuration, and audit history. Its data is local mock data; it does not connect to a gateway or authenticate users.

Requirements: Node.js `20.19+` or `22.12+`, and npm.

```powershell
cd apps/dashboard
npm ci
npm run dev
```

Open [http://127.0.0.1:3000](http://127.0.0.1:3000). The root page shows the login UI preview; open `/dashboard` to explore the dashboard. The sign-in form does not send or validate credentials.

To type-check and create a production build:

```powershell
npm run build
```

The build output is written to `apps/dashboard/dist/`.

### Control-plane login API

The management backend provides `POST /api/v1/auth/login` and `GET /api/v1/auth/me`, backed by PostgreSQL. It needs Go 1.27+ and Docker for the database:

```powershell
docker compose up -d postgres
cd services/control-plane
$env:NEXUSGATE_DATABASE_URL = 'postgres://nexusgate:nexusgate@127.0.0.1:55432/nexusgate?sslmode=disable'
$env:NEXUSGATE_JWT_SECRET = '<at least 32 random characters>'
go run ./cmd/control-plane migrate
go run ./cmd/control-plane seed     # prints a generated admin password once
go run ./cmd/control-plane serve    # http://127.0.0.1:8081
```

See [`services/control-plane/README.md`](services/control-plane/README.md) for request examples, error codes and security notes.

## Planned architecture

The architecture below describes the project direction. Today only the traffic gateway (routing from a JSON file) and the management backend's login API exist.

```mermaid
flowchart LR
    Client[API clients] --> Gateway[Go gateway]
    Gateway[Go traffic gateway] --> Upstream[Upstream APIs]
    Dashboard[React dashboard] --> Control[Go management backend]
    Control --> Postgres[(PostgreSQL)]
    Control --> NATS[NATS JetStream]
    NATS --> Gateway
    Gateway --> Redis[(Redis)]
```

- **Traffic gateway:** Go standard library HTTP proxy for routing and request handling.
- **Management backend:** Go, Gin, PostgreSQL, and sqlc for managing tenants, routes, keys, and gateway configuration.
- **Planned extensions:** Redis-backed rate limits, NATS-based configuration distribution, OpenTelemetry, and later Python/FastAPI AI and MCP gateway capabilities.

The broader vision, proposed data model, security requirements, and roadmap are in [`NexusGate.md`](NexusGate.md).

## Data model

NexusGate is multi-tenant: one installation serves several client companies, called **organizations**. Each organization has its own users (through memberships), routes, consumers, API keys, policies, audit log and usage. Every tenant-owned table carries `organization_id`, and every control-plane query is scoped by it.

Only `users` exists today (migration `00001_create_users.sql`). The rest is the planned model from [`NexusGate.md`](NexusGate.md) section 6, mostly arriving in v0.3.0.

```mermaid
erDiagram
    organizations ||--o{ memberships : "has members"
    users ||--o{ memberships : "belongs to"
    organizations ||--o{ services : owns
    organizations ||--o{ routes : owns
    organizations ||--o{ consumers : owns
    organizations ||--o{ policies : owns
    organizations ||--o{ ai_providers : configures
    services ||--o{ upstreams : "served by"
    services ||--o{ routes : "reached through"
    consumers ||--o{ api_keys : holds
    routes ||--o{ route_policies : applies
    policies ||--o{ route_policies : "used in"
    organizations ||--o{ audit_logs : records
    users ||--o{ audit_logs : "acts in"
    organizations ||--o{ ai_usage : "billed for"
    consumers ||--o{ ai_usage : generates
    users ||--o{ config_versions : publishes

    organizations {
        uuid id PK
        text name
        text status
    }
    users {
        uuid id PK
        text email "unique, case-insensitive"
        text name
        text password_hash "argon2id, null for SSO-only users"
        text status "active or disabled"
        text identity_subject "external identity provider"
        timestamptz last_login_at
    }
    memberships {
        uuid organization_id FK
        uuid user_id FK
        text role "for example owner or viewer, defined in v0.3"
    }
    consumers {
        uuid id PK
        uuid organization_id FK
        text name "a vendor script, a mobile app"
        text status
    }
    api_keys {
        uuid id PK
        uuid organization_id FK
        uuid consumer_id FK
        text name
        text prefix "shown in the UI"
        text digest "the key itself is never stored"
        text scopes
        timestamptz expires_at
        timestamptz revoked_at
    }
    services {
        uuid id PK
        uuid organization_id FK
        text name
        text protocol
    }
    upstreams {
        uuid id PK
        uuid service_id FK
        text url
        int weight
        bool enabled
    }
    routes {
        uuid id PK
        uuid organization_id FK
        uuid service_id FK
        text host "globally unique, domain ownership proven"
        text path
        text methods
        int priority
        bool strip_prefix
        int timeout_ms
        bool enabled
    }
    policies {
        uuid id PK
        uuid organization_id FK
        text type "auth, rate_limit, ip_allowlist, cache"
        jsonb configuration
        text fail_mode "open or closed"
    }
    route_policies {
        uuid route_id FK
        uuid policy_id FK
        int position "execution order"
    }
    config_versions {
        uuid id PK
        bigint version
        text checksum
        jsonb snapshot "immutable once published"
        uuid created_by FK
    }
    outbox_events {
        uuid id PK
        text type
        jsonb payload
        timestamptz published_at
    }
    audit_logs {
        uuid id PK
        uuid organization_id FK
        uuid actor_id FK
        text action
        text resource_type
        uuid resource_id
        text request_id
        jsonb before "secrets redacted"
        jsonb after
    }
    ai_providers {
        uuid id PK
        uuid organization_id FK
        text provider
        text secret_reference "secret stored elsewhere"
    }
    ai_usage {
        text request_id PK "unique, deduplicates redelivered events"
        uuid organization_id FK
        uuid consumer_id FK
        text model
        int input_tokens
        int output_tokens
        numeric estimated_cost
    }
```

Every table also has `created_at`, and `updated_at` where rows change. History is never removed by cascade: deleting a consumer or route disables it, and audit logs, usage and published configuration versions stay. `config_versions` and `outbox_events` belong to the installation, not to one organization, because a published snapshot covers every tenant.

### Example: two client companies on one installation

**GateMart** (the Laravel demo marketplace in `examples/gatemart`) and **Acme Labs** (a second demo tenant backed by `examples/fault-api`) share one gateway but see nothing of each other.

| Table | GateMart rows | Acme Labs rows |
|---|---|---|
| `organizations` | `GateMart` | `Acme Labs` |
| `memberships` | `admin@gatemart.test` as `owner` | `ops@acme.test` as `admin` |
| `services` / `upstreams` | `catalog` → `http://gatemart:8000` | `reports` → `http://fault-api:9100` |
| `routes` | `api.gatemart.test` `/api/products` (GET), `/api/vendor`, `/api/checkout` (POST) | `api.acme.test` `/reports` |
| `consumers` | `vendor-rahim-books`, `vendor-tech-hub`, `mobile-app` | `nightly-batch` |
| `api_keys` | one key per vendor, scope `products:write` | one key, scope `reports:read` |
| `policies` | 100 req/min per consumer on `/api/vendor`; fail-closed limit on `/api/checkout`; cache on `/api/products` | 10 req/s on `/reports` |
| `ai_usage` | product descriptions and the shopping assistant, per consumer | none |

What this gives in practice:

- A request with `Host: api.gatemart.test` can only match GateMart's routes, so it can only reach GateMart's upstreams. Hosts are globally unique, and Acme Labs cannot claim `api.gatemart.test`.
- When `vendor-rahim-books` bulk-uploads products and gets `429`, `vendor-tech-hub` and Acme Labs are unaffected, because limits are counted per consumer.
- `admin@gatemart.test` signs in to the dashboard and sees only GateMart's routes, keys, audit log and AI costs.
- Revoking `vendor-tech-hub`'s key sets `revoked_at`; the key stops working, and its audit and usage history remains.

## Roadmap

Control-plane password login was built ahead of v0.3.0.

| Milestone | Scope | Status |
|---|---|---|
| v0.1.0 | Go HTTP proxy: one loopback upstream, request limits, timeouts, and tests | Released |
| v0.2.0 | Health and metrics endpoints, multi-route configuration, Docker, demo upstreams (GateMart, fault-api) | Planned |
| v0.3.0 | Management backend with PostgreSQL, route management, and API keys | Login done; rest planned |
| v0.4.0 | Versioned configuration distribution over NATS | Planned |
| v0.5.0 | Authentication and Redis-backed rate limiting | Planned |
| v0.6.0 | Load balancing and resilience features | Planned |
| v0.7.0 | Distributed tracing and operational metrics | Planned |
| v0.8.0 | Connect the dashboard to the control-plane API | Planned |
| Later | AI/MCP gateway capabilities and deployment hardening | Planned |

Release notes are tracked in [`CHANGELOG.md`](CHANGELOG.md).

## Development status and planning

Features are planned as OpenSpec changes containing a proposal, testable requirements, a design, and implementation tasks. Project-wide rules for every change are in [`openspec/config.yaml`](openspec/config.yaml).

| Change | Purpose | Status |
|---|---|---|
| [`add-go-http-proxy-mvp`](openspec/changes/archive/2026-11-28-add-go-http-proxy-mvp/) | Gateway v0.1.0: loopback-only reverse proxy | Archived; spec in [`openspec/specs/http-proxy`](openspec/specs/http-proxy/spec.md) |
| [`add-control-plane-password-login`](openspec/changes/archive/2026-11-28-add-control-plane-password-login/) | Users table, seeder, login and `me` API | Archived; spec in [`openspec/specs/control-plane-auth`](openspec/specs/control-plane-auth/spec.md) |
| [`add-gatemart-demo`](openspec/changes/add-gatemart-demo/) | GateMart demo marketplace in `examples/gatemart` | In progress |
| [`add-gateway-route-config`](openspec/changes/add-gateway-route-config/) | v0.2.0: route table from a JSON file, configurable listener | Planned |
| [`add-gateway-health-and-metrics`](openspec/changes/add-gateway-health-and-metrics/) | v0.2.0: health endpoints and Prometheus metrics on an admin listener | Planned |
| [`add-fault-api-and-container-stack`](openspec/changes/add-fault-api-and-container-stack/) | v0.2.0: fault-api demo upstream, Dockerfiles and the Compose stack | Planned |

CI runs OpenSpec validation, the Go checks for each service, and the dashboard build on every push and pull request.

## License

NexusGate is licensed under the [Apache License 2.0](LICENSE).

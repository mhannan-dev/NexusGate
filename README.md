# NexusGate

NexusGate is an early-stage, self-hosted API gateway project. Its goal is to provide one entry point for API services, with routing, traffic controls, configuration management, and observability.

> **Project status:** v0.1.0 is the first release: a loopback-only Go reverse proxy. The control plane has its first feature, a password login API. The React dashboard is a UI prototype backed by mock data and is not connected to the control plane yet.

## Repository layout

| Path | Contents | Status |
|---|---|---|
| [`services/gateway`](services/gateway/) | Go gateway (data plane), standard library only | v0.1.0: single-upstream reverse proxy |
| [`services/control-plane`](services/control-plane/) | Go control plane: Gin, PostgreSQL, sqlc, goose | Login API |
| [`services/ai-service`](services/ai-service/) | Python/FastAPI AI gateway | Planned (v1.x) |
| [`apps/dashboard`](apps/dashboard/) | React management dashboard | UI prototype with mock data |
| [`examples/`](examples/) | Demo upstreams that run behind the gateway: GateMart (Laravel marketplace) and fault-api | Planned |
| [`contracts/`](contracts/), [`infrastructure/`](infrastructure/), [`tests/`](tests/), [`docs/`](docs/) | API contracts, deployment, cross-service tests, architecture docs | Empty placeholders |
| [`openspec/`](openspec/) | Specs of released behavior, and planned or in-progress changes | Active |

The NexusGate core has no PHP dependencies. Demo applications in `examples/` may use any stack and are excluded from GitHub's language statistics.

## What you can run today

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

The control plane provides `POST /api/v1/auth/login` and `GET /api/v1/auth/me`, backed by PostgreSQL. It needs Go 1.27+ and Docker for the database:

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

The architecture below describes the project direction. Today only the gateway (single upstream) and the control plane's login API exist.

```mermaid
flowchart LR
    Client[API clients] --> Gateway[Go gateway]
    Gateway --> Upstream[Upstream APIs]
    Dashboard[React dashboard] --> Control[Go control plane]
    Control --> Postgres[(PostgreSQL)]
    Control --> NATS[NATS JetStream]
    NATS --> Gateway
    Gateway --> Redis[(Redis)]
```

- **Gateway / data plane:** Go standard library HTTP proxy for routing and request handling.
- **Control plane:** Go, Gin, PostgreSQL, and sqlc for managing tenants, routes, keys, and gateway configuration.
- **Planned extensions:** Redis-backed rate limits, NATS-based configuration distribution, OpenTelemetry, and later Python/FastAPI AI and MCP gateway capabilities.

The broader vision, proposed data model, security requirements, and roadmap are in [`NexusGate.md`](NexusGate.md).

## Roadmap

Control-plane password login was built ahead of v0.3.0.

| Milestone | Scope | Status |
|---|---|---|
| v0.1.0 | Go HTTP proxy: one loopback upstream, request limits, timeouts, and tests | Released |
| v0.2.0 | Health and metrics endpoints, multi-route configuration, Docker, demo upstreams (GateMart, fault-api) | Planned |
| v0.3.0 | Control plane with PostgreSQL, route management, and API keys | Login done; rest planned |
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

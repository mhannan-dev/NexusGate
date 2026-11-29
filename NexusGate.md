# NexusGate

> Open-source, self-hosted, cloud-native API, AI and MCP gateway built with Go and Python.

**Document:** Project specification and implementation roadmap  
**Status:** Proposed architecture; implementation and benchmarks pending  
**Target:** Backend, platform, distributed systems and AI infrastructure engineering portfolio

## 1. Vision

Build a lightweight, extensible gateway that provides a unified entry point for APIs and AI services. Demonstrate practical networking, concurrency, distributed configuration, resilience, security, observability and cloud deployment. The project is inspired by Kong, Envoy and Apache APISIX, but does not aim for feature parity.

The initial release must run locally on an Intel Core i7, 16 GB RAM and 1 TB SSD. Cloud hosting and GPU hardware are optional, not prerequisites.

Stack rules:

- The NexusGate core (traffic gateway, management API, dashboard and AI gateway) has no PHP or Laravel dependencies.
- Demo applications under `examples/` may use any stack. They are upstreams that run behind the gateway, never part of it. The reference demo, GateMart, is a Laravel application (see section 9).

### Glossary

| Term | Meaning |
|---|---|
| Organization | A tenant: the company that operates its APIs through NexusGate, for example the GateMart marketplace. |
| User | A person who signs in to the dashboard and manages an organization, with a role through a membership. |
| Consumer | An application or partner that calls the organization's APIs, for example a GateMart vendor's script or the mobile app. Consumers hold API keys and receive limits. |
| Service | A backend capability, such as orders or payments, served by one or more upstreams. |
| Upstream | One running instance of a service: an address the gateway forwards to. |
| Route | A rule that matches host, path and method to a service. |
| Policy | A reusable rule applied to routes in order: authentication, rate limit, IP allowlist, cache. |
| Configuration version | An immutable snapshot of routes, services, policies and key digests that gateways load. |

Users manage the gateway; consumers use it. Keeping the two apart is what lets one organization give each partner its own key, scopes and limits.

## 2. Architecture

``` mermaid
flowchart TD
    Admin[React management dashboard] --> CP[Go / Gin management API]
    CP --> PG[(PostgreSQL)]
    CP --> NATS[NATS JetStream]
    NATS --> G1[Go gateway 1]
    NATS --> G2[Go gateway 2]
    Client[API clients] --> LB[Nginx load balancer]
    LB --> G1
    LB --> G2
    G1 --> Redis[(Redis)]
    G2 --> Redis
    G1 --> Up[Upstream APIs: Go / Python]
    G2 --> Up
    G1 --> AI[Python / FastAPI AI service]
    G2 --> AI
    AI --> Models[Mock or external AI providers]
    G1 --> OT[OpenTelemetry collector]
    G2 --> OT
    CP --> OT
    AI --> OT
    OT --> Obs[Prometheus / Grafana / Jaeger]
```

The diagram represents the target architecture, not the minimum initial deployment.

### Service boundaries

| Service          | Technology                                 | Responsibility                                                              |
|------------------|--------------------------------------------|-----------------------------------------------------------------------------|
| Traffic gateway  | Go, net/http, httputil.ReverseProxy        | Proxying, routing, policy enforcement, load balancing, resilience           |
| Management API | Go, Gin, pgx, sqlc, goose                 | Organizations, users, RBAC, API keys, configuration, audit logs             |
| AI gateway       | Python, FastAPI, Pydantic, HTTPX           | Provider adapters, model routing, usage accounting, optional semantic cache |
| Dashboard        | React, TypeScript, Vite, Tailwind CSS      | Management and operational visibility                                       |
| Persistence      | PostgreSQL                                 | Durable management API state and usage records                               |
| Shared state     | Redis                                      | Distributed quotas and optional response cache                              |
| Messaging        | NATS JetStream                             | Versioned configuration events and asynchronous usage events                |
| Observability    | OpenTelemetry, Prometheus, Grafana, Jaeger | Logs, metrics and traces                                                    |
| Delivery         | Docker Compose, GitHub Actions             | Local development and CI                                                    |
| Later deployment | Kubernetes, Terraform                      | Optional cloud-native deployment                                            |

Use REST and OpenAPI initially. Introduce gRPC only when justified. The traffic gateway uses the Go standard library for HTTP proxying and prometheus/client_golang for metrics, keeping the proxy path explicit; the management API uses Gin for routing, middleware and validation, with hand-written SQL through sqlc. Learn native Go fundamentals alongside Gin. Using Go for both the traffic gateway and the management API keeps tooling, testing and shared configuration types consistent; Python is limited to the later AI gateway.

Management API libraries: Gin (HTTP API), pgx (PostgreSQL driver), sqlc (type-safe queries), goose (migrations), slog (structured logging), golang-jwt (JWT validation), testcontainers-go (integration tests).

### Design decisions to settle before they are built

Each needs an ADR in `docs/adr/` before the milestone that depends on it.

| Decision | Needed by | Current direction |
|---|---|---|
| How API key digests and JWT keys reach gateways without a database call per request | v0.5.0 | Include key digests in the configuration snapshot; cache JWKS with a refresh interval and a stale-while-revalidate fallback; document revocation latency. |
| Where a starting gateway loads its first snapshot | v0.4.0 | NATS JetStream key-value store, so a gateway can start while the management API is down. |
| Redis outage with fail-closed quotas | v0.5.0 | Fail closed only for security-sensitive quotas; fall back to a per-replica token bucket for the rest, and alert. |
| Host routing across organizations | v0.3.0 | Hosts are globally unique, and an organization must prove domain ownership before a route can use a host. |
| Snapshot size as organizations grow | v0.4.0 | Start with full snapshots; move to per-organization deltas when measured size requires it. |
| Long-lived AI streams and the 30 s idle timeout | v1.x | Per-route idle timeout; streaming AI routes get a longer limit or server heartbeats. |
| Stateful MCP sessions behind round-robin balancing | v1.x | Session affinity on the `Mcp-Session-Id` header. |

## 3. Functional requirements

| Priority | Capability          | Acceptance criteria                                                                         |
|----------|---------------------|---------------------------------------------------------------------------------------------|
| P0       | Reverse proxy       | Forward method, path, query, allowed headers and streamed body; preserve response status    |
| P0       | Dynamic routing     | Match host, path and method; reject ambiguous rules; publish changes without restart        |
| P0       | Authentication      | Validate API keys and JWTs; reject expired or invalid credentials                           |
| P0       | Authorization       | Enforce organization-scoped roles and route permissions                                     |
| P0       | Rate limiting       | Atomic Redis-backed token bucket shared across gateway replicas; return 429 and Retry-After |
| P0       | Load balancing      | Round robin across healthy upstreams; bounded timeouts                                      |
| P0       | Health checks       | Readiness and liveness endpoints; remove unhealthy upstreams and restore on recovery        |
| P0       | Configuration       | Validate versioned snapshots; retain last known good configuration                          |
| P1       | Resilience          | Circuit breaker, bounded retries for safe/idempotent requests, connection pooling           |
| P1       | Dashboard           | CRUD routes, services, policies, credentials; view traffic and errors                       |
| P1       | Audit and telemetry | Trace requests, record administrative changes, redact secrets                               |
| P1       | Caching             | Explicit opt-in, tenant-aware cache keys and bounded TTL                                    |
| P2       | AI gateway          | Provider adapters, streaming, model allowlists, quotas and token accounting                 |
| P2       | MCP gateway         | Authorized tool discovery and invocation through approved MCP servers                       |
| P2       | Advanced deployment | Kubernetes manifests, configuration rollback, optional gRPC and WebSocket support           |

## 4. Request lifecycle

1.  Receive request and assign or validate a correlation ID.
2.  Enforce header/body size and timeout limits.
3.  Match route against an immutable configuration snapshot.
4.  Authenticate and authorize the caller.
5.  Apply tenant and route rate limits.
6.  Select a healthy upstream and enforce circuit-breaker policy.
7.  Stream the request and response with backpressure.
8.  Record latency, status and usage without logging credentials or sensitive payloads.

Do not query PostgreSQL on every proxied request. Keep validated routing configuration in memory. Define explicit fail-open/fail-closed policies for Redis failures; security-sensitive quotas should fail closed by default.

## 5. Configuration distribution

The management API owns configuration writes. Commit configuration and an outbox record in one database transaction. A publisher sends versioned events to NATS. Gateway replicas fetch or receive validated snapshots, reject stale versions, and atomically replace active configuration. On reconnect, reconcile against the latest authoritative version. Persist a last-known-good snapshot where appropriate; a fresh gateway without valid configuration must not report readiness. Document credential revocation latency during management API outages.

## 6. Data model

| Entity          | Key fields                                                                      |
|-----------------|---------------------------------------------------------------------------------|
| organizations   | id, name, status                                                                |
| users           | id, email, name, password_hash, status, identity_subject, last_login_at         |
| memberships     | organization_id, user_id, role                                                  |
| consumers       | id, organization_id, name, status                                               |
| services        | id, organization_id, name, protocol                                             |
| upstreams       | id, service_id, URL, weight, enabled                                            |
| routes          | id, organization_id, service_id, host, path, methods, priority, strip_prefix, timeout_ms, enabled |
| api_keys        | id, organization_id, consumer_id, name, prefix, digest, scopes, expires_at, revoked_at |
| policies        | id, organization_id, type, configuration (JSON, versioned by type), fail_mode   |
| route_policies  | route_id, policy_id, position (execution order)                                 |
| config_versions | id, version, checksum, snapshot (the full published configuration), created_by  |
| outbox_events   | id, type, payload, created_at, published_at                                     |
| audit_logs      | id, organization_id, actor_id, action, resource_type, resource_id, request_id, before, after |
| ai_providers    | id, organization_id, provider, secret_reference                                 |
| ai_usage        | request_id (unique), organization_id, consumer_id, model, input_tokens, output_tokens, estimated_cost |

Every table also has `created_at` and, where rows change, `updated_at`. A consumer is an application or partner that calls the organization's APIs (see the glossary in section 1).

Use foreign keys, tenant-scoped unique constraints, migrations and appropriate indexes. Store API key digests rather than plaintext keys. Store provider secrets separately from ordinary configuration.

Rules the model must enforce:

- **Consumers own API keys and receive limits.** Rate limits, quotas and scopes apply per consumer, so one consumer's traffic cannot exhaust another's (the GateMart "noisy vendor" scenario).
- **Usage events are idempotent.** `ai_usage.request_id` is unique, so a redelivered event is ignored instead of billed twice.
- **History is never deleted by cascade.** Audit logs, usage records and published configuration versions use restrictive foreign keys; removing a consumer or route disables it rather than deleting its history.
- **A published version is immutable.** `config_versions.snapshot` is exactly what gateways received; a rollback publishes an older snapshot as a new version.
- **Audit records are append-only** and store the before and after state of the changed resource, with secrets redacted.

## 7. Proposed API contracts

| Method       | Endpoint                | Purpose                            |
|--------------|-------------------------|------------------------------------|
| GET          | /health/live            | Process health                     |
| GET          | /health/ready           | Dependency/configuration readiness |
| POST         | /api/v1/auth/login      | Dashboard password login (JWT)     |
| GET          | /api/v1/auth/me         | Current signed-in user             |
| GET/POST     | /api/v1/organizations   | Organization management            |
| GET/POST     | /api/v1/services        | Service registry                   |
| PATCH/DELETE | /api/v1/services/{id}   | Update or remove service           |
| GET/POST     | /api/v1/services/{id}/upstreams | Register upstreams for a service |
| PATCH/DELETE | /api/v1/upstreams/{id}  | Change weight, enable or remove    |
| GET/POST     | /api/v1/routes          | Route management                   |
| PATCH/DELETE | /api/v1/routes/{id}     | Update or remove route             |
| GET/POST     | /api/v1/consumers       | Applications and partners that call APIs |
| PATCH        | /api/v1/consumers/{id}  | Rename, disable or change limits   |
| GET/POST     | /api/v1/api-keys        | List metadata or issue a key for a consumer |
| DELETE       | /api/v1/api-keys/{id}   | Revoke key                         |
| GET/POST     | /api/v1/policies        | Policy management                  |
| PATCH/DELETE | /api/v1/policies/{id}   | Update or remove policy            |
| POST         | /api/v1/config/publish  | Publish validated configuration    |
| GET          | /api/v1/config/versions | Configuration history              |
| GET          | /api/v1/audit-logs      | Tenant-scoped audit records        |
| POST         | /v1/chat/completions    | Proposed AI-compatible interface   |
| GET          | /api/v1/ai/usage        | AI usage reporting                 |
| GET          | /metrics                | Gateway Prometheus metrics (loopback or protected) |

Upstream registration validates destinations against the SSRF rules in section 8. Management endpoints belong to the management API; public proxy traffic belongs to the traffic gateway. Define schemas, pagination, error responses and authorization rules in OpenAPI before implementation.

## 8. Security requirements

- Use a standards-based identity provider or verified JWT issuer; validate signature, issuer, audience and expiry.
- Apply least privilege, tenant isolation and explicit authorization on every management operation.
- Protect upstream registration against SSRF: approved destinations, DNS/IP validation, redirect restrictions and network egress controls. Local demo destinations must be explicitly allowed.
- Strip hop-by-hop headers, sanitize forwarding headers and avoid trusting arbitrary client-supplied identity headers.
- Use TLS in deployed environments, secure secret storage and credential rotation; never commit secrets.
- Enforce request size, concurrency and timeout limits. Retry only when safe; avoid retry storms.
- Redact sensitive logs, restrict metrics access and avoid high-cardinality labels.
- For AI/MCP, enforce tool and provider allowlists, tenant-scoped credentials, usage limits and explicit approval for consequential tool actions. Do not treat model output as authorization.
- Run dependency scanning, secret scanning and automated authorization/isolation tests in CI.

## 9. Repository layout

``` text
nexusgate/
├── services/
│   ├── gateway/             # Go (standard library, prometheus/client_golang)
│   │   ├── cmd/gateway/
│   │   ├── internal/{proxy,routing,policy,config,telemetry}/
│   │   ├── go.mod
│   │   └── Dockerfile
│   ├── management-api/       # Go + Gin
│   │   ├── cmd/management-api/
│   │   ├── internal/{auth,organizations,routes,apikeys,policies,audit,outbox}/
│   │   ├── db/{migrations,queries}/
│   │   ├── sqlc.yaml
│   │   ├── go.mod
│   │   └── Dockerfile
│   └── ai-service/          # Python + FastAPI
│       ├── app/{api,providers,routing,usage,core}/
│       ├── tests/
│       ├── pyproject.toml
│       └── Dockerfile
├── apps/dashboard/          # React + TypeScript
├── examples/
│   ├── gatemart/            # Demo upstream: Laravel multivendor marketplace
│   └── fault-api/           # Demo upstream: Go service with delay and failure switches
├── contracts/{openapi,events,protobuf}/
├── infrastructure/{docker,monitoring,kubernetes,terraform}/
├── tests/{integration,performance,resilience,security}/
├── docs/{architecture,adr,benchmarks,runbooks}/
├── .github/workflows/
├── go.work
├── compose.yml
├── .env.example
├── Makefile
├── LICENSE
└── README.md
```

Give each Go service its own module and link them with a `go.work` workspace for local development. Keep each service a modular monolith built from `internal/` packages; extract a shared module (for example, configuration snapshot types) only when boundaries become clear.

### Demo applications

Demo applications give the gateway realistic traffic to route, limit and observe. They live in `examples/` and follow these rules:

- They are upstreams. The gateway never imports their code, and they may use any stack.
- They are excluded from GitHub's language statistics (`examples/** linguist-vendored` in `.gitattributes`), so the repository is reported as a Go and TypeScript project.
- Each has its own CI job, which runs only when its directory changes.
- They use seeded, synthetic data only. No real customer data, credentials or production backups.

**GateMart** (`examples/gatemart/`) is a deliberately small multivendor marketplace built with Laravel, Filament, Sanctum and the Laravel AI SDK. It exists to demonstrate gateway features with believable traffic:

| Gateway feature | GateMart scenario |
|-----------------|-------------------|
| Per-consumer API keys and scopes | Each vendor has its own token, limited to its own catalog |
| Per-consumer rate limits | One vendor bulk-uploads products and receives `429`; other vendors are unaffected |
| Response caching | Public product listing |
| Strict limits and fail-closed policy | Checkout and payment endpoints |
| AI gateway (v1.x) | GateMart's AI calls are routed through NexusGate by pointing the SDK's OpenAI-compatible URL at the gateway |

GateMart scope is limited to vendor and product management (Filament admin and vendor panels), a simulated checkout, a vendor and customer API, and three AI features: product description generation, semantic product search, and a shopping assistant. Real payments, payouts, shipping, coupons and reviews are out of scope. Local models through Ollama keep the demo free of paid API keys.

**fault-api** (`examples/fault-api/`) is a small Go service whose responses can be delayed or failed on request (for example `?delay=3s` or `?fail=50`). It drives timeout, retry and circuit-breaker demonstrations that a real application cannot reproduce on demand.

## 10. Local development plan

Hardware: Core i7 (generation unspecified), 16 GB RAM, 1 TB SSD (free space unspecified). Assume Windows with WSL2 or native Linux. Reserve roughly 60–100 GB free disk for builds and images if available.

| Workload                          | Planning budget |
|-----------------------------------|----------------:|
| OS, browser, editor               |            6 GB |
| WSL/Docker overhead               |            1 GB |
| Traffic gateway, management API, demo APIs |            2 GB |
| PostgreSQL, Redis, NATS           |          1.5 GB |
| Dashboard and mock AI service     |            1 GB |
| Optional monitoring               |          1.5 GB |
| Headroom                          |            3 GB |
| Total                             |           16 GB |

These are estimates, not measurements. Container builds and load testing can exceed them. Start with a gateway and one demo API; add dependencies incrementally. Use Compose profiles for monitoring and AI. On Windows, an initial WSL memory cap of 8 GB is reasonable; adjust after measurement. No local LLM is required.

Proposed local ports: traffic gateway 8080, management API 8081, dashboard 3000, AI gateway 8000, GateMart 8010, fault-api 9100, Grafana 3001, Prometheus 9090. Keep databases and messaging internal by default; bind development management ports to loopback.

After implementation, intended commands:

``` bash
cp .env.example .env
docker compose up -d --build
docker compose ps
docker stats
# With the monitoring profile configured:
docker compose --profile monitoring up -d
# With replica-safe port configuration and a load balancer:
docker compose up -d --scale gateway=2
```

These commands are a proposed interface, not a working installation: the repository and Compose file have not yet been implemented.

## 11. Implementation roadmap (24 weeks)

| Weeks | Deliverable                          | Exit criteria                                                 |
|-------|--------------------------------------|---------------------------------------------------------------|
| 1–2   | Go fundamentals and HTTP proxy       | One local upstream, integration tests                         |
| 3–4   | Routing and streaming                | Multiple routes, limits, timeout tests                        |
| 5–8   | Gin management API               | PostgreSQL migrations, route CRUD, auth, tenant isolation     |
| 9–10  | Configuration distribution           | Two replicas, version updates, outage recovery                |
| 11–12 | Redis rate limits and load balancing | Shared quota and healthy upstream selection                   |
| 13–14 | Resilience                           | Circuit breaker, bounded retries, failure tests               |
| 15–16 | React dashboard                      | Manage routes, keys, policies and view metrics                |
| 17–18 | Observability                        | Traces across services, dashboards and runbooks               |
| 19–21 | FastAPI AI gateway                   | Mock provider, streaming, model policies, usage accounting    |
| 22    | Optional MCP prototype               | Approved tools and authorization tests                        |
| 23–24 | Release hardening                    | CI, security review, benchmark report, demo and documentation |

Assumes part-time development and learning; scope may need reduction. Release the traditional gateway MVP before adding AI/MCP. Kubernetes and Terraform are stretch goals.

### Release plan

Ship the roadmap as small, tagged releases so that every stage is usable and reviewable on its own.

| Version | Scope                                                                    |
|---------|--------------------------------------------------------------------------|
| v0.1.0  | Go HTTP proxy MVP: one loopback upstream, limits, timeouts               |
| v0.2.0  | Health and `/metrics` endpoints, file-based multi-route config, Docker; fault-api and GateMart demo upstreams |
| v0.3.0  | Gin management API: PostgreSQL, route CRUD, API keys, tenant isolation (password login was built early) |
| v0.4.0  | Configuration distribution over NATS, two gateway replicas               |
| v0.5.0  | Gateway authentication (API keys, JWT) and Redis rate limiting           |
| v0.6.0  | Load balancing, upstream health checks, circuit breaker, bounded retries |
| v0.7.0  | OpenTelemetry tracing, Prometheus metrics, Grafana dashboards            |
| v0.8.0  | React dashboard (read-only first)                                        |
| v0.9.0  | Security hardening, threat model, benchmark report                       |
| v1.0.0  | Stable gateway release with demo                                         |
| v1.x    | Python/FastAPI AI gateway, then MCP prototype                            |

Versioning follows Semantic Versioning. While the version is below 1.0, minor releases may contain breaking changes, and patch releases contain fixes only.

Each release goes through the same steps:

1.  Plan the scope as one or more OpenSpec changes.
2.  Implement on a feature branch and merge through a pull request with green CI.
3.  Archive the completed OpenSpec changes.
4.  Update `CHANGELOG.md`, the README, and any ADRs.
5.  Tag `vX.Y.Z` on `main` and publish a GitHub Release with notes and demo evidence (output, screenshots or benchmark results).

Release artifacts (GoReleaser binaries, container images on GitHub Container Registry) start with v0.2.0.

## 12. Testing and performance engineering

Use Go testing with the race detector (`go test -race`), Python pytest, Testcontainers where appropriate, and k6 for local load tests. Test routing, streaming, tenant isolation, malformed requests, configuration updates, rate limits, upstream outages, Redis outages, credential revocation and AI usage deduplication.

Benchmark direct upstream versus proxied requests with identical payloads and settings. Record CPU model, RAM, OS, release build, concurrency, duration, throughput, p50/p95/p99 latency, errors and memory. Repeat runs and publish scripts. Start at low concurrency and increase while monitoring your own local services.

Stretch targets: 10,000 requests/s on a lightweight workload, under 10 ms p99 added gateway latency, 80% core-module test coverage. These are hypotheses, not promises or achieved results. Prioritize correctness and reproducibility over impressive numbers. A single PC cannot validate real multi-host or multi-region behavior.

## 13. CI/CD and release checklist

- [ ] Format, lint and test both backend languages (Go with gofmt, go vet and golangci-lint; Python) and the frontend.
- [ ] Build reproducible container images; scan dependencies and secrets.
- [ ] Run integration and tenant-isolation tests against Compose.
- [ ] Publish versioned API contracts and configuration schema.
- [ ] Document setup, migration, backup and rollback procedures.
- [ ] Provide architecture diagrams, ADRs and threat model.
- [ ] Publish measured benchmarks and failure-recovery demonstrations.
- [ ] Record a short demo and provide screenshots with synthetic data.
- [x] Select a license: Apache-2.0 (`LICENSE`); re-check dependency licenses before each release.

## 14. Portfolio positioning

Target roles: backend software engineer, Go engineer, platform engineer, cloud-native engineer and AI infrastructure engineer. Emphasize transferable skills rather than framework names alone. This project is not a guarantee of employment or proven commercial demand.

Suggested resume bullet after implementation (replace placeholders with measured results):

> Designed and implemented a distributed API gateway using Go, Gin and Python/FastAPI, featuring versioned configuration, tenant isolation, distributed rate limiting and observable failover; measured \[throughput\] and \[p99 latency\] under documented test conditions.

## 15. Official references

- Go: https://go.dev/learn/
- Gin: https://gin-gonic.com/docs/
- sqlc: https://docs.sqlc.dev/
- pgx: https://github.com/jackc/pgx
- goose: https://github.com/pressly/goose
- FastAPI: https://fastapi.tiangolo.com/
- Docker Compose: https://docs.docker.com/compose/
- NATS: https://docs.nats.io/
- OpenTelemetry: https://opentelemetry.io/docs/
- k6: https://grafana.com/docs/k6/
- MCP: https://modelcontextprotocol.io/

## 16. Definition of success

A reviewer can clone the repository, run the documented local setup, register an upstream, issue a scoped key, send requests through the gateway, observe shared rate limits across replicas, simulate an upstream failure, inspect telemetry and reproduce the benchmark. The AI extension works with a mock provider without paid credentials. Every claimed feature has tests or a documented demonstration.

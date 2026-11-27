# NexusGate

A self-hosted API gateway with a Go data plane and control plane, built to explore routing, distributed configuration, rate limiting, resilience and observability. AI and MCP gateway features are planned after the core gateway is complete.

> **Status: early development.** No release has been published yet. The first release, v0.1.0, is in progress: a loopback-only HTTP reverse proxy. Everything below "Planned" describes intended work, not working features.

## Architecture

```mermaid
flowchart LR
    Client[API clients] --> GW[Go gateway<br/>data plane]
    GW --> Up[Upstream services]
    CP[Go / Gin control plane] -->|versioned config| NATS[NATS JetStream]
    NATS --> GW
    CP --> PG[(PostgreSQL)]
    GW --> Redis[(Redis<br/>rate limits)]
```

- **Data plane:** a Go reverse proxy built on the standard library. It routes from an in-memory configuration snapshot and never queries the database per request.
- **Control plane:** a Go service built with Gin, PostgreSQL and sqlc that manages tenants, routes and API keys, and publishes versioned configuration.
- **Later:** a Python/FastAPI AI gateway, a React dashboard, and OpenTelemetry-based observability.

The full specification, including requirements, data model, security rules and roadmap, is in [NexusGate.md](NexusGate.md).

## Roadmap

| Version | Scope                                                       | Status      |
|---------|-------------------------------------------------------------|-------------|
| v0.1.0  | Go HTTP proxy MVP: one loopback upstream, limits, timeouts  | In progress |
| v0.2.0  | Health and metrics endpoints, multi-route config, Docker    | Planned     |
| v0.3.0  | Control plane: PostgreSQL, route CRUD, API keys             | Planned     |
| v0.4.0  | Configuration distribution over NATS, two replicas          | Planned     |
| v0.5.0  | Authentication and Redis rate limiting                      | Planned     |
| v0.6.0  | Load balancing, health checks, circuit breaker, retries     | Planned     |
| v0.7.0  | Tracing, metrics and Grafana dashboards                     | Planned     |
| v0.8.0  | Dashboard                                                   | Planned     |
| v0.9.0  | Security hardening and benchmark report                     | Planned     |
| v1.0.0  | Stable gateway release                                      | Planned     |

Release notes are in [CHANGELOG.md](CHANGELOG.md).

## How the work is planned

Each feature starts as an [OpenSpec](https://github.com/Fission-AI/OpenSpec) change that holds a proposal, testable requirements, a design with its trade-offs, and a task list. Changes in progress are in [openspec/changes/](openspec/changes/). The current one is [add-go-http-proxy-mvp](openspec/changes/add-go-http-proxy-mvp/).

## Development

Requirements: Go 1.27 or newer, and golangci-lint v2.

Run and test instructions will be added with v0.1.0.

## License

Licensed under the [Apache License 2.0](LICENSE).

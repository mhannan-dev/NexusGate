# Proposal

## Why

Nothing outside the gateway can tell whether it is alive, ready for traffic, or healthy under load. Docker and Compose need health endpoints for their health checks, and the v0.2.0 benchmarks and the v0.7.0 Grafana dashboards need request counts, latency and upstream errors.

## What Changes

- A separate admin listener (`NEXUSGATE_ADMIN_ADDR`, default `127.0.0.1:9901`) serves `/health/live`, `/health/ready` and `/metrics`, so these paths never collide with routes and are not exposed through the traffic port.
- `/health/live` answers while the process runs; `/health/ready` answers `200` once the route table is loaded and the traffic listener is accepting, and `503` while shutting down.
- `/metrics` exposes Prometheus metrics for requests, latency, in-flight requests and upstream errors, labelled by route id and status class only, so label cardinality stays bounded.
- The gateway gains its first third-party dependency, `github.com/prometheus/client_golang`, as chosen by the owner.

## Capabilities

### New Capabilities

- `gateway-observability`: Liveness, readiness and Prometheus metrics for the gateway.

### Modified Capabilities

None.

## Impact

- `services/gateway`: new `internal/telemetry` and `internal/admin` packages, instrumentation in `internal/proxy`, `cmd/gateway` wiring, tests and README.
- Depends on `add-gateway-route-config` for route ids in metric labels; the admin listener and health endpoints do not.
- `AGENTS.md`, `NexusGate.md` and `openspec/config.yaml` no longer describe the gateway as standard-library only.

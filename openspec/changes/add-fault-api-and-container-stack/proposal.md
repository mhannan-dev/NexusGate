# Proposal

## Why

v0.2.0 promises a reviewer can start NexusGate with one command and watch it handle real failures. Today each service is started by hand, and no upstream can produce slow, failing or streaming responses on demand, so timeouts, `502`/`504` mapping and streaming cannot be demonstrated.

## What Changes

- Add `fault-api` (`examples/fault-api`), a small Go demo upstream whose responses can be delayed, failed, given a fixed status or streamed through query parameters.
- Add multi-stage Dockerfiles for the gateway, the management-api and fault-api that run as non-root users.
- Extend `compose.yml` with a `stack` profile that starts PostgreSQL, the management-api (migrated), the gateway (with a route file pointing at fault-api) and fault-api, each with a health check.
- Every published port stays on the host's `127.0.0.1`.

## Capabilities

### New Capabilities

- `fault-api`: A demo upstream that produces delays, failures, chosen statuses and streams on request.
- `local-dev-stack`: Starting the whole system locally with Docker Compose, safely.

### Modified Capabilities

- `control-plane-auth`: "Listen only on loopback" gains an explicit opt-in (`NEXUSGATE_ALLOW_CONTAINER_BIND=true`) that allows an all-interfaces address inside a container; specific non-loopback addresses stay refused.

## Impact

- New `examples/fault-api` Go module (added to `go.work`), excluded from language statistics like other examples.
- New Dockerfiles in `services/gateway`, `services/management-api` and `examples/fault-api`; `compose.yml` gains services under a profile, so `docker compose up -d postgres` keeps working unchanged.
- Depends on `add-gateway-route-config` (route file, configurable listen address), `add-gateway-health-and-metrics` (health endpoints for Compose health checks) and the merged `rename-management-api-service` change.
- CI gains a job that builds the three images.

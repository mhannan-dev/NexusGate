# Design

## Context

See proposal.md for motivation and the two spec deltas for behavior. `compose.yml` currently defines only PostgreSQL, bound to `127.0.0.1:${NEXUSGATE_POSTGRES_PORT:-55432}` with a configurable project name so parallel agents get separate databases. The control plane is being renamed to `services/management-api` (change `rename-management-api-service`); this design uses the new name.

## Goals / Non-Goals

**Goals:**
- One command brings up a working, healthy system on a laptop.
- An upstream that can fail on demand, for demos, benchmarks and the v0.6.0 resilience work.

**Non-Goals:**
- GateMart in the stack (it joins once its own change is complete), the dashboard container, Prometheus and Grafana (v0.7.0), production images or orchestration.

## Decisions

- **fault-api as a separate Go module in `examples/fault-api`.** Standard library only, `cmd/fault-api` plus a handler package, listening on `FAULT_API_ADDR` (default `127.0.0.1:9100`). Randomness for `fail` uses `math/rand/v2`; `fail=0` and `fail=100` are deterministic so tests and demos are reliable. Alternative: a generic tool such as httpbin. Rejected because it cannot hold a stream silent to show the idle timeout, and an owned example is part of the portfolio.

- **Images.** Multi-stage builds: `golang:1.27.4` builds a static binary (`CGO_ENABLED=0`, `-trimpath`), and `gcr.io/distroless/static-debian12:nonroot` runs it. The management-api image runs `migrate` then `serve` through two Compose services (a one-shot `management-api-migrate` and the long-running `management-api`), so migrations finish before the API starts. Alternative: Alpine runtime images. Rejected: distroless has no shell or package manager to exploit, and `nonroot` is built in.

- **Health checks without a shell.** Distroless has no `curl`, so each binary gains a `healthcheck` subcommand that requests its own health endpoint and exits 0 or 1 (`gateway healthcheck` calls the admin `/health/ready`; `fault-api healthcheck` calls `/healthz`; the management-api calls `/health/live`). Alternative: a debug image with `curl`. Rejected because it adds attack surface for one probe.

- **Compose profile.** New services sit under `profiles: ["stack"]`, so the existing `docker compose up -d postgres` workflow and the per-agent `COMPOSE_PROJECT_NAME` isolation are unchanged. Host ports reuse the existing variables with loopback bindings: gateway `127.0.0.1:${NEXUSGATE_GATEWAY_PORT:-8080}`, management-api `127.0.0.1:${NEXUSGATE_CP_PORT:-8081}`, fault-api `127.0.0.1:${FAULT_API_PORT:-9100}`. The gateway's admin port is not published.

- **Inside containers** services listen on `0.0.0.0` (`NEXUSGATE_LISTEN_ADDR`, `FAULT_API_ADDR`). The management-api's loopback-only rule needs an explicit, documented exception for containers: `NEXUSGATE_CP_ADDR` accepts `0.0.0.0` only when `NEXUSGATE_ALLOW_CONTAINER_BIND=true` is also set, which only the Compose file sets.

- **Gateway route file** at `infrastructure/docker/gateway-routes.json`, mounted read-only: prefix `/demo` with `strip_prefix` true to `http://fault-api:9100`.

- **Secrets.** The management-api's `NEXUSGATE_JWT_SECRET` comes from the developer's `.env` (Compose fails clearly when it is missing); nothing secret is written into `compose.yml` or images.

- **CI.** A job builds the three images with `docker build` to catch Dockerfile errors. Running the full stack in CI is deferred to keep CI fast.

## Risks / Trade-offs

- [Container bind exception in the management-api] → It requires two variables together and is used only by Compose; the loopback default is unchanged and covered by tests.
- [Memory on a 16 GB laptop] → Four small Go containers plus PostgreSQL; measured with `docker stats` and recorded in the README.
- [Depends on three other changes] → Tasks state their dependencies; fault-api and its Dockerfile can be built first.

## Migration Plan

Additive. Existing PostgreSQL-only usage is unchanged because the new services are behind a profile.

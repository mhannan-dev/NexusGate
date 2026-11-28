# Tasks

## 1. fault-api

- [ ] 1.1 Create the `examples/fault-api` Go module (standard library only), add it to `go.work`, and implement echo, `delay`, `fail`, `status`, `stream`/`interval`, parameter validation and `/healthz`, with a `healthcheck` subcommand. Verify with `httptest` tests for every scenario in the fault-api spec, using short durations, and gofmt, go vet, golangci-lint and `go test -race`.
- [ ] 1.2 Add `examples/fault-api/README.md` with each parameter and a `curl` example. Verify each command works against a locally running fault-api.

## 2. Images

- [ ] 2.1 Add multi-stage Dockerfiles for fault-api, the gateway and the management-api (distroless `nonroot` runtime, static binaries, `-trimpath`), and `healthcheck` subcommands for the gateway (admin `/health/ready`) and the management-api (`/health/live`). Requires `add-gateway-health-and-metrics` 1.1 and the merged management-api rename. Verify each image builds and that `docker run --rm <image> healthcheck` against a running container exits 0, and that the container user is not root.
- [ ] 2.2 Add the management-api container bind exception (`NEXUSGATE_CP_ADDR=0.0.0.0:...` only with `NEXUSGATE_ALLOW_CONTAINER_BIND=true`). Verify with config tests for each scenario of the MODIFIED "Listen only on loopback" requirement: `0.0.0.0` refused without the flag, accepted with it, and a specific non-loopback IP refused even with it.

## 3. Compose Stack

- [ ] 3.1 Add the `stack` profile to `compose.yml` (migrate one-shot, management-api, gateway with `infrastructure/docker/gateway-routes.json`, fault-api), loopback-only published ports, health checks and `.env.example` entries. Requires `add-gateway-route-config` 2.2. Verify that `docker compose --profile stack up -d --wait` reports all services healthy, that `docker compose up -d postgres` alone still works, and that `docker compose config` shows no port published on `0.0.0.0`.
- [ ] 3.2 Verify the demo flow end to end: `/demo/orders` returns `200` from fault-api, `?delay=40s` returns `504`, `?fail=100` returns fault-api's `500` through the gateway, and the published ports refuse connections on the host's LAN address. Record `docker stats` memory for the running stack in the root README.
- [ ] 3.3 Add a CI job that builds the three images. Verify it passes on GitHub Actions.

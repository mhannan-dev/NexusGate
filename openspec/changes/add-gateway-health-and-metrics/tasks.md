# Tasks

## 1. Admin Listener and Health

- [x] 1.1 Add `internal/admin` with the admin `http.Server`, `/health/live` and `/health/ready` backed by an atomic readiness flag, and `NEXUSGATE_ADMIN_ADDR` with its default and validation (including rejecting the traffic address). Wire it in `cmd/gateway` so readiness turns false before shutdown drains. Verify with tests for every scenario in the liveness, readiness and admin-listener requirements, including `/metrics` returning `404` on the traffic listener.

## 2. Metrics

- [x] 2.1 Add `prometheus/client_golang` and `internal/telemetry` with a dedicated registry, the four gateway metrics, runtime and process collectors, and `/metrics` on the admin listener. Verify with a test that scrapes `/metrics` and finds every metric name.
- [x] 2.2 Instrument the proxy: the request wrapper with a status-capturing, flush-preserving `ResponseWriter`, route ids from routing (`unmatched` when none), method and status-class normalization, and upstream-error kinds from the error handler and idle watcher. Requires `add-gateway-route-config` task 2.1. Verify with tests for each metric scenario, the bounded-label scenarios (1,000 paths, method `FOO`), and that the existing streaming test still delivers the first chunk early.

## 3. Documentation and Checks

- [x] 3.1 Document the admin listener, endpoints and metric names in `services/gateway/README.md`, with a `curl` example for each endpoint. Update `AGENTS.md`, `NexusGate.md` and `openspec/config.yaml` where they describe the gateway as standard-library only. Verify each documented command works.
- [ ] 3.2 Run gofmt, go vet, golangci-lint, `go test -race` and govulncheck for `services/gateway`, and `openspec validate --all --strict`. Verify all pass.

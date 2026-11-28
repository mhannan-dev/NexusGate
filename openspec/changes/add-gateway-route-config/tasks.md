# Tasks

## 1. Route Table

- [ ] 1.1 Add `internal/routing` with the route file types and a loader that uses `DisallowUnknownFields`, plus validation of ids, prefixes, methods and upstreams. Verify with table-driven tests for every scenario in the spec's "Load the route table" and "Validate route definitions" requirements, including a container-name upstream and each rejected upstream form.
- [ ] 1.2 Build the immutable `Table` with host groups, prefix and priority ordering, and the ambiguity check. Verify with tests for segment-boundary matching, longest prefix, host-specific versus any-host routes, method filters and both ambiguity scenarios.

## 2. Proxy Wiring

- [ ] 2.1 Replace the `/proxy/` prefix and single upstream in `internal/proxy` with table lookup, per-route `Rewrite` (scheme and host from the route) and `strip_prefix`. Keep the dot-segment check before matching. Verify with `httptest` integration tests for the forwarding and unmatched-request scenarios, and confirm the existing header, body, timeout, redirect and streaming tests still pass against routed upstreams.
- [ ] 2.2 Replace `NEXUSGATE_UPSTREAM_URL` with `NEXUSGATE_CONFIG` and add `NEXUSGATE_LISTEN_ADDR` in `internal/config` and `cmd/gateway`. Verify that a missing or invalid config file or listen address exits with a clear error, and that the default listener is `127.0.0.1:8080`.
- [ ] 2.3 Add `BenchmarkRouteLookup` for a table of 50 routes. Verify it reports zero allocations per lookup.

## 3. Documentation and Checks

- [ ] 3.1 Update `services/gateway/README.md`: the route file format with an example, the one-route file that reproduces v0.1.0, `NEXUSGATE_LISTEN_ADDR`, and a smoke test with two upstreams. Verify each documented command works as written.
- [ ] 3.2 Run gofmt, go vet, golangci-lint, `go test -race` and govulncheck for `services/gateway`, and `openspec validate --all --strict`. Verify all pass.

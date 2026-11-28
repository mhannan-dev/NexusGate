# Tasks

## 1. Module Foundation

- [x] 1.1 Create the Go module at `services/gateway/` with `cmd/gateway/`, `internal/config/`, and `internal/proxy/` packages, and add a root `go.work` that lists `./services/gateway`. Verify that `go build ./services/gateway/...` and `go vet ./services/gateway/...` succeed from the repository root through the workspace. (The repository root is not a module, so `./...` matches nothing there.)
- [x] 1.2 Implement upstream validation in `internal/config` for `NEXUSGATE_UPSTREAM_URL`. Verify with table-driven unit tests that it accepts `http://127.0.0.1:9000`, `http://127.0.0.2:9000`, `http://[::1]:9000`, and a trailing `/`, and that it rejects a missing value, `localhost`, a non-loopback IP, `https`, a missing port, a path, a query, a fragment, and user information, each with a clear error message.
- [x] 1.3 Wire `cmd/gateway/main.go` to load the configuration, exit non-zero with the configuration error on failure, and serve the proxy handler on `127.0.0.1:8080` with `ReadHeaderTimeout` 5 s and `IdleTimeout` 60 s. Verify that running it without the variable prints the error and exits, and that running it with a valid value listens on `127.0.0.1:8080`.

## 2. Request Forwarding

- [ ] 2.1 Implement the proxy handler with an options struct and `ReverseProxy.Rewrite`. It handles the `/proxy/` prefix (`404` otherwise), rejects dot segments including encoded ones with `400`, and preserves method, path encoding, and raw query. Verify with `httptest` integration tests covering every scenario in the spec's forwarding, path-rejection, and dot-segment requirements, and assert that the upstream receives no request for each rejection.
- [ ] 2.2 Add the 1 MiB request-body limit, combining an early `Content-Length` check with a `MaxBytesReader` buffer, and the 30 s body read deadline that maps to `408`. Verify with integration tests for a 512 KiB body forwarded intact, a declared oversized body, a chunked oversized body, and a slow body using a millisecond test timeout. Each rejection test must also assert that the upstream was not called.
- [ ] 2.3 Configure header relay and streaming with `FlushInterval: -1`, and confirm that inbound `X-Forwarded-*` and `Forwarded` headers are not passed upstream. Verify with integration tests for request and response hop-by-hop and `Connection`-listed header removal, status and body relay, a `302` relayed without the gateway contacting the `Location` target, and a first chunk that reaches the client while the upstream is still paused.

## 3. Upstream Failure Handling

- [ ] 3.1 Configure the transport with a 5 s dial timeout and a 30 s `ResponseHeaderTimeout`, and add an `ErrorHandler` that maps timeouts to `504` and other transport errors to `502` with `slog` logging that includes no secrets. Verify with integration tests for a closed upstream port (`502`) and an upstream that delays headers past a millisecond test timeout (`504`).
- [ ] 3.2 Add the upstream body idle timeout through a per-request cancelable context and a `ModifyResponse` body wrapper. Verify with integration tests that a stream whose chunks arrive faster than the idle timeout completes even when its total duration exceeds the timeout, and that a stream that goes quiet is terminated without a second status line.

## 4. Documentation and Checks

- [ ] 4.1 Write `services/gateway/README.md` covering the loopback-only scope, the `NEXUSGATE_UPSTREAM_URL` rules, the run command (`go run ./services/gateway/cmd/gateway`), and a smoke test using a local upstream and `curl`. Verify that each documented command works as written on the local machine.
- [ ] 4.2 Run the full gateway checks from the repository root. Verify that `gofmt -l services/gateway` prints nothing and that `go vet ./services/gateway/...`, `golangci-lint run ./services/gateway/...`, and `go test -race ./services/gateway/...` all pass.

## Workflow follow-up

- Delete `openspec/changes/add-rust-http-proxy-mvp/` after this change is approved, so that only one change adds `http-proxy`.
- Archive this change after implementation and review.

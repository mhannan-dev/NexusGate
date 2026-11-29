# NexusGate gateway

The data plane: a reverse proxy built on Go's `net/http`, with `prometheus/client_golang` for metrics. It reads a JSON route file at startup and sends each request to the upstream of the route that matches its host, path and method.

## Scope and limits

The gateway has no authentication yet. Keep it on loopback (the default `127.0.0.1:8080`) or, inside a container, publish its port only on the host's loopback.

| Behavior | Value |
|---|---|
| Matching | Host (or any host), path prefix on a segment boundary, method (or any method); longest prefix wins, then higher priority |
| No matching route, or method not allowed | `404`, no upstream contacted |
| `.` or `..` path segments (also percent-encoded) | `400`, checked before matching, no upstream contacted |
| Request body limit | 1 MiB, otherwise `413`, upstream not contacted |
| Client sending headers | 5 s, otherwise the connection is closed |
| Client sending the body | 30 s, otherwise `408` |
| Upstream unreachable | `502` |
| Upstream response headers | 30 s, otherwise `504` |
| Upstream silent during a streamed body | 30 s, then the response is cut off |
| Redirects from the upstream | Returned to the client, never followed |
| Hop-by-hop headers, `Forwarded`, `X-Forwarded-*` | Not passed upstream |

The scheme, host and port of every forwarded request come from the route file, never from the request.

## Configuration

| Variable | Rules |
|---|---|
| `NEXUSGATE_CONFIG` | Required. Path of the JSON route file described below. |
| `NEXUSGATE_LISTEN_ADDR` | Optional, default `127.0.0.1:8080`. `host:port` with a numeric port, for example `0.0.0.0:8080` inside a container. |
| `NEXUSGATE_ADMIN_ADDR` | Optional, default `127.0.0.1:9901`. Valid `host:port` with a numeric port; must differ from `NEXUSGATE_LISTEN_ADDR`. |

The gateway exits with a non-zero code and an error naming the variable, file, route and field when anything is missing or invalid. Routes are read once at startup; restart the gateway to change them.

### Route file

```json
{
  "routes": [
    {
      "id": "orders",
      "host": "api.shop.test",
      "path_prefix": "/orders",
      "methods": ["GET", "POST"],
      "priority": 10,
      "strip_prefix": true,
      "upstream": "http://orders:9001"
    }
  ]
}
```

| Field | Required | Rules |
|---|---|---|
| `id` | Yes | Unique; up to 64 letters, digits, `.`, `_` or `-` |
| `host` | No | Lower-case host name without scheme or port. Empty matches any host; a route with a host is tried before routes without one. |
| `path_prefix` | Yes | Starts with `/`, no trailing `/` (except `/` itself), no empty, `.` or `..` segments, no characters that need escaping. `/orders` matches `/orders` and `/orders/42`, not `/ordersheet`. |
| `methods` | No | Upper-case method names. Empty allows every method. |
| `priority` | No | Integer, default 0. Breaks ties between routes with the same prefix; higher wins. |
| `strip_prefix` | No | When `true`, `/orders/42?full=1` is sent as `/42?full=1`, and `/orders` as `/`. |
| `upstream` | Yes | `http://host:port` with an explicit port and nothing else (no path, query, fragment or user information). The host may be an IP address or a name such as a container name. |

Unknown fields, trailing data and an empty route list are rejected. Two routes with the same host, prefix and priority whose methods overlap are rejected as ambiguous.

### Moving from v0.1.0

v0.1.0 read a single upstream from `NEXUSGATE_UPSTREAM_URL`, which is no longer used. This one-route file gives the same forwarding:

```json
{"routes":[{"id":"proxy","path_prefix":"/proxy","strip_prefix":true,"upstream":"http://127.0.0.1:9000"}]}
```

One difference: `/proxy` without a trailing slash now reaches the upstream as `/` instead of returning `404`.

## Run it

From the repository root:

```bash
# Bash
NEXUSGATE_CONFIG=services/gateway/routes.example.json go run ./services/gateway/cmd/gateway
```

```powershell
# PowerShell
$env:NEXUSGATE_CONFIG = 'services/gateway/routes.example.json'
go run ./services/gateway/cmd/gateway
```

Use `127.0.0.1` rather than `localhost` when calling the gateway: `localhost` may resolve to `::1`, where a different program can be listening.

## Smoke test

[`routes.example.json`](routes.example.json) sends `/svc/...` to an upstream on port 9001, `GET` and `HEAD` under `/apps/...` to one on port 9002, and every request with `Host: apps.test` to port 9002 as well. Start two throwaway upstreams from the repository root, each in its own terminal. Python's built-in server lists a directory, so each upstream shows different content:

```bash
python -m http.server 9001 --bind 127.0.0.1 --directory services
python -m http.server 9002 --bind 127.0.0.1 --directory apps
```

Start the gateway in a third terminal (see "Run it"), then in a fourth:

```bash
curl -i http://127.0.0.1:8080/svc/                          # 200, lists ai-service/, gateway/, management-api/ (port 9001)
curl -i http://127.0.0.1:8080/apps/                         # 200, lists dashboard/ (port 9002)
curl -i -H "Host: apps.test" http://127.0.0.1:8080/         # 200, lists dashboard/ through the host route
curl -i http://127.0.0.1:8080/                              # 404, no route for / on other hosts
curl -i -X DELETE http://127.0.0.1:8080/apps/               # 404, the apps route allows only GET and HEAD
curl -i http://127.0.0.1:8080/svcx                          # 404, /svc matches on a segment boundary only
curl -i --path-as-is http://127.0.0.1:8080/svc/a/../b       # 400, dot segment
head -c 2000000 /dev/zero > big.bin                         # a 2 MB test file
curl -i --data-binary @big.bin http://127.0.0.1:8080/svc/upload   # 413, body over 1 MiB
rm big.bin
```

`--path-as-is` stops curl from removing `..` itself before sending the request. On Windows, run the commands in Git Bash, or call `curl.exe` from PowerShell. Stop an upstream and its routes answer `502`.

## Health and metrics

A separate admin HTTP server serves operational endpoints on `NEXUSGATE_ADMIN_ADDR` (default `127.0.0.1:9901`). Keep it on loopback and leave its port unpublished in Compose. These endpoints have no authentication.

With the gateway running, use Git Bash or replace `curl` with `curl.exe` in PowerShell. If you changed the admin address, use that address in these commands:

```bash
curl -i http://127.0.0.1:9901/health/live
curl -i http://127.0.0.1:9901/health/ready
curl --fail http://127.0.0.1:9901/metrics
```

Liveness returns `200` while the process runs. Readiness returns `200` after routes load and the traffic listener exists. At shutdown it switches to `503` before traffic drains, while liveness remains `200`; the admin server closes after the drain. An unmatched `/metrics` request on the traffic listener returns `404`.

The admin `/metrics` endpoint exposes a dedicated Prometheus registry containing Go runtime and process collectors plus:

| Metric | Type | Labels |
|---|---|---|
| `nexusgate_requests_total` | Counter | `route`, `method`, `status_class` |
| `nexusgate_request_duration_seconds` | Histogram | `route`, `method`, `status_class` |
| `nexusgate_requests_in_flight` | Gauge | None |
| `nexusgate_upstream_errors_total` | Counter | `route`, `kind` |

Duration includes the entire streamed response, with bucket bounds of 0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5 and 10 seconds. Route labels are configured IDs or `unmatched`. Methods are GET, HEAD, POST, PUT, PATCH, DELETE and OPTIONS, with all others grouped as `OTHER`; status classes are `1xx` through `5xx`. Upstream error kinds are `unreachable`, `timeout` (response headers) and `idle` (a stalled streamed body). Paths, hosts, queries and header values never become metric labels.

## Development

```bash
cd services/gateway
gofmt -l .                       # prints nothing
go vet ./...
golangci-lint run ./...
go test -race -count=1 ./...
go test -run '^$' -bench BenchmarkRouteLookup -benchmem ./internal/routing   # 0 allocs/op
```

The tests start their own upstreams on random ports and use millisecond timeouts, so they need no network access and finish in a few seconds.

| Package | Contents |
|---|---|
| `cmd/gateway` | Entry point: loads configuration, runs traffic/admin servers and coordinates shutdown |
| `internal/config` | `NEXUSGATE_CONFIG`, `NEXUSGATE_LISTEN_ADDR` and `NEXUSGATE_ADMIN_ADDR` |
| `internal/admin` | Separate admin server with liveness, readiness and metrics endpoints |
| `internal/telemetry` | Dedicated Prometheus registry and bounded request/upstream instrumentation |
| `internal/routing` | Route file loading, validation, and the immutable route table used for matching |
| `internal/proxy` | The handler: path checks, route lookup, body limit, forwarding, timeouts and error mapping |

# NexusGate gateway

The data plane: a reverse proxy written with the Go standard library only. This version (v0.1.0) forwards requests under `/proxy/` to a single upstream on the same machine.

## Scope and limits

The gateway listens only on `127.0.0.1:8080`. It has no authentication yet, so it must not be reachable from other machines; a later version adds authentication and an explicit bind policy.

| Behavior | Value |
|---|---|
| Route | `/proxy/<path>` is sent to the upstream as `/<path>` with the same method and query |
| Other paths | `404`, upstream not contacted |
| `.` or `..` path segments (also percent-encoded) | `400`, upstream not contacted |
| Request body limit | 1 MiB, otherwise `413`, upstream not contacted |
| Client sending headers | 5 s, otherwise the connection is closed |
| Client sending the body | 30 s, otherwise `408` |
| Upstream unreachable | `502` |
| Upstream response headers | 30 s, otherwise `504` |
| Upstream silent during a streamed body | 30 s, then the response is cut off |
| Redirects from the upstream | Returned to the client, never followed |
| Hop-by-hop headers, `Forwarded`, `X-Forwarded-*` | Not passed upstream |

## Configuration

| Variable | Rules |
|---|---|
| `NEXUSGATE_UPSTREAM_URL` | Required. An `http` URL with a numeric loopback IP (`127.0.0.0/8` or `[::1]`) and a port, for example `http://127.0.0.1:9000`. Hostnames such as `localhost`, other IP addresses, `https`, paths, queries, fragments and user information are rejected at startup. |

The gateway exits with a clear error and a non-zero exit code when the variable is missing or invalid.

## Run it

From the repository root:

```bash
# Bash
NEXUSGATE_UPSTREAM_URL=http://127.0.0.1:9000 go run ./services/gateway/cmd/gateway
```

```powershell
# PowerShell
$env:NEXUSGATE_UPSTREAM_URL = 'http://127.0.0.1:9000'
go run ./services/gateway/cmd/gateway
```

Use `127.0.0.1` rather than `localhost` when calling the gateway: `localhost` may resolve to `::1`, where a different program can be listening.

## Smoke test

Start a throwaway upstream in one terminal. Python's built-in server lists the current directory:

```bash
python -m http.server 9000 --bind 127.0.0.1
```

Start the gateway in a second terminal (see "Run it"), then in a third terminal:

```bash
curl -i http://127.0.0.1:8080/proxy/                         # 200, the upstream's directory listing
curl -i http://127.0.0.1:8080/admin                          # 404, outside /proxy/
curl -i --path-as-is http://127.0.0.1:8080/proxy/a/../b      # 400, dot segment
head -c 2000000 /dev/zero > big.bin                          # a 2 MB test file
curl -i --data-binary @big.bin http://127.0.0.1:8080/proxy/upload   # 413, body over 1 MiB
rm big.bin
```

`--path-as-is` stops curl from removing `..` itself before sending the request. On Windows, run the commands in Git Bash and call `curl.exe` from PowerShell. Stop the upstream and the gateway answers `502`.

## Development

```bash
cd services/gateway
gofmt -l .                       # prints nothing
go vet ./...
golangci-lint run ./...
go test -race -count=1 ./...
```

The tests start their own upstreams on random ports and use millisecond timeouts, so they need no network access and finish in a few seconds.

| Package | Contents |
|---|---|
| `cmd/gateway` | Entry point: loads configuration and runs the HTTP server |
| `internal/config` | Validation of `NEXUSGATE_UPSTREAM_URL` |
| `internal/proxy` | The handler: path rules, body limit, forwarding, timeouts and error mapping |

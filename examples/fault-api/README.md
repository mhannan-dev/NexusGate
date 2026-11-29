# fault-api

`fault-api` is a small demo upstream for exercising NexusGate gateway timeouts,
retries, error handling and streaming. It uses only the Go standard library.

## Run

From this directory:

```powershell
go run ./cmd/fault-api
```

The server listens on `127.0.0.1:9100` by default. Set `FAULT_API_ADDR` to
change the listen address. To run the health check against that address:

```powershell
go run ./cmd/fault-api healthcheck
```

## Request parameters

Requests without fault parameters return JSON containing the received `method`,
`path` and raw `query`.

| Parameter | Behavior |
|---|---|
| `delay` | Wait before sending response headers. Accepts Go duration syntax from `0` to `60s`. |
| `fail` | Return HTTP 500 for the given percentage of requests, from `0` to `100`. `0` and `100` are deterministic. |
| `status` | Return the selected HTTP status, from `200` to `599` (informational 1xx statuses are refused). When combined with `fail`, `status` takes precedence. |
| `stream` | Send and flush this many text chunks, from `1` to `1000`. |
| `interval` | Gap between stream chunks. Go duration syntax from `0` to `60s`; defaults to `100ms`. |

Malformed or out-of-range values return HTTP 400 and name the invalid
parameter. `GET /healthz` always returns HTTP 200 and ignores fault parameters.

## Examples

Run each command with the server listening at its default address:

```powershell
curl.exe -i "http://127.0.0.1:9100/orders/7?view=full"
curl.exe -i "http://127.0.0.1:9100/orders?delay=200ms"
curl.exe -i "http://127.0.0.1:9100/payments?fail=0"
curl.exe -i "http://127.0.0.1:9100/payments?fail=100"
curl.exe -i "http://127.0.0.1:9100/payments?status=503"
curl.exe --no-buffer "http://127.0.0.1:9100/events?stream=3&interval=200ms"
curl.exe --no-buffer "http://127.0.0.1:9100/events?stream=2"
curl.exe -i "http://127.0.0.1:9100/orders?fail=abc"
curl.exe -i "http://127.0.0.1:9100/healthz?fail=100"
```

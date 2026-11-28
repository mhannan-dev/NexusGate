# http-proxy Specification

## Purpose

The HTTP proxy provides NexusGate's first data-plane capability: forwarding requests through a fixed local route to a single loopback upstream. It establishes a small, testable foundation without exposing an unrestricted proxy.

## Requirements

### Requirement: Validate the upstream at startup
The system SHALL read the upstream origin from `NEXUSGATE_UPSTREAM_URL` at startup and accept it only if it uses the `http` scheme, a numeric loopback IP address (`127.0.0.0/8` or `::1`), and an explicit port, with no path other than `/`, query, fragment, or user information. Otherwise the system SHALL exit with a clear configuration error before accepting traffic.

#### Scenario: Accept a loopback IPv4 origin
- **WHEN** `NEXUSGATE_UPSTREAM_URL` is `http://127.0.0.1:9000`
- **THEN** the gateway starts and forwards proxy traffic to that origin

#### Scenario: Accept a loopback IPv6 origin
- **WHEN** `NEXUSGATE_UPSTREAM_URL` is `http://[::1]:9000`
- **THEN** the gateway starts and forwards proxy traffic to that origin

#### Scenario: Reject a missing upstream
- **WHEN** `NEXUSGATE_UPSTREAM_URL` is unset or empty
- **THEN** the gateway exits with a configuration error naming the variable

#### Scenario: Reject a hostname
- **WHEN** `NEXUSGATE_UPSTREAM_URL` is `http://localhost:9000`
- **THEN** the gateway exits with a configuration error stating that a numeric loopback IP is required

#### Scenario: Reject a non-loopback address
- **WHEN** `NEXUSGATE_UPSTREAM_URL` is `http://10.0.0.5:9000`
- **THEN** the gateway exits with a configuration error

#### Scenario: Reject a non-HTTP scheme
- **WHEN** `NEXUSGATE_UPSTREAM_URL` is `https://127.0.0.1:9000`
- **THEN** the gateway exits with a configuration error

#### Scenario: Reject a missing port
- **WHEN** `NEXUSGATE_UPSTREAM_URL` is `http://127.0.0.1`
- **THEN** the gateway exits with a configuration error

#### Scenario: Reject extra URL components
- **WHEN** `NEXUSGATE_UPSTREAM_URL` contains a path such as `/api`, a query, a fragment, or user information
- **THEN** the gateway exits with a configuration error

### Requirement: Listen only on loopback
The system SHALL accept client connections only on `127.0.0.1:8080`.

#### Scenario: Start the listener
- **WHEN** the gateway starts with a valid upstream
- **THEN** it listens on `127.0.0.1:8080` and on no other address

### Requirement: Forward proxy requests to the configured upstream
The system SHALL forward requests whose path begins with `/proxy/` to the configured upstream origin, using the path after `/proxy` as the upstream path, and SHALL preserve the HTTP method and the raw query string. Request data SHALL NOT change the upstream scheme, host, or port.

#### Scenario: Forward a path and query
- **WHEN** a client sends `GET /proxy/items/42?view=full`
- **THEN** the upstream receives `GET /items/42?view=full`

#### Scenario: Forward the proxy root
- **WHEN** a client sends `GET /proxy/`
- **THEN** the upstream receives `GET /`

#### Scenario: Preserve the method
- **WHEN** a client sends `DELETE /proxy/items/42`
- **THEN** the upstream receives `DELETE /items/42`

#### Scenario: Keep a double-slash path on the configured upstream
- **WHEN** a client sends `GET /proxy//evil.example/x`
- **THEN** the request is sent to the configured upstream origin with path `//evil.example/x`, and no other host is contacted

### Requirement: Reject paths outside the proxy route
The system SHALL return `404` without contacting the upstream for any request path that does not begin with `/proxy/`.

#### Scenario: Reject an unrelated path
- **WHEN** a client requests `/admin`
- **THEN** the gateway returns `404` and the upstream receives no request

#### Scenario: Reject the route without a trailing slash
- **WHEN** a client requests `/proxy`
- **THEN** the gateway returns `404` and the upstream receives no request

#### Scenario: Reject a lookalike prefix
- **WHEN** a client requests `/proxyx/items`
- **THEN** the gateway returns `404` and the upstream receives no request

### Requirement: Reject dot segments in proxy paths
The system SHALL return `400` without contacting the upstream when any segment of the proxy path is `.` or `..`, including segments written with percent-encoded dots.

#### Scenario: Reject a parent segment
- **WHEN** a client requests `/proxy/a/../b`
- **THEN** the gateway returns `400` and the upstream receives no request

#### Scenario: Reject an encoded parent segment
- **WHEN** a client requests `/proxy/a/%2e%2E/b`
- **THEN** the gateway returns `400` and the upstream receives no request

#### Scenario: Reject a current-directory segment
- **WHEN** a client requests `/proxy/./b`
- **THEN** the gateway returns `400` and the upstream receives no request

### Requirement: Relay headers without hop-by-hop fields
The system SHALL forward end-to-end request and response headers and SHALL remove hop-by-hop headers, including any header named in a `Connection` header, in both directions.

#### Scenario: Relay request headers
- **WHEN** a client sends a request with `X-Request-Tag: a`, `Connection: X-Secret`, and `X-Secret: b`
- **THEN** the upstream receives `X-Request-Tag: a` and receives neither `Connection` nor `X-Secret`

#### Scenario: Relay response headers
- **WHEN** the upstream responds with `X-Result: ok` and `Keep-Alive: timeout=5`
- **THEN** the client receives `X-Result: ok` and does not receive the upstream's `Keep-Alive` header

### Requirement: Relay request bodies within a size limit
The system SHALL forward request bodies up to 1 MiB and SHALL return `413` without contacting the upstream when a body exceeds 1 MiB, whether its size is declared or sent with chunked encoding.

#### Scenario: Forward a body within the limit
- **WHEN** a client sends `POST /proxy/items` with a 512 KiB body
- **THEN** the upstream receives the identical body

#### Scenario: Reject a declared oversized body
- **WHEN** a client sends a request with `Content-Length` greater than 1 MiB
- **THEN** the gateway returns `413` and the upstream receives no request

#### Scenario: Reject a chunked oversized body
- **WHEN** a client sends a chunked request body whose total size exceeds 1 MiB
- **THEN** the gateway returns `413` and the upstream receives no request

### Requirement: Stream upstream responses
The system SHALL relay the upstream status, end-to-end headers, and body, and SHALL send each body chunk to the client as it arrives instead of buffering the complete response.

#### Scenario: Relay status and body
- **WHEN** the upstream responds `201` with body `created`
- **THEN** the client receives `201` with body `created`

#### Scenario: Deliver chunks before the response completes
- **WHEN** the upstream sends a first chunk and then pauses before sending the rest
- **THEN** the client receives the first chunk before the upstream finishes the response

### Requirement: Relay redirects without following them
The system SHALL return upstream `3xx` responses to the client unchanged and SHALL NOT issue a request to the redirect target.

#### Scenario: Relay a redirect
- **WHEN** the upstream responds `302` with `Location: http://203.0.113.10/`
- **THEN** the client receives `302` with the same `Location`, and the gateway makes no request to `203.0.113.10`

### Requirement: Report upstream failures
The system SHALL return `502` when the upstream cannot be reached and `504` when the upstream does not send response headers within 30 seconds. After response headers are sent, if the upstream sends no body data for 30 seconds, the system SHALL terminate the client response.

#### Scenario: Report an unreachable upstream
- **WHEN** the configured upstream refuses the connection
- **THEN** the gateway returns `502`

#### Scenario: Report a header timeout
- **WHEN** the upstream does not send response headers within 30 seconds
- **THEN** the gateway returns `504`

#### Scenario: Allow long-running streams
- **WHEN** the upstream keeps sending body data at intervals shorter than 30 seconds for longer than 30 seconds in total
- **THEN** the client receives the complete response

#### Scenario: Terminate an idle stream
- **WHEN** the upstream has sent response headers and then sends no body data for 30 seconds
- **THEN** the gateway terminates the client response without sending a second status

### Requirement: Time out slow clients
The system SHALL stop waiting for a client that takes more than 5 seconds to send request headers or more than 30 seconds to send the request body, and SHALL NOT forward that request to the upstream.

#### Scenario: Close a connection with slow headers
- **WHEN** a client opens a connection and does not finish sending request headers within 5 seconds
- **THEN** the gateway closes the connection and the upstream receives no request

#### Scenario: Reject a slow body
- **WHEN** a client sends request headers and does not finish sending the body within 30 seconds
- **THEN** the gateway returns `408` and the upstream receives no request

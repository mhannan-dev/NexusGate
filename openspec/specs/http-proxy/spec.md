# http-proxy Specification

## Purpose

The HTTP proxy is NexusGate's data-plane forwarding layer: once routing (see `gateway-routing`) has chosen an upstream, it relays the request and response safely, enforcing path, header, body-size and timeout rules so the gateway never becomes an unrestricted proxy.

## Requirements

### Requirement: Reject dot segments in proxy paths
The system SHALL return `400` without contacting any upstream when any segment of the request path is `.` or `..`, including segments written with percent-encoded dots, before route matching.

#### Scenario: Reject a parent segment
- **WHEN** a client requests `/orders/a/../b`
- **THEN** the gateway returns `400` and no upstream receives a request

#### Scenario: Reject an encoded parent segment
- **WHEN** a client requests `/orders/a/%2e%2E/b`
- **THEN** the gateway returns `400` and no upstream receives a request

#### Scenario: Reject a current-directory segment
- **WHEN** a client requests `/orders/./b`
- **THEN** the gateway returns `400` and no upstream receives a request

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
- **WHEN** a client sends `POST /orders/items` with a 512 KiB body to a routed path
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

### Requirement: Listen on the configured address
The system SHALL listen on the address in `NEXUSGATE_LISTEN_ADDR`, defaulting to `127.0.0.1:8080` when it is unset, and SHALL exit with an error when the value is not a valid `host:port`.

#### Scenario: Default address
- **WHEN** `NEXUSGATE_LISTEN_ADDR` is unset
- **THEN** the gateway listens on `127.0.0.1:8080` and on no other address

#### Scenario: Container address
- **WHEN** `NEXUSGATE_LISTEN_ADDR` is `0.0.0.0:8080`
- **THEN** the gateway listens on all interfaces on port 8080

#### Scenario: Invalid address
- **WHEN** `NEXUSGATE_LISTEN_ADDR` is `8080` or `localhost:http-alt`
- **THEN** the gateway exits with a configuration error

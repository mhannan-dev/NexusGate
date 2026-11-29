# Spec Delta

## Purpose

fault-api is a demo upstream for NexusGate. It lets a test or a presenter make responses slow, failing, a chosen status or streamed, so the gateway's timeout, error and streaming behavior can be shown on demand.

## ADDED Requirements

### Requirement: Echo requests by default
The system SHALL answer any request without fault parameters with `200` and a JSON body containing the method, path and query it received.

#### Scenario: Plain request
- **WHEN** a client sends `GET /orders/7?view=full`
- **THEN** the response is `200` with JSON naming method `GET`, path `/orders/7` and query `view=full`

### Requirement: Delay responses on request
The system SHALL wait for the duration in the `delay` query parameter (Go duration syntax, at most 60 s) before sending response headers.

#### Scenario: Delayed response
- **WHEN** a client requests `/orders?delay=2s`
- **THEN** the response headers arrive after at least 2 seconds

#### Scenario: Delay too long
- **WHEN** a client requests `/orders?delay=5m`
- **THEN** the response is `400` and states the 60 s limit

### Requirement: Fail responses on request
The system SHALL answer with `500` for the percentage of requests given in the `fail` query parameter (0–100), and SHALL answer with the exact status given in the `status` query parameter (200–599) when present. Informational statuses (1xx) are refused because they cannot be a final response.

#### Scenario: Always fail
- **WHEN** a client requests `/payments?fail=100`
- **THEN** the response is `500`

#### Scenario: Never fail
- **WHEN** a client requests `/payments?fail=0`
- **THEN** the response is `200`

#### Scenario: Chosen status
- **WHEN** a client requests `/payments?status=503`
- **THEN** the response is `503`

#### Scenario: Informational status refused
- **WHEN** a client requests `/payments?status=103`
- **THEN** the response is `400` and names `status`

### Requirement: Stream responses on request
The system SHALL send the number of chunks in the `stream` query parameter (1–1000), flushing each one, with the gap in `interval` (default 100 ms, at most 60 s) between them.

#### Scenario: Streamed chunks
- **WHEN** a client requests `/events?stream=5&interval=200ms`
- **THEN** the client receives five chunks, each flushed about 200 ms after the previous one

#### Scenario: Silent gap
- **WHEN** a client requests `/events?stream=2&interval=40s`
- **THEN** the second chunk is sent 40 seconds after the first, which lets a gateway's idle timeout be demonstrated

### Requirement: Reject invalid fault parameters
The system SHALL answer `400` naming the parameter when `delay`, `fail`, `status`, `stream` or `interval` is malformed or out of range.

#### Scenario: Malformed value
- **WHEN** a client requests `/orders?fail=abc`
- **THEN** the response is `400` and names `fail`

### Requirement: Report its own health
The system SHALL answer `GET /healthz` with `200`, ignoring fault parameters.

#### Scenario: Health check with fault parameters
- **WHEN** a client requests `/healthz?fail=100`
- **THEN** the response is `200`

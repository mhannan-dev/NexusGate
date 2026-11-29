# gateway-observability Specification

## Purpose

Gateway observability lets operators and orchestrators check whether the gateway is alive and ready, and measure its traffic, latency and upstream errors, without exposing these endpoints through the traffic port.

## Requirements

### Requirement: Serve operational endpoints on a separate admin listener
The system SHALL serve its health and metrics endpoints only on the admin address in `NEXUSGATE_ADMIN_ADDR`, defaulting to `127.0.0.1:9901`, and SHALL NOT answer them on the traffic listener.

#### Scenario: Default admin address
- **WHEN** `NEXUSGATE_ADMIN_ADDR` is unset
- **THEN** the admin endpoints are served on `127.0.0.1:9901`

#### Scenario: Not on the traffic port
- **WHEN** a client requests `/metrics` on the traffic listener and no route matches it
- **THEN** the gateway returns `404` and no metrics are returned

#### Scenario: Invalid admin address
- **WHEN** `NEXUSGATE_ADMIN_ADDR` is not a valid `host:port`, or equals the traffic address
- **THEN** the gateway exits with a configuration error

### Requirement: Report liveness
The system SHALL answer `GET /health/live` with `200` while the process is running.

#### Scenario: Process running
- **WHEN** an orchestrator requests `/health/live`
- **THEN** the response is `200`

### Requirement: Report readiness
The system SHALL answer `GET /health/ready` with `200` only after the route table is loaded and the traffic listener is accepting connections, and SHALL answer `503` once shutdown has begun.

#### Scenario: Ready to serve
- **WHEN** the gateway has loaded its routes and is accepting traffic
- **THEN** `/health/ready` returns `200`

#### Scenario: Shutting down
- **WHEN** the gateway has received a shutdown signal and is draining requests
- **THEN** `/health/ready` returns `503` while `/health/live` still returns `200`

### Requirement: Expose Prometheus metrics
The system SHALL expose, at `GET /metrics` in Prometheus text format, a request counter and a request-duration histogram labelled by route id, method and status class, an in-flight request gauge, and an upstream-error counter labelled by route id and error kind (`unreachable`, `timeout`, `idle`).

#### Scenario: Counting a routed request
- **WHEN** a client sends `GET /orders/1`, which route `orders` forwards and the upstream answers `200`
- **THEN** `nexusgate_requests_total{route="orders",method="GET",status_class="2xx"}` increases by one

#### Scenario: Counting an upstream timeout
- **WHEN** route `payments` returns `504` because the upstream did not send headers in time
- **THEN** `nexusgate_upstream_errors_total{route="payments",kind="timeout"}` increases by one

#### Scenario: Unmatched request
- **WHEN** a request matches no route
- **THEN** it is counted with `route="unmatched"` and `status_class="4xx"`

### Requirement: Keep metric labels bounded
The system SHALL use only configured route ids, the fixed value `unmatched`, standard method names (other methods as `OTHER`), status classes and error kinds as label values, and SHALL NOT use request paths, hosts, query strings or header values as labels.

#### Scenario: Many distinct paths
- **WHEN** clients request 1,000 different paths under one route
- **THEN** the number of label combinations for that route does not grow with the number of paths

#### Scenario: Unknown method
- **WHEN** a client sends a request with method `FOO`
- **THEN** it is counted with `method="OTHER"`

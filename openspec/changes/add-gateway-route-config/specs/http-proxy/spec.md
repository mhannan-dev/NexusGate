# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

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

## REMOVED Requirements

### Requirement: Validate the upstream at startup
**Reason**: The single upstream in `NEXUSGATE_UPSTREAM_URL` is replaced by per-route upstreams in the route file; their validation is specified in `gateway-routing` ("Validate route definitions").
**Migration**: Create a route file with one route, prefix `/proxy`, `strip_prefix` true and the former upstream URL, and set `NEXUSGATE_CONFIG` to its path.

### Requirement: Listen only on loopback
**Reason**: Containers need the gateway to listen on all interfaces inside the container. Replaced by "Listen on the configured address", which keeps `127.0.0.1:8080` as the default.
**Migration**: No action for local runs. In containers, set `NEXUSGATE_LISTEN_ADDR=0.0.0.0:8080` and publish the port only on the host's `127.0.0.1`.

### Requirement: Forward proxy requests to the configured upstream
**Reason**: Forwarding is now decided per route; replaced by `gateway-routing` ("Match requests to routes" and "Forward matched requests to the route's upstream").
**Migration**: See "Validate the upstream at startup" for the one-route equivalent of v0.1.0.

### Requirement: Reject paths outside the proxy route
**Reason**: There is no fixed `/proxy/` prefix any more; replaced by `gateway-routing` ("Reject unmatched requests").
**Migration**: Requests that matched `/proxy/` keep working with the one-route file described above.

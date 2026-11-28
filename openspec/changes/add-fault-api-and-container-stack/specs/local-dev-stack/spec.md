# Spec Delta

## Purpose

The local development stack starts the whole NexusGate system on one machine with Docker Compose, wired together and reachable only from that machine.

## ADDED Requirements

### Requirement: Start the stack with one command
The system SHALL start PostgreSQL, the management-api (after applying migrations), the gateway and fault-api with `docker compose --profile stack up -d`, and each service SHALL report healthy once it is ready.

#### Scenario: Stack starts healthy
- **WHEN** a developer runs `docker compose --profile stack up -d --wait` on a clean checkout
- **THEN** all four services report healthy

#### Scenario: Database alone still works
- **WHEN** a developer runs `docker compose up -d postgres`
- **THEN** only PostgreSQL starts, as before this change

### Requirement: Route demo traffic through the gateway
The system SHALL configure the gateway in the stack with a route file that sends a demo prefix to fault-api, so a request through the gateway reaches fault-api by container name.

#### Scenario: Request through the gateway
- **WHEN** a developer requests `http://127.0.0.1:8080/demo/orders` while the stack runs
- **THEN** fault-api receives the request and the gateway returns fault-api's `200` response

#### Scenario: Upstream timeout through the gateway
- **WHEN** a developer requests `http://127.0.0.1:8080/demo/orders?delay=40s`
- **THEN** the gateway returns `504` after its 30-second header timeout

### Requirement: Publish ports only on the host's loopback
The system SHALL publish every service port only on `127.0.0.1` of the host, and SHALL NOT publish the gateway's admin port.

#### Scenario: Not reachable from the network
- **WHEN** the stack runs and another machine connects to the host's LAN address on any published port
- **THEN** the connection is refused

### Requirement: Run containers without root
The system SHALL run the gateway, management-api and fault-api containers as non-root users from minimal images.

#### Scenario: Process user
- **WHEN** the user of the main process in each of those containers is inspected
- **THEN** it is not root

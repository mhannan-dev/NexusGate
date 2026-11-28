# Spec Delta

## MODIFIED Requirements

### Requirement: Listen only on loopback
The system SHALL refuse to start when `NEXUSGATE_CP_ADDR` is not a numeric loopback address with a port, except that it SHALL accept an all-interfaces address (`0.0.0.0` or `[::]`) when `NEXUSGATE_ALLOW_CONTAINER_BIND` is `true`, for use inside a container whose port is published only on the host's loopback.

#### Scenario: Non-loopback address
- **WHEN** `NEXUSGATE_CP_ADDR` is `0.0.0.0:8081`, `:8081` or a non-loopback IP
- **THEN** `serve` exits with a configuration error before accepting connections

#### Scenario: Container bind with the opt-in
- **WHEN** `NEXUSGATE_CP_ADDR` is `0.0.0.0:8081` and `NEXUSGATE_ALLOW_CONTAINER_BIND` is `true`
- **THEN** `serve` starts and listens on all interfaces of the container

#### Scenario: Opt-in does not allow other addresses
- **WHEN** `NEXUSGATE_ALLOW_CONTAINER_BIND` is `true` and `NEXUSGATE_CP_ADDR` is a specific non-loopback IP such as `192.168.1.10:8081`
- **THEN** `serve` exits with a configuration error

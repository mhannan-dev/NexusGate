# gateway-routing Specification

## Purpose

Gateway routing decides which upstream receives each request, using a route table that an operator defines in a JSON file and that the gateway validates before accepting traffic.

## Requirements

### Requirement: Load the route table from a JSON file
The system SHALL read the route table at startup from the JSON file named in `NEXUSGATE_CONFIG`, SHALL reject unknown fields, and SHALL exit with an error that names the file and the offending route or field when the file is missing, unreadable, malformed or invalid.

#### Scenario: Valid file
- **WHEN** `NEXUSGATE_CONFIG` names a valid route file
- **THEN** the gateway starts and serves the routes it defines

#### Scenario: Missing variable or file
- **WHEN** `NEXUSGATE_CONFIG` is unset, or names a file that does not exist
- **THEN** the gateway exits with an error naming the variable or the file

#### Scenario: Unknown field
- **WHEN** a route contains a field the schema does not define, such as a misspelled `upstrem`
- **THEN** the gateway exits with an error naming the route and the field

#### Scenario: Empty route table
- **WHEN** the file defines no routes
- **THEN** the gateway exits with an error stating that at least one route is required

### Requirement: Validate route definitions
The system SHALL require every route to have a unique id, a path prefix starting with `/`, and an upstream that is an `http` URL with a host and port and no path, query, fragment or user information. Methods, when given, SHALL be valid HTTP method names.

#### Scenario: Upstream by container name
- **WHEN** a route's upstream is `http://orders:9001`
- **THEN** the route is accepted

#### Scenario: Invalid upstream
- **WHEN** a route's upstream uses `https`, lacks a port, or contains a path, query, fragment or user information
- **THEN** the gateway exits with an error naming the route

#### Scenario: Duplicate route id
- **WHEN** two routes share an id
- **THEN** the gateway exits with an error naming the id

### Requirement: Reject ambiguous routes
The system SHALL refuse to start when two routes have the same host, the same path prefix and the same priority, and their methods overlap.

#### Scenario: Overlapping methods
- **WHEN** two routes both match `GET` on host `api.shop.test` and prefix `/orders` with the same priority
- **THEN** the gateway exits with an error naming both routes

#### Scenario: Different priorities
- **WHEN** the same two routes have different priorities
- **THEN** the gateway starts

### Requirement: Match requests to routes
The system SHALL select a route whose host matches the request's host (or that has no host), whose path prefix matches the request path on a segment boundary, and whose methods include the request method (or that lists no methods). When several match, the longest path prefix SHALL win, then the higher priority.

#### Scenario: Prefix on a segment boundary
- **WHEN** a route has prefix `/orders` and a client requests `/orders/42`
- **THEN** that route is selected
- **AND** a request for `/ordersheet` does not match it

#### Scenario: Longest prefix wins
- **WHEN** routes exist for `/catalog` and `/catalog/admin`, and a client requests `/catalog/admin/x`
- **THEN** the `/catalog/admin` route is selected

#### Scenario: Host-specific route
- **WHEN** one route is for host `api.shop.test` and another has no host, both with prefix `/`
- **THEN** a request with `Host: api.shop.test` uses the host-specific route, and other hosts use the route without a host

#### Scenario: Method filter
- **WHEN** a route allows only `GET` and a client sends `DELETE` to its prefix
- **THEN** that route does not match

### Requirement: Forward matched requests to the route's upstream
The system SHALL send a matched request to its route's upstream, removing the route's prefix from the path when `strip_prefix` is true, and SHALL preserve the method and raw query. The scheme, host and port SHALL always come from the route, never from request data.

#### Scenario: Strip the prefix
- **WHEN** a route with prefix `/orders` and `strip_prefix` true matches `GET /orders/42?full=1`
- **THEN** the upstream receives `GET /42?full=1`

#### Scenario: Keep the prefix
- **WHEN** the same route has `strip_prefix` false
- **THEN** the upstream receives `GET /orders/42?full=1`

#### Scenario: Prefix is the whole path
- **WHEN** a route with prefix `/orders` and `strip_prefix` true matches `GET /orders`
- **THEN** the upstream receives `GET /`

### Requirement: Reject unmatched requests
The system SHALL return `404` without contacting any upstream when no route matches the request.

#### Scenario: No route
- **WHEN** a client requests a path that no route's prefix matches
- **THEN** the gateway returns `404` and no upstream receives a request

#### Scenario: Method not routed
- **WHEN** the only route for a path does not allow the request method
- **THEN** the gateway returns `404` and no upstream receives a request

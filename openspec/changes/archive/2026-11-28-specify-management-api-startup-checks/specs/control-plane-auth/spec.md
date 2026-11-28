# Spec Delta

## ADDED Requirements

### Requirement: Require a strong token-signing secret
The system SHALL refuse to serve when `NEXUSGATE_JWT_SECRET` is shorter than 32 bytes or contains fewer than 10 distinct characters, and its error SHALL NOT include the secret.

#### Scenario: Short secret
- **WHEN** `NEXUSGATE_JWT_SECRET` is 20 random characters
- **THEN** `serve` exits with an error stating the 32-byte minimum

#### Scenario: Predictable secret
- **WHEN** `NEXUSGATE_JWT_SECRET` is 64 copies of the letter `A`
- **THEN** `serve` exits with an error stating that the secret is too predictable, and the error does not contain the secret

#### Scenario: Random secret
- **WHEN** `NEXUSGATE_JWT_SECRET` is the output of `openssl rand -base64 48`
- **THEN** `serve` starts

### Requirement: Bound the access-token lifetime
The system SHALL issue access tokens that expire after `NEXUSGATE_TOKEN_TTL`, defaulting to 15 minutes, and SHALL refuse to start when that value is not a duration between 1 minute and 24 hours.

#### Scenario: Default lifetime
- **WHEN** `NEXUSGATE_TOKEN_TTL` is unset and a login succeeds
- **THEN** the token expires 15 minutes after it was issued

#### Scenario: Lifetime out of range
- **WHEN** `NEXUSGATE_TOKEN_TTL` is `30s`, `48h` or `soon`
- **THEN** `serve` exits with a configuration error

### Requirement: Report liveness
The system SHALL answer `GET /health/live` with `200` and `{"status":"ok"}` while the process is running, without authentication.

#### Scenario: Liveness probe
- **WHEN** an orchestrator requests `/health/live` without a token
- **THEN** the response is `200` with `{"status":"ok"}`

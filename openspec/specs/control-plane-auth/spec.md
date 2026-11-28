# control-plane-auth Specification

## Purpose

Control-plane authentication lets dashboard administrators sign in with an email and password and use a short-lived bearer token for management API calls.

## Requirements

### Requirement: Store user credentials safely
The system SHALL store each user's password only as an argon2id hash, SHALL treat email addresses as unique regardless of letter case, and SHALL NOT return password hashes in any API response.

#### Scenario: Hash on creation
- **WHEN** a user is created with a password
- **THEN** the stored value is an argon2id hash in PHC format and the plain password is not stored

#### Scenario: Reject a duplicate email in another case
- **WHEN** a user with `Admin@Example.com` is created while `admin@example.com` exists
- **THEN** no second user is created

### Requirement: Log in with email and password
The system SHALL accept `POST /api/v1/auth/login` with a JSON email and password and, for valid credentials of an active user, SHALL return `200` with a bearer access token, its expiry, and the user's public profile.

#### Scenario: Successful login
- **WHEN** an active user submits the correct email and password
- **THEN** the response is `200` with `token_type` `Bearer`, an `access_token`, `expires_in`, `expires_at` and the user's id, email, name and status

#### Scenario: Email is matched case-insensitively
- **WHEN** the user submits their email with different letter case
- **THEN** the login succeeds

#### Scenario: Last login is recorded
- **WHEN** a login succeeds
- **THEN** the user's `last_login_at` is updated

### Requirement: Do not reveal which credential was wrong
The system SHALL return the same `401` `invalid_credentials` error for an unknown email, a wrong password, and an account without a password, and SHALL perform a password-hash check in each case so that response time does not reveal which emails exist.

#### Scenario: Unknown email
- **WHEN** a login names an email that does not exist
- **THEN** the response is `401` with code `invalid_credentials`

#### Scenario: Wrong password
- **WHEN** a login has the correct email and a wrong password
- **THEN** the response is `401` with code `invalid_credentials` and `last_login_at` is unchanged

#### Scenario: Account without a password
- **WHEN** a login names a user who has no password hash
- **THEN** the response is `401` with code `invalid_credentials`

### Requirement: Reject disabled accounts
The system SHALL return `403` `account_disabled` when a disabled user submits the correct password, and SHALL NOT issue a token.

#### Scenario: Disabled user
- **WHEN** a disabled user submits the correct email and password
- **THEN** the response is `403` with code `account_disabled` and no token

### Requirement: Validate login input
The system SHALL return `400` `invalid_request` when the body is not JSON, the email is missing or malformed, or the password is missing.

#### Scenario: Malformed body
- **WHEN** the body is not valid JSON or omits the password
- **THEN** the response is `400` with code `invalid_request`

### Requirement: Verify bearer tokens
The system SHALL accept only HS256 tokens signed with the configured secret that carry the expected issuer and audience and have not expired, and SHALL return `401` with a `WWW-Authenticate` header otherwise.

#### Scenario: Current user
- **WHEN** a client calls `GET /api/v1/auth/me` with a valid token
- **THEN** the response is `200` with the user's public profile

#### Scenario: Missing or invalid token
- **WHEN** the request has no token, a malformed token, an expired token, a token signed with another secret, or a token using `alg: none`
- **THEN** the response is `401` and includes a `WWW-Authenticate` header

### Requirement: Seed the first administrator
The system SHALL provide a seed command that creates an admin user from configured email, name and password, SHALL generate and print a random password once when none is configured, and SHALL leave an existing user with that email unchanged.

#### Scenario: Seed without a configured password
- **WHEN** the seed command runs with no admin password configured and no matching user exists
- **THEN** the user is created and a generated password is printed once

#### Scenario: Seed is repeatable
- **WHEN** the seed command runs again for an email that already exists
- **THEN** no user is changed and no password is printed

### Requirement: Bound concurrent password checks
The system SHALL limit how many password checks run at once, and SHALL answer a login that cannot get a check slot within a short wait with `503` `busy` and a `Retry-After` header, without checking the password.

#### Scenario: Checks are saturated
- **WHEN** every password-check slot is in use and a new login waits longer than the limit
- **THEN** the response is `503` with code `busy` and a `Retry-After` header

#### Scenario: Capacity returns
- **WHEN** a slot becomes free
- **THEN** the next login is checked normally

### Requirement: Listen only on loopback
The system SHALL refuse to start when `NEXUSGATE_CP_ADDR` is not a numeric loopback address with a port.

#### Scenario: Non-loopback address
- **WHEN** `NEXUSGATE_CP_ADDR` is `0.0.0.0:8081`, `:8081` or a non-loopback IP
- **THEN** `serve` exits with a configuration error before accepting connections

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

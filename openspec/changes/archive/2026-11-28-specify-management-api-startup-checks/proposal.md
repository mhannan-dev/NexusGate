# Proposal

## Why

Three behaviors of the management-api are implemented and tested but missing from the `control-plane-auth` spec: the token-signing secret check, the bounds on the access-token lifetime, and the liveness endpoint. The v0.2.0 container stack relies on the liveness endpoint for its health check, so it needs a specified contract, and the secret check is a security rule that must not be removed silently by a later change.

## What Changes

- Specify that the service refuses to start with a signing secret shorter than 32 bytes or with fewer than 10 distinct characters, without echoing the secret.
- Specify the access-token lifetime: 15 minutes by default, configurable from 1 minute to 24 hours.
- Specify `GET /health/live`.
- Add the missing test for `/health/live`. No behavior changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `control-plane-auth`: Adds three requirements that document existing behavior.

## Impact

- `openspec/specs/control-plane-auth/spec.md` after archive.
- One new test file in the management-api (`internal/httpapi`). No production code changes.

# Design

## Context

See proposal.md for motivation. `internal/auth/handler.go` currently owns both Gin endpoints and authentication policy. sqlc's `store.Queries` already implements the three database methods those endpoints need. The approved PostgreSQL test and existing HTTP, password and token tests provide regression coverage.

## Goals / Non-Goals

**Goals:** Authenticate through a service callable with `context.Context`, keep HTTP transport in `httpapi`, and make storage and token failures directly testable.

**Non-Goals:** New endpoints, dependencies, SQL, public API changes, a generic repository framework, or restructuring other services.

## Decisions

- **Keep feature-oriented auth code and put transport in `httpapi`.** Add `auth.Service` for login and current-user policy; move the handler and bearer middleware into `httpapi.AuthHandler`. Alternative: global `services/`, `repositories/` and `models/` packages matching PayCore's folders. Rejected because this service is small and already groups cryptography by feature; the useful part is responsibility separation.
- **Use consumer-owned interfaces.** Auth consumes a `UserStore` and a small token interface. The HTTP handler consumes an `AuthService` interface. `store.New(pool)` and `auth.NewTokens` satisfy these directly. Alternative: wrap every generated query in a new repository. Rejected because that adds delegation without behavior or an independent data model.
- **Return public service data and domain errors.** `auth.User` contains only public profile fields; login results carry the token and expiry. HTTP DTOs and JSON tags live in `httpapi`, which maps invalid credentials, disabled users, invalid tokens and internal failures to the existing status codes, messages and bearer headers. Alternative: return Gin/HTTP responses from the service. Rejected because it couples business tests and future consumers to transport.
- **Wire dependencies explicitly in the command.** Construct queries, tokens, auth service, handler and router in order, with no container framework or hidden initialization. Alternative: constructors that build their own stores. Rejected because callers and tests lose control of dependencies.
- **Preserve security and failure policy.** Keep dummy-hash checks, argon2id, HS256 validation, case-insensitive SQL lookup, and best-effort last-login updates. Preserve the current pre-update last-login value in the login response; `/me` reloads persisted state. Handle a missing or wrongly typed middleware user ID defensively with an authentication error instead of a panic. This does not alter valid routed requests.

## Risks / Trade-offs

- [An extraction changes a status, field or error] -> Retain every existing HTTP test and the PostgreSQL flow, add service-policy/failure tests and HTTP error-mapping tests, and verify response DTOs do not expose hashes.
- [Auth still uses sqlc model types internally] -> Keep storage types behind its consumer-owned storage interface and convert to a public service profile before returning. A separate domain repository can be introduced when there is an actual second implementation.
- [Tests create a package import cycle] -> Move HTTP tests with the handler into external `httpapi_test`; service tests remain external `auth_test` and do not import `httpapi`.
- [Parent integration work is unmerged] -> Keep this branch stacked on the approved task 4.2 and CI commits; do not merge, push or archive automatically.

## Migration Plan

No data migration or configuration change. Build and deploy the refactored control-plane binary using existing settings. Reverting the refactor commit restores the old wiring without changing database contents or issued-token compatibility.

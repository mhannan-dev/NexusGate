# Design

## Context

See proposal.md. The current gateway reads NEXUSGATE_CONFIG and NEXUSGATE_LISTEN_ADDR (default 127.0.0.1:8080); management API exposes `migrate`, `seed`, `serve` and `/health/live`; Vite supports explicit host, port and strict-port flags. Compose provides PostgreSQL 17 with configurable project/host port. Existing dashboard is a prototype, so starting it does not add API integration.

## Goals / Non-Goals

**Goals:** One foreground Windows runner, explicit ownership of child processes and Compose project, predictable configuration and actionable errors.

**Non-Goals:** Hot reload for Go, process discovery/termination, changing applications, persistent secret generation, default demo credentials or automatic container shutdown.

## Decisions

- **Read dotenv as data.** Support blank/comment lines and literal `KEY=value` with optional matching quotes, only for NexusGate settings and `COMPOSE_PROJECT_NAME`; existing process environment wins. Restore modified environment in `finally`. Alternative: execute the file as PowerShell. Rejected because config must not execute code or overwrite PATH.
- **Keep initialization explicit.** Default Compose project is `nexusgate-dev`, database port 55432 and API address 127.0.0.1:8081 unless environment settings override. Compose always receives `-p` and the exact compose file. `-SkipDatabase` requires a configured database URL. Run migrations before serving; seed only with `-Seed`. Generate an in-memory cryptographic JWT secret if missing, without printing or persisting it. Alternative: overwrite a root `.env` automatically. Rejected because existing settings/secrets must remain under user control.
- **Own direct child binaries.** Build Go executables into a unique ignored `tmp` directory; run those and Node's local Vite entry point with hidden windows and per-service log files streamed with service prefixes into the one foreground terminal. Pin all listeners to numeric loopback and fail if ports are occupied. A loop checks exits; `finally` terminates only the captured child process trees. Alternative: start detached `go run`/npm shells or stop processes by port/name. Rejected because wrapper grandchildren can be orphaned and unrelated processes could be stopped.
- **Leave the database running.** Cleanup never issues Compose down or removes volumes. Alternative: stop the whole stack on Ctrl+C. Rejected because the database may be shared by the user's other sessions within their explicitly selected project.
- **Provide a side-effect-free preflight.** `-Check` validates dotenv, required commands and settings, before builds, installs, Docker calls, port binding or process startup. Actual startup checks free ports and installs dashboard dependencies with `npm ci` only when missing. Alternative: silently move busy ports. Rejected because configured gateway/API/dashboard addresses should remain stable.

## Risks / Trade-offs

- [A child fails or Ctrl+C interrupts startup] -> Capture each process immediately and clean up captured trees in `finally`; restore location and environment.
- [Secrets appear in diagnostics] -> Never print settings/command lines containing secrets; logs are application stdout/stderr under ignored `tmp`; optional seeding retains the application's approved once-only generated-password output.
- [Windows shell/version differences] -> Use PowerShell 5.1 syntax, parse with its AST and test dotenv/configuration/ownership with a dependency-free harness, then manually smoke-test startup/shutdown with an isolated Codex project and synthetic settings.
- [Three services require database and frontend prerequisites] -> Explain Docker, Go, Node/npm, missing dependency installation, the gateway route-file setting and the dashboard prototype in README.

## Migration Plan

No migration beyond the existing management API migrate command. Use `powershell -ExecutionPolicy Bypass -File ./run.ps1`; optional settings stay in untracked `.env` or process environment. Revert the runner/docs commit to return to separate manual commands.

## Audit-specific compatibility

The input script launches windows, never starts the gateway, treats any listener as its own service, trusts PID-only state, assigns the read-only PowerShell PID variable in its stop loop, and does not clean up failed startup. Replace detached state-file stopping with one foreground session and owned Process objects. Preserve existing process environment over dotenv values and never reuse unrelated listeners. Resolve gateway route-file paths relative to the repository. Prefer services/management-api when present, with services/control-plane as a compatibility fallback until the rename merges.

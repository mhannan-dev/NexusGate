# Agent task briefs

Each brief is a ready-to-paste prompt for one coding agent. Every brief points to an OpenSpec task, names the only directory the agent may change, and lists how the work is verified. General rules are in [AGENTS.md](../../AGENTS.md).

| Brief | Suggested agent | Directory | Can start |
|---|---|---|---|
| [gateway-http-proxy-mvp.md](gateway-http-proxy-mvp.md) | Claude Code or Codex (one agent only) | `services/gateway/` | Now |
| [control-plane-login-integration-test.md](control-plane-login-integration-test.md) | Codex | `services/control-plane/` | Now |
| [gatemart-application-setup.md](gatemart-application-setup.md) | OpenCode | `examples/gatemart/` | Now |
| [dashboard-login-api-connection.md](dashboard-login-api-connection.md) | GitHub Copilot | `apps/dashboard/` | After the login API is verified against PostgreSQL |

The first three work in separate directories and can run at the same time. Give the gateway tasks to a single agent: they share one package and depend on each other.

## Workflow

1. Paste the brief into the agent (or, for Copilot, into a GitHub issue assigned to Copilot).
2. The agent works on its own branch and opens a pull request.
3. CI must pass. Claude Code reviews the pull request.
4. A human reads the change and merges it. Read authentication, token and password code yourself before merging.

# Agent task briefs

Each brief is a ready-to-paste prompt for one coding agent. Every brief points to an OpenSpec task, names the only directory the agent may change, and lists how the work is verified. General rules, including the rules for agents working in parallel, are in [AGENTS.md](../../AGENTS.md).

## Current assignments

| Brief | Suggested agent | Directory | Status |
|---|---|---|---|
| [gateway-http-proxy-mvp.md](gateway-http-proxy-mvp.md) | Claude Code or Codex (one agent only) | `services/gateway/` | Ready: tasks 2.1–4.2 (1.1–1.3 are done) |
| [control-plane-login-integration-test.md](control-plane-login-integration-test.md) | Codex | `services/control-plane/` | Ready: task 4.2 |
| [gatemart-application-setup.md](gatemart-application-setup.md) | OpenCode | `examples/gatemart/` | Ready: tasks 1.1–1.3 |
| [dashboard-login-api-connection.md](dashboard-login-api-connection.md) | GitHub Copilot | `apps/dashboard/` | Ready: the login API was verified against PostgreSQL |

All four work in separate directories and can run at the same time. Give the gateway tasks to a single agent: they share one package and depend on each other.

## How to hand a brief to each tool

| Tool | Where it runs | How to start it |
|---|---|---|
| **Codex CLI** | This machine | Create the worktree from the brief's setup block, `cd` into it, run `codex`, paste the prompt. |
| **Codex cloud** | OpenAI's sandbox | In Codex on the web, pick the NexusGate repository and the `main` branch, paste the prompt without the setup block. It opens a pull request. |
| **GitHub Copilot coding agent** | GitHub's sandbox | Create a GitHub issue, paste the prompt without the setup block as the body, and assign the issue to Copilot. It opens a pull request. |
| **Copilot in VS Code** | This machine | Open the worktree folder in VS Code, switch Copilot Chat to agent mode, paste the prompt. |
| **OpenCode** | This machine | Create the worktree from the brief's setup block, `cd` into it, run `opencode`, choose a model, paste the prompt. |

Cloud agents run in their own sandboxes, so they skip the setup block (no worktree, Docker project or ports to choose).

## Review loop

1. The agent works on its own branch and opens a pull request (or reports back, for local agents).
2. CI must pass.
3. Ask Claude Code to review the pull request: "Review PR #N against its OpenSpec task and AGENTS.md."
4. A human reads the change and merges it. Read authentication, token and password code yourself before merging.
5. After merging, remove the agent's worktree: `git worktree remove ../NexusGate-<agent>`.

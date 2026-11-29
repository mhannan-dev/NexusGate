# Brief: Dashboard login unit tests with Vitest

**Agent:** GitHub Copilot (agent mode in VS Code).
**Directory:** `apps/dashboard/` only.
**Order:** Start from the reviewed login branch `feat/dashboard-login-api` (it contains Claude Code's review fixes), not from `main`.

There is no OpenSpec change for this work; the prompt is its scope. The human owner approved adding Vitest.

## Setup

```bash
git -C E:/DockerProjects/NexusGate worktree add ../NexusGate-copilot-tests -b test/dashboard-login-vitest feat/dashboard-login-api
code E:/DockerProjects/NexusGate-copilot-tests
```

No backend needed: tests stub `fetch`.

## Prompt

```
Add unit tests for the dashboard's login with Vitest, in apps/dashboard.

Read first: AGENTS.md, apps/dashboard/README.md, src/api/auth.ts, src/pages/Login.tsx and
src/state/app.tsx.

Requirements:
- Add Vitest as the only new devDependency (the owner approved it). Do not add Testing Library,
  jsdom, MSW or any other package. Add "test": "vitest run" to package.json and keep
  package-lock.json in sync (npm install, then npm ci must pass).
- Test src/api/auth.ts with a stubbed global fetch (vi.stubGlobal):
  - login: 200 returns the token and expiry; 401 invalid_credentials, 403 account_disabled,
    400 invalid_request and 503 busy become AuthApiError with the right endpoint, status and
    code; a rejected fetch becomes AuthNetworkError; a 200 without token_type "Bearer", with an
    empty token or a non-positive expires_in becomes AuthResponseError; a non-JSON error body
    still yields AuthApiError.
  - loadCurrentUser: sends "Authorization: Bearer <token>" only to /api/v1/auth/me; a malformed
    user becomes AuthResponseError.
- Move the error-to-message mapping in Login.tsx into a pure exported function (for example
  loginErrorMessage(error) in src/api/auth-messages.ts) without changing any message text or
  behavior, and test each branch, including Vite's 502 for an unreachable API and the
  "could not load your account" case for /me failures.
- Tests must not write tokens to logs or storage.
- Document npm test in apps/dashboard/README.md. Do not edit .github/workflows; Claude Code adds
  the CI step when merging.

Verify, and paste each output (in apps/dashboard):
- npm ci
- npm test
- npm run build
Commit with a body listing the change and its verification. Do not push and do not merge.
```

## Done when

- `npm test` passes, every login error path is covered, and `npm run build` still passes.
- `package.json` adds only `vitest`.

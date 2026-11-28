# Brief: Connect the dashboard login to the control-plane API

**Agent:** GitHub Copilot (coding agent through a GitHub issue, or agent mode in VS Code).
**Directory:** `apps/dashboard/` only.
**Status:** Ready. The login API was verified against PostgreSQL (task 4.1 of `add-control-plane-password-login`).

There is no OpenSpec change for this work yet. Treat the prompt below as its scope.

## Setup (Copilot in VS Code only)

```bash
git -C E:/DockerProjects/NexusGate worktree add ../NexusGate-copilot -b feat/dashboard-login-api main
```

Open `E:/DockerProjects/NexusGate-copilot` in VS Code. To test against a real API, run the control plane from the Claude Code worktree or start your own with `COMPOSE_PROJECT_NAME=nexusgate-copilot`, `NEXUSGATE_POSTGRES_PORT=55462` and `NEXUSGATE_CP_ADDR=127.0.0.1:8111`.

## Prompt

```
Connect the NexusGate dashboard's login page to the control-plane login API.

Read first: AGENTS.md, services/control-plane/README.md (API section), and the existing files
apps/dashboard/src/pages/Login.tsx, src/components/UserMenu.tsx, src/state/app.tsx and
src/main.tsx.

Requirements:
- Change only apps/dashboard/.
- Add a Vite dev-server proxy so requests to /api go to the control plane. Read the target from
  an environment variable (default http://127.0.0.1:8081). Do not hard-code the API origin in
  components.
- On submit, call POST /api/v1/auth/login with the email and password. On 200, keep the access
  token in memory (React state), never in localStorage, sessionStorage or logs, and navigate to
  /dashboard.
- Show results with the existing showToast: 401 invalid_credentials and 403 account_disabled as
  errors, 400 invalid_request as a validation error, and a clear message for network failures.
- Load the signed-in user from GET /api/v1/auth/me and show their name and email in UserMenu
  instead of the mock profile.
- Protect the dashboard routes: without a token, redirect to /login.
- Sign out clears the token and returns to /login.
- Keep the "Open dashboard preview" link working without a backend, using the existing mock data.

Verify: npm ci and npm run build pass in apps/dashboard. In the pull request, describe how you
tested login success, a wrong password and sign out against a running control plane.
```

## Done when

- `npm run build` passes, and login, wrong-password and sign-out flows work against a running control plane.
- The token is never written to `localStorage`, `sessionStorage` or logs.

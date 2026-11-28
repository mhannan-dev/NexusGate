# Brief: Connect the dashboard login to the control-plane API

**Agent:** GitHub Copilot (create a GitHub issue with the prompt below and assign it to Copilot).
**Directory:** `apps/dashboard/` only.
**Start after:** task 4.1 of `add-control-plane-password-login` passes (the login API is verified against PostgreSQL).

There is no OpenSpec change for this work yet. Create one before assigning the issue, or treat the prompt below as its scope.

## Prompt

```
Connect the dashboard's login page to the control-plane login API.

Read first: AGENTS.md, services/control-plane/README.md (API section), and the existing files
apps/dashboard/src/pages/Login.tsx, src/components/UserMenu.tsx and src/state/app.tsx.

Requirements:
- Change only apps/dashboard/.
- Add a Vite dev-server proxy so /api requests go to http://127.0.0.1:8081. Do not hard-code the
  API origin in components.
- On submit, call POST /api/v1/auth/login. On 200, keep the access token in memory (React state),
  not in localStorage, and navigate to /dashboard. Show errors with the existing showToast:
  401 invalid_credentials, 403 account_disabled, 400 invalid_request, and a network error.
- Load the signed-in user from GET /api/v1/auth/me and show their name and email in UserMenu
  instead of the mock profile.
- Protect the dashboard routes: without a token, redirect to /login.
- Sign out clears the token and returns to /login.
- Keep the "Open dashboard preview" link working without a backend, using the existing mock data.

Branch: feat/dashboard-login-api
Verify: npm run build passes. Describe in the pull request how you tested login success, a wrong
password and sign out against the running control plane.
```

## Done when

- `npm run build` passes, and login, wrong-password and sign-out flows work against the running control plane.
- The token is never written to `localStorage`, `sessionStorage` or logs.

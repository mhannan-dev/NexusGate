# NexusGate dashboard

The NexusGate management dashboard. Login uses the management API; the management screens still use mocked data from `src/data/mock.ts`, and their changes are lost on reload.

Stack: React, TypeScript, Vite, Tailwind CSS, React Router, Recharts and lucide-react icons.

## Run it

```bash
cd apps/dashboard
npm ci
npm run dev
```

Open http://127.0.0.1:3000. The sign-in page is at `/login`; the dashboard preview is available without the management API through the "Open dashboard preview" link.

The Vite development server proxies `/api` requests to `http://127.0.0.1:8081` by default. Override the target with `NEXUSGATE_MANAGEMENT_API_URL` (`run.ps1` sets it from `NEXUSGATE_CP_ADDR`), for example in PowerShell before starting Vite:

```powershell
$env:NEXUSGATE_MANAGEMENT_API_URL = "http://127.0.0.1:8081"
npm run dev
```

Successful sign-in calls `POST /api/v1/auth/login` and `GET /api/v1/auth/me`. The access token is kept in memory only; refreshing the page signs the user out. The login form does not persist credentials or tokens.

`npm run build` type-checks and builds to `dist/`.

## Screens

| Screen        | What to try                                                                                       |
|---------------|----------------------------------------------------------------------------------------------------|
| Overview      | Switch the time range; hover the charts for values.                                               |
| Routes        | Filter and search; create or edit a route; try a host, path and method that already exist to see the conflict check; toggle a route. |
| Services      | Upstream health, weights and circuit-breaker state.                                               |
| API keys      | Issue a key (the full key is shown once), then revoke one.                                        |
| Policies      | Auth, rate-limit, allowlist and cache policies, with Redis fail-open or fail-closed behavior.    |
| Configuration | Publish the drafts you created and watch both replicas sync; roll back to an older version.     |
| Audit log     | Search and filter administrative actions.                                                         |

The theme toggle in the top bar switches between light and dark mode. The layout also works at phone width.

## Notes

- Chart colors come from a validated, colorblind-safe palette. Every chart with more than one series has a legend and direct labels.
- Status is always shown with an icon and a label, never by color alone.
- Only sign-in uses the management API. The management screens still read `src/data/mock.ts`; they move to API calls with the v0.3.0 route, service and key endpoints.

# Raasta frontend

React 19 + Vite + TypeScript (strict). Design tokens in `src/styles/tokens.css`; Tailwind CSS v4 utilities with shadcn/ui (Radix) components, CSS modules for page layout. Production builds ship `public/staticwebapp.config.json` for Azure Static Web Apps and a service worker for the installable rider app.

## Run

1. Start the backend first (from `backend/`): `go run ./cmd/api` with `DATABASE_URL` and `JWT_SECRET` set. It listens on `http://localhost:8080`.
2. In this folder:

```
npm i
npm run dev
```

Open the URL Vite prints (default http://localhost:5173). Vite proxies `/api` and `/ws` to `localhost:8080`, so there is no CORS setup in dev.

Demo logins (local seed data), password `raasta-demo-123`: `admin@raasta.pk`, `dispatch@raasta.pk`, one per rider as `firstname.lastname@raasta.pk` (e.g. `imran.qureshi@raasta.pk`; full list in `backend/README.md`), customer `ayesha.khan@raasta.pk`. The login page shows quick buttons in dev only.

## Scripts

| Script | What it does |
|---|---|
| `npm run dev` | Dev server with proxy |
| `npm run build` | Type-check then production build to `dist/` |
| `npm run preview` | Serve the built app |
| `npm run typecheck` | `tsc -b --noEmit` |
| `npm run lint` | ESLint |

## Config

`VITE_API_BASE` (see `.env.example`): API origin for production builds. Leave empty in dev.

## Layout

- `src/api/` types mirroring backend DTOs, `apiFetch` client, react-query hooks
- `src/auth/` session store, `AuthProvider`/`useAuth`, `RequireRole`
- `src/realtime/useLiveEvents.ts` WebSocket hook with reconnect and query invalidation
- `src/ui/` shared primitives (Button, StatusPill, Panel, Field, Spinner, EmptyState, Sheet)
- `src/app/` router and `AppShell`
- `src/features/` one folder per screen (login, rider, admin, ...)

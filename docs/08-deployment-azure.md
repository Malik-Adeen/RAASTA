# 08 — Deployment (Azure) and budget

Budget: USD 50–60 Azure for Students credit; must stay up ≥ 3 weeks (through viva after 12 Dec 2026).
Prices below: Azure Retail Prices API, region **Central India**, pulled 2026-11-23 (pay-as-you-go, USD).

## Chosen setup
| Piece | Service / SKU | Unit price | 3 weeks (504 h) | 4 weeks (672 h) |
|---|---|---|---|---|
| Frontend | Static Web Apps — Free | $0 | $0 | $0 |
| API | Container Apps — Consumption, 0.5 vCPU / 1 GiB, **min 1 replica**, max 5 | idle $0.000003 per vCPU-s and per GiB-s; active $0.000024 per vCPU-s; free grant 180k vCPU-s + 360k GiB-s + 2M requests/month | ≈ $7 | ≈ $9 |
| Database | PostgreSQL Flexible Server — Burstable **B1ms** (1 vCPU, 2 GiB), 32 GB storage | $0.0245/h compute + storage | ≈ $15 | ≈ $20 |
| Images | GitHub Container Registry | $0 | $0 | $0 |
| Logs | Log Analytics, daily cap 0.1 GB | small | ≈ $1–2 | ≈ $2 |
| **Total** | | | **≈ $24** | **≈ $31** |

Possible saving: Azure for Students lists 12-month free amounts for new customers, which have included 750 h/month of a Burstable B1MS flexible database. If it applies, the DB line drops to near $0. Check Cost Management after day 1.

Leftover credit (~$25–30) is headroom for the k6 run (scale-out to 5 replicas for an hour costs cents) and for mistakes.

## Why this over a single VM
A single Linux VM running Go + Postgres + Caddy (B2als v2: $0.0246/h + E4 disk $2.64/mo + public IP $0.005/h ≈ $17 for 3 weeks) is cheaper and simpler. Container Apps wins for this project because:
- The k6 demo shows **replicas scaling out** live, which backs the architecture and NFR claims.
- Managed Postgres keeps data across restarts and gives backups. No server patching.
- Both fit the budget; the difference is about $7.
Fallback if credit runs low: move the API + Postgres onto one B2als v2 VM with docker compose.

## Rules
- Keep **min replicas = 1**. Scale-to-zero breaks open WebSockets and adds cold starts in the demo.
- Do not use Container Apps **Dedicated / workload profiles** — they add a $0.10/h management fee (~$73/month).
- Do not create ACR, Application Gateway, Front Door or a NAT gateway.
- Budget alerts at **$30** and **$45** in Cost Management on day one.
- One resource group `rg-raasta`; delete it after grading.
- Region: Central India (lowest latency from Pakistan among priced regions). If the student subscription's region policy blocks it, use UAE North or the nearest allowed region and re-check prices.
- Secrets as Container Apps secrets. CORS: Static Web Apps domain + localhost only.
- Postgres: firewall allows only Azure services + your IP; SSL required.

## Google Maps key
- Use the **Maps Demo Key** (no credit card; personal Gmail account; daily limit; Maps JS rendering, markers, polylines, styling; no Directions/Routes).
- Test the demo flow the day before; if the daily limit is hit the map pauses until the next day.

## Deploy runbook (prepared 3 Dec, not yet run)
Artifacts:
- API image: `backend/Dockerfile`, built with `--build-arg VERSION=<date-or-commit>` (shown by `/healthz` and the first log line, so you can tell which build is live) → push to GitHub Container Registry (`ghcr.io/<user>/raasta-api:<tag>`).
- Frontend: `cd frontend && VITE_API_BASE=https://<api-app>.<region>.azurecontainerapps.io npm run build` → upload `dist/` to Static Web Apps (`swa deploy` or `az staticwebapp`). `staticwebapp.config.json` is copied into `dist/` from `public/`.

API environment (Container Apps; secrets as Container Apps secrets):
| Var | Value on Azure |
|---|---|
| `DATABASE_URL` (secret) | `postgres://<user>:<pw>@<server>.postgres.database.azure.com:5432/raasta?sslmode=require` |
| `JWT_SECRET` (secret) | new 48-byte random value, not the local one |
| `ALLOWED_ORIGINS` | the Static Web Apps URL (comma-separate a custom domain if added) |
| `TRUSTED_PROXY_HOPS` | `1` (Container Apps ingress appends one `X-Forwarded-For` entry) |
| `TRACK_RATE_PER_MIN` | `120` (raise for the k6 run, or k6 traffic from one IP gets 429s) |
| `LOGIN_RATE_PER_MIN` | `10` (set `0` only during a k6 run that logs many users in from one machine, then back to 10) |
| `PORT` | `8080` (ingress target port) |
| `GOMEMLIMIT` | `900MiB` (container has 1 GiB; Go collects garbage before the limit instead of being OOM-killed) |

Container Apps settings: ingress external, target port 8080, transport auto (WebSockets work over HTTP/1.1 upgrade); liveness + readiness probe `GET /healthz`; min 1 / max 5 replicas; 0.5 vCPU / 1 GiB.

Order of steps: Postgres server + `raasta` DB → run API (migrations apply on first start) → seed once from a dev machine (`DATABASE_URL=<azure url> SEED_PASSWORD=... go run ./cmd/seed` in `backend/`) → build and deploy frontend with the API URL → set `ALLOWED_ORIGINS` to the SWA URL → lock the Maps key to the SWA domain (security pass).

Local check of the same image: in `backend/`, `docker compose --profile app up -d --build` starts Postgres and the API image on http://localhost:8081 (reads `JWT_SECRET` from `.env`; Docker HEALTHCHECK runs `/api -healthcheck`). `docker compose --profile app stop api` stops it; plain `docker compose up -d db` still starts only Postgres.

## Security checklist (security pass 3 Dec)
- JWT secret: only from `JWT_SECRET` (API refuses to start without 32+ bytes); never in code or images; Container Apps secret on Azure, a fresh value, not the local one. `.env` files are git-ignored (root, backend, frontend).
- Sign-in rate limit: `LOGIN_RATE_PER_MIN` per client IP and per email; client IP from `X-Forwarded-For` with `TRUSTED_PROXY_HOPS=1`.
- Roles: every non-public route goes through `RequireAuth` with an explicit role list (`internal/http/router.go`); orders, photos, transitions and WebSocket subscriptions also check ownership (`canView`, `Hub.allowed`). Public: login, register, quotes, `/track/*`, `/healthz`. Checked live 3 Dec: customer and rider get 403 on every staff route, a rider gets 404 on another rider's order, no token gets 401. Deactivated riders cannot sign in (403).
- Google Maps key (manual step after the first deploy, in Google Cloud console → Credentials → the Maps key): Application restrictions → Websites, add `https://<swa-name>.azurestaticapps.net/*` and `http://localhost:5173/*` (keep local dev working); API restrictions → Maps JavaScript API (+ Places API, used by booking street search). The key ships in the frontend bundle by design; the referrer lock is what protects it.

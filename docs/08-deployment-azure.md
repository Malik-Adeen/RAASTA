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

## Live deployment (12 Dec 2026)
| Piece | Where |
|---|---|
| Frontend | https://blue-glacier-0bd551e00.3.azurestaticapps.net (Static Web Apps Free, `raasta-web`, East Asia; SWA has no Central India / UAE region, it is a global CDN anyway) |
| API | https://raasta-api.victoriousglacier-48bc9e66.uaenorth.azurecontainerapps.io (`raasta-api` in env `raasta-env`, **UAE North**, Consumption-only, 0.5 vCPU / 1 GiB, min 1 / max 5, HTTP scale rule 50 concurrent requests, liveness + readiness on `/healthz`) |
| Database | `raasta-pg-96f1b4` PostgreSQL 16 Flexible, Burstable B1ms, 32 GB, **UAE North**, DB `raasta`; firewall: Azure services + the dev machine IP; `azure.extensions = PGCRYPTO` |
| Image | `ghcr.io/malik-adeen/raasta-api` (public), built by `.github/workflows/api-image.yml` on push to `backend/**`; tags `latest` and `<UTC time>-<sha>` |
| Logs | Log Analytics `raasta-logs-uae`, daily cap 0.1 GB |
| Subscription | Azure for Students (~USD 100 credit, no card: Azure stops resources when the credit runs out instead of charging) |

Secrets (DB admin password, JWT secret) live only in `.env.azure` at the repo root (git-ignored) and as Container Apps secrets.

What changed from the plan, and why:
- **UAE North, not Central India.** Central India lists B1ms but creating it fails with `SkuNotAvailable` for this student subscription. UAE North accepted it, and the API was moved next to the DB (one region keeps DB round trips under a millisecond). From Pakistan UAE North is about as close as Central India.
- **DB stays on PostgreSQL Flexible B1ms.** Azure for Students includes 750 h/month of B1MS + 32 GB storage free for 12 months, which covers one server running all month, so the DB line should be about $0 (check Cost Management after day 1). Cheaper options were worse: Postgres in a container loses data on restart (or needs Azure Files), and an outside free host (Neon etc.) breaks the "all on Azure" story and adds latency.
- **Consumption-only environment, created with `--environment-mode ConsumptionOnly`.** The CLI now defaults new environments to "Express" (preview), which has no autoscaling yet; the k6 run needs scale-out to 5.
- **pgcrypto** must be allow-listed on Azure (`az postgres flexible-server parameter set -n azure.extensions -v PGCRYPTO`) or migration 0001 fails.
- **No budget alerts.** The Budgets API rejects this offer type; the student credit is a hard cap, so there is no overspend risk. Check the balance at https://www.microsoftazuresponsorships.com/balance.

Redeploy:
- API: push to `backend/**` (or run the `api-image` workflow), then `az containerapp update -g rg-raasta -n raasta-api --image ghcr.io/malik-adeen/raasta-api:<tag>`.
- Frontend: `cd frontend && VITE_API_BASE=<api url> npm run build && npx @azure/static-web-apps-cli deploy ./dist --deployment-token "$(az staticwebapp secrets list -g rg-raasta -n raasta-web --query properties.apiKey -o tsv)" --env production`.
- Reseed: `cd backend && source ../.env.azure && DATABASE_URL="postgres://$PG_ADMIN:$PG_PASSWORD@$PG_SERVER.postgres.database.azure.com:5432/raasta?sslmode=require" SEED_PASSWORD=$SEED_PASSWORD go run ./cmd/seed -reset` (needs your current IP in the DB firewall).

## Why this over a single VM
A single Linux VM running Go + Postgres + Caddy (B2als v2: $0.0246/h + E4 disk $2.64/mo + public IP $0.005/h ≈ $17 for 3 weeks) is cheaper and simpler. Container Apps wins for this project because:
- The k6 demo shows **replicas scaling out** live, which backs the architecture and NFR claims. Live events reach every replica's WebSockets through `relay/relay.go` (Postgres LISTEN/NOTIFY, no extra Azure service, no extra cost). Demo-day script: `10-demo-load-test.md`.
- Managed Postgres keeps data across restarts and gives backups. No server patching.
- Both fit the budget; the difference is about $7.
Fallback if credit runs low: move the API + Postgres onto one B2als v2 VM with docker compose.

## Rules
- Keep **min replicas = 1**. Scale-to-zero breaks open WebSockets and adds cold starts in the demo.
- Do not use Container Apps **Dedicated / workload profiles** — they add a $0.10/h management fee (~$73/month).
- Do not create ACR, Application Gateway, Front Door or a NAT gateway.
- Budget alerts were planned at $30 / $45, but the Budgets API rejects the Azure for Students offer; the credit is a hard cap instead (see Live deployment).
- One resource group `rg-raasta`; delete it after grading.
- Region: planned Central India; **deployed in UAE North** because Central India refused B1ms for this subscription (see Live deployment).
- Secrets as Container Apps secrets. CORS: Static Web Apps domain + localhost only.
- Postgres: firewall allows only Azure services + your IP; SSL required.

## Google Maps key
- Use the **Maps Demo Key** (no credit card; personal Gmail account; daily limit; Maps JS rendering, markers, polylines, styling; no Directions/Routes).
- Test the demo flow the day before; if the daily limit is hit the map pauses until the next day.

## Deploy runbook (prepared 3 Dec, run 12 Dec; see "Live deployment" above for what differed)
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

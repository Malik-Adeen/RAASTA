# CLAUDE.md — Raasta (Parcel Tracking & Delivery System)

Read this first, every session. It is the entry point to the project's memory.

## What this is
SDA Lab project (Bahria University, Fall 2026, 40 marks, due **12 Dec 2026**).
Topic #6 from the course list: **Parcel Tracking & Delivery System**, product name **Raasta**.
Groups of 3; every member must be able to explain the whole system in the viva.

## Read order
1. `docs/00-brief.md` — what the instructor grades. Never drift from it.
2. `docs/PROGRESS.md` — where we are, what is next.
3. `docs/DECISIONS.md` — settled choices. Do not reopen them without new evidence.
4. The doc for the task at hand:
   - Requirements → `docs/01-requirements.md`
   - Features / scope → `docs/02-features.md`
   - Architecture → `docs/03-architecture.md`
   - Design patterns → `docs/04-design-patterns.md`
   - Data model / state machine → `docs/05-data-model.md`
   - API + WebSocket events → `docs/06-api.md`
   - Frontend look and screens → `docs/07-ui-spec.md`
   - Azure hosting + budget → `docs/08-deployment-azure.md`
   - k6 load test → `docs/09-load-testing.md`
   - Demo-day live load test script → `docs/10-demo-load-test.md`
   - UML (PlantUML) → `docs/uml/README.md`

## Hard rules
- **Consistency is graded.** UML, architecture doc, patterns doc and code must match. If you change one, update the others in the same session and log it in `DECISIONS.md`.
- **Architecture style is Event-Driven** (with layered internals in the Go service). Code must visibly reflect it: an in-process event bus, publishers, subscribers.
- **Five patterns are committed** (Factory Method, Adapter, Observer, State, Strategy). Each must live in a clearly named file and be referenced in `04-design-patterns.md` with file paths.
- **No simulation feature in the product.** Load and rider movement for demos come from k6 scripts outside the app.
- **Budget:** about USD 50 of Azure credit must last 3+ weeks. Do not add paid Azure services without logging cost in `08-deployment-azure.md`.
- **Google Maps Demo Key** only: Maps JavaScript API rendering, markers, polylines. No Directions/Routes API. Route geometry comes from our backend.
- Secrets go in `.env` (git-ignored). Never commit keys.
- Small, reviewable changes. Run tests before saying something is done; paste the real command output.

## Session protocol
At the end of every working session:
1. Update `docs/PROGRESS.md` (done / in progress / next / blockers).
2. Add any new decision to `docs/DECISIONS.md` with date and reason.
3. If a doc no longer matches the code, fix the doc.

## Repo layout
```
SDA-Project/
  CLAUDE.md
  docs/            project memory (this folder)
  backend/         Go service (REST + WebSocket)
  frontend/        React + Vite + TypeScript dashboard
  loadtest/        k6 scripts
  (deploy)         backend/Dockerfile + backend/docker-compose.yml (profile app); frontend/public/staticwebapp.config.json; runbook in docs/08
```

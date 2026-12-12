# Progress

Update at the end of every session.

## Done
- 2026-11-23 Topic chosen: #6 Parcel Tracking & Delivery System ("Raasta").
- 2026-11-23 Dashboard design approved (Dispatch dashboard v2, light).
- 2026-11-23 Docs scaffold created (this folder).

## Done (12 Dec)
- **Live on Azure.** Web https://blue-glacier-0bd551e00.3.azurestaticapps.net , API https://raasta-api.victoriousglacier-48bc9e66.uaenorth.azurecontainerapps.io (UAE North; Postgres B1ms; image from GHCR via `.github/workflows/api-image.yml`). Seeded (40 orders, 9 riders, password `raasta-demo-123`). Checked: `/healthz` db ok; login 200 for admin, dispatcher, customer, rider (~0.2 s from Pakistan); CORS allows only the SWA origin + localhost; WebSocket `rider.location` reaches the dispatcher 62 ms after the ping; public tracking page renders map, timeline and rider photo with no console errors. Not yet clicked through as a signed-in user in a browser. Maps key not locked yet (by choice, until after the demo). Details in 08.
- **k6 on Azure (report evidence).** New `stress` profile in `loadtest/main.js` (ramps to 665 VUs over 8 min, aborts early if it falls over). Smoke passed (p95 144 ms). Stress 06:33–06:43 UTC: 198,010 requests, 0 failed, p95 148 ms for the run, WS event p95 49 ms, 145 deliveries, every threshold passed; replicas scaled 1→5. Breaking point about 650 VUs / 800 req/s (30 s p95 380 ms), most likely the laptop's downlink (10 MB/s) rather than Azure (replica CPU at most 50%, Postgres 59%). Found: live events do not cross replicas (in-process bus). Evidence in `docs/evidence/`, write-up in 09. After: `TRACK_RATE_PER_MIN` back to 120, DB reseeded, admin + dispatcher sign-in checked.
- **Cross-replica live events fixed.** `backend/internal/relay/relay.go`: an Observer that sends bus events to the other replicas via Postgres LISTEN/NOTIFY and gives their events to the local hub only. Unit and integration tests (two relays on one DB) pass; `go test -race ./...` passes on all 16 packages. Docs 03, 04, 06, 08, 09 and UML (architecture, class, Observer, sequence 3) updated and re-rendered. Image `ghcr.io/malik-adeen/raasta-api:20261212-0717-ec848a5` is built, but **not deployed yet** (waiting for the user's OK to change the live app). Demo-day guide: `docs/10-demo-load-test.md`; check script `loadtest/verify-relay.js`.

## Done (11 Dec)
- Root `README.md` for the public GitHub repo: light/dark banner (`docs/readme/`), badges, 7 app screenshots captured from the running app (`docs/screenshots/*.webp`), Mermaid event-flow and state diagrams, UML gallery, run steps, local k6 results. Found while capturing: the rider task page (`/rider/task/:id`) is wider than a 390 px phone screen (step tracker and status pill clipped on the right).
- k6 load testing with live Grafana dashboards (local, before Azure): `loadtest/main.js` (scenarios `browse`, `track` + WebSocket latency, `riders`, `book` full lifecycle with photos and OTP; profiles `smoke`, `demo`, `load`; one login per account in `setup()`), `loadtest/run.sh`, `loadtest/docker-compose.yml` (InfluxDB 1.8 + Grafana 13.4 with a provisioned "Raasta — k6 load test" dashboard; k6 2.4.0 in Docker). Run on Omarchy against the local API (seeded, `TRACK_RATE_PER_MIN=0`): smoke, demo and load all pass every threshold; load = 230 VUs, 64,797 requests, p95 8.4 ms, 0% failed, WS event p95 7 ms, 230 deliveries through the full State machine (table in 09). Summaries in `loadtest/results/`.

## Done (8 Dec)
- 12 Dec: report updated: real app screenshots in Task 5 OUTPUT (booking screenshot dropped, none exists), new 5.5 Deployment on Azure and 5.6 Load testing (k6 stress results + Grafana dashboard), NFR result line, replica limitation in 3.7. 28 pages, schema validation passed. Only the cover names/enrollments remain.
- Report drafted from the course template: `docs/report/Raasta-Report.docx` (+ PDF, 23 pages). Cover, objectives, tools, then Task 1 requirements, Task 2 all 17 UML diagrams, Task 3 architecture, Task 4 five patterns with class diagrams and code, Task 5 implementation, references. Placeholders left: group names and enrollments (cover; "BSCS-1C" kept from the template), 7 screenshots (Task 5 OUTPUT), k6 numbers and Azure URL (red line in 1.5). Regenerate with `docs/report/src/build.py` + `content.py` (paths inside point at the scratch folder; adjust before rerunning). Schema validation passed.
- UML report pass: 7 diagrams fixed and re-rendered (see DECISIONS 2026-12-08).

## Done (3 Dec)
- Use case diagrams: removed the 4 unbuilt use cases and the priority legend; every remaining use case checked against the app and given an FR number (FR19 added). Re-rendered.
- Pre-Azure verification: every doc checked against the code. Patterns (all classes and files exist), API (every route documented), data model (matches the live schema), architecture (event wiring, dependency rule: no service imports a subscriber). Fixed: 9 UML issues (admin use case listed an unbuilt on-time report; dispatcher "Create order" marked built; `AdminService` / `OrderHandler` / `EventBus` names replaced by real ones; AlertService wrongly shown reacting to `order.created`; observer missing `rider.areas_changed`; hub subscriptions; Places API on the architecture diagram; deprecated skinparam banner on the sequence diagrams); stale notes in 01, 02, 05, frontend README, CLAUDE.md; references filled; k6 accounts and limits added to 09. All 17 diagrams re-rendered. `go vet`, `go test -count=1 ./...` (15 packages, incl. store on Postgres), typecheck, lint, build and `docker build` pass.
- Container: self-healthcheck (`api -healthcheck`), version in `/healthz`, cached builds, labels, `IdleTimeout`, compose `app` profile. Verified: `docker compose --profile app up -d --build` → container `healthy`, `/healthz` shows the stamped version; `docker stop` → graceful shutdown, exit 0 in 2 s.
- Demo accounts: riders sign in as `firstname.lastname@raasta.pk`, one customer `ayesha.khan@raasta.pk`; reseeded; all 9 riders' task lists match the DB.
- Security pass: login/register rate limit (`LOGIN_RATE_PER_MIN`), deactivated riders blocked at sign-in, role/ownership audit of every route (live-checked: 403 for wrong roles, 404 for another rider's order, 401 without a token), root `.gitignore`. Tests: `auth` disabled-rider test, `http/login_limit_test.go`. Maps key referrer lock documented as a post-deploy console step.
- Deploy readiness: `backend/Dockerfile` + `.dockerignore` (distroless, non-root, 23.7 MB), `frontend/public/staticwebapp.config.json`, `TRUSTED_PROXY_HOPS` (client IP from `X-Forwarded-For` behind Azure ingress, `clientip_test.go`), `apiUrl()` for photo URLs when the API is on another origin. Verified: image built and run against local Postgres (migrations, `/healthz` ok, login 200, CORS for the configured origin, rate limit per real client IP with a forged left `X-Forwarded-For` ignored); a build with `VITE_API_BASE=http://localhost:8081` on :4173 loaded tracking data, parcel and rider photos and opened the WebSocket against the container. `go vet`, `go test ./...`, typecheck, lint, build pass. Runbook in `08-deployment-azure.md`.

## Done (2 Dec)
- Daily report FR18 (2 Dec): `GET /reports/daily`, `store/reports_repo.go` `DailyReport`, `admin/daily.go`; `/reports` page (KPIs, sortable riders table, failure reasons, by hour, by area, print stylesheet). Go tests (service dates, handler guard/validation, store integration on `raasta_test`); frontend typecheck, lint, build pass. Browser-checked 3 Dec: 2 Dec report shows 9 delivered / 6 failed, matching the per-rider, per-area and per-hour tables; today shows the empty state.
- Rider app installable (PWA) + offline photo queue (2 Dec): `public/manifest.webmanifest`, icons, hand-written `public/sw.js` with build-time precache list (plugin in `vite.config.ts`), `features/photos/offlineQueue.ts` + `useOfflineQueue`, Install app on Profile, Offline / "N photos waiting" chips in `RiderShell`. Typecheck, lint, build pass; offline queue browser-checked 3 Dec on the prod preview (photo saved to IndexedDB on a failed upload, uploaded by the 30 s retry, server has it). Service worker / install not testable in the in-app pane; check in Chrome or on a phone.
- FR13 notifications (2 Dec): `notify/notify.go` Observer subscriber (assigned, picked_up, in_transit, out_for_delivery, delivered, failed, rescheduled, returned, cancelled) writes `notifications` rows and publishes `notification.created` to the owner's socket only; log-only `EmailSender` stub; `GET /notifications`, `POST /notifications/{id}/read`, `POST /notifications/read-all`; migration 0007; customer bell in `AppShell` with unread badge, popover list, live toast. Go tests added (service, handlers, hub routing, store). API needs a restart.
- Alerts: auto-resolve on cause removal, `alert.resolved` WS event, per-alert fixing action, Dismiss with 30 min snooze (DECISIONS 2026-12-02, migration 0005).
- UML recheck: 5 mismatches fixed (see DECISIONS 2026-12-02). `architecture.puml` drawn; 03 has alternatives + justification.
- `backend/`: Go module, `cmd/api` (healthz, graceful shutdown), events bus (Observer), order state machine (State), AuditLog subscriber, Postgres schema `0001_init.sql` + migration runner. `go test -race ./...` passes; store integration test passes on Postgres 16.
- Backend features (2 Dec, local PC, Opus architect + Sonnet workers): `geo` Adapter (SimpleGrid + OSRM, Islamabad gazetteer), `pricing` Factory Method, `assignment` Strategy (nearest, least_loaded, zone), `OrderService` (book/assign/transition, optimistic concurrency), `RiderService` (location), `auth` (bcrypt + JWT HS256, role middleware), all REST routes in 06, `ws.Hub`, AlertService (+60 s sweep), ETAService, KPIs, `cmd/seed` (40 orders, every status). Verified: `go vet` clean; `go test ./...` all 14 packages ok; 5 store integration tests pass on Postgres 16 (Docker, `raasta_test` DB); end-to-end smoke on the running API: book → zone auto-assign → illegal deliver 409 → pickup/depart/out_for_delivery → wrong OTP 422 → deliver 200; rider location ping reaches a public `?trackingId=` WebSocket as `rider.location` + `order.eta_changed`.
- UML PNG/SVG re-rendered via kroki.io for the 7 changed diagrams (user-approved cloud render).
- Frontend (2 Dec, 7–8 Dec scope pulled forward): `frontend/` Vite React 18 TS — tokens from 07, typed API client + react-query, auth + role guards, live WebSocket hook, login; **rider view** (task list, state-machine buttons, OTP entry, fail reasons, opt-in GPS sharing, live new-task toast); **admin page** (riders table, add rider, activate/deactivate, hubs); **3D parcel** (R3F, lazy, label + barcode + status sticker, reduced-motion aware). Verified: typecheck, lint, build clean; in the browser against the real API: rider login → task sheet with 3D parcel → wrong OTP shows error → right OTP delivers; admin add rider (duplicate email → message) and deactivate.
- Frontend complete for every P0 screen (2 Dec, wave 2): **dispatch dashboard** (KPIs, featured order with 3D parcel + Google map, alerts with resolve, recent orders), **orders page** (status chips, zone/rider/date filters, search, detail panel with assign / auto-assign by strategy / every dispatcher action, timeline), **customer** (register, 2-step booking with live quote + pin on map + 3D preview, delivery code shown once, My parcels with cancel), **public tracking** (`/track`, `/track/:id`: progress, updates, live Google map with travelled/remaining route + rider marker + ETA, 3D parcel, share link). Backend: `GET /orders/mine`. Google Maps key lives in `frontend/.env.local`; without a key or on auth failure the map falls back to an SVG map. Verified in the browser against the real API: zone auto-assign 409 message, least-loaded assigns and the table updates live, register → book (quote changes with service) → track → cancel, rider location POSTs move the rider marker on a public tracking page. Fixed while testing: one-point map zoom (booking pin), table showed "House 29" instead of the area, raw "alert raised" in the timeline, drop pin under the zoom control. typecheck, lint, build clean.
- 2 Dec, round 3 (student's requests):
  - **Booking map:** it jumps to the chosen area, and street search (Google Places) fills the address, area and pin.
  - **Parcel photos:** the rider takes a pickup and a delivery photo, required in the rider UI. The backend stores them with migration 0003, `POST /orders/{id}/photos/{stage}`, the public image route and the `order.photo_added` event. Photos show on the order card, rider sheet and tracking page.
  - **Review fixes:**
    - Admin can do everything a dispatcher can.
    - Cancel is allowed until pickup.
    - The customer can see the delivery code again.
    - Dispatchers get a read-only Riders page at `/riders`.
    - One date and money format across the app.
    - An error screen replaces the blank page.
    - The "No location yet" map badge.
    - Tracking photo padding fixed.
  - **Dark theme:** a System / Light / Dark switch, with a dark Google map. See 07 "Dark theme".
  - **Verified:**
    - Browser checks for area jump, street pick, rider delivery-photo upload (generated image), photo on the public tracking page, customer delivery code sheet, and dark tracking, orders and dashboard pages.
    - API checks that admin gets 200 on KPIs, alerts and strategies, and that the code is returned to the owner only.
    - `go vet` and `go test ./...` pass for all 14 packages, and the store integration tests pass. Frontend typecheck, lint and build are clean.
    - UML re-rendered: state, activity, class-domain, and use cases 1, 2 and 4.
- 2 Dec, round 4 (student's requests): 3D parcel removed from the app and packages uninstalled (photos only); KPI count-up + change highlight; dashboard "Auto-assign next" really assigns (least loaded); dashboard map fills its card; timeline wording ("Assigned → Picked up" status line, photo-taken lines). Verified: typecheck, lint, build clean; browser check of the dashboard, orders and tracking pages. Docs 01, 02, 03, 07 and references cleaned of 3D.
- 2 Dec: 179 test photos split by use: 32 pickup + 32 delivery for the seed (`backend/cmd/seed/photos`), 115 for k6 (`loadtest/fixtures/k6-photos`, 35 real CC0/PD with credits + 80 AI tiles). Image-gen prompts and `split-grids.ps1` in `loadtest/fixtures`. See 09.

- 2 Dec, rider verification photo + photo seed: migration 0004 (`riders.photo`), `PUT/GET /riders/{id}/photo`, public `GET /track/{id}/rider-photo` and `rider` block in `/track` (only while the parcel is with the rider), event `rider.photo_updated`; avatars on the riders page, order card, rider header and a "Your rider" panel on the tracking page. Seed: 9 named riders with portraits, pickup/delivery photos on collected/delivered orders, `-reset` flag, refuses non-empty DB. Docs 02-06, DECISIONS and three UML diagrams updated.

- 2 Dec, area management + live rider map: migration 0006 `rider_areas`, `GET /areas`, `PUT /riders/{id}/areas`, `GET /riders/live`, event `rider.areas_changed`, ZoneStrategy over rider areas, geo helpers (`IsArea`, `CanonicalArea`, `NearestAreas`), seed gives every rider 1-2 neighbouring areas (F-6, E-11, PWD uncovered). Frontend: area chips and picker on the Riders page and Add rider form, `/areas` page (table, area markers, droplet rider pins with hover card). Docs 01-07, DECISIONS and UML (class-domain, strategy, use cases 3 and 4) updated. Checked in the browser on 2 Dec (see below).

- UI overhaul phase 1 (2 Dec): shadcn/ui + Tailwind v4 mapped to our tokens, fixed-height app shell (Sign out always visible, mobile menu sheet), in-page photo lightbox, AlertDialog confirmations, Sonner toasts, skeleton loading, tooltips on icon buttons and disabled buttons, `/` focuses the main search, per-route page titles, Popover+Command area picker, ScrollArea for inner scroll regions. See 07 (Components) and DECISIONS. Phase 2 (motion) and phase 3 (performance, bundle) still to do.
- UI overhaul phases 2 and 3 (2 Dec): CSS-only motion with tokens in `styles/motion.css` (page, card and row entrances, popup enter/exit, press feedback, image fade-in, pin drop; reduced motion keeps opacity only). Speed: every page lazy-loaded, vendor chunks, prefetch on hover, Maps JS only where a map mounts; entry chunk 697 kB to 12 kB, /login first load 213 to 156 kB gzip, no >500 kB warning. Browser fixes during the check: page titles were reset by RequireRole, KPI strip clipped on phones, tracking panels shrank on phones, table scrolled sideways inside ScrollArea (root now `overflow-clip`), sticky rider name column, dark-mode link contrast (`--link`), crash when leaving a page with a quota-broken Google map. Area hover-card placement and the Areas map are still unverified on a live Google map (Demo Key quota spent today). Area management + live rider map have now been checked in the browser (fallback map).
- 2 Dec, rider app: `/rider` is now a mobile-first app (Tasks, Task page, History, Profile) with always-visible pickup and delivery photo slots (camera or gallery), step tracker, today's stats, switch for location sharing. Backend `GET /riders/me` and `GET /riders/me/history`. Typecheck, lint, build and Go tests pass; not yet checked in a browser or on a phone (API needs a restart for the new endpoints).

## In progress
- Nothing open locally. Pre-Azure verification done 3 Dec (see Done).

## Next
0. Deploy the relay image to Azure, run `loadtest/verify-relay.js` with min replicas 3, set min back to 1, reseed.
1. Sign in on the live site as each role and click through the demo flow once (Sunday), and check the Maps Demo Key quota on the SWA domain.
2. Optional after the demo: lock the Maps key to the Static Web Apps domain (08, security checklist).
3. Report: fill names, screenshots, k6 results and Azure URL into `docs/report/Raasta-Report.docx`; viva prep.
4. Still to ask the instructor: three or five UML diagrams? (All five kinds are drawn.)

## Blockers / open questions
- `-race` needs CGO (gcc) on Windows; tests run without it here.
- UML count (3 vs 5): instructor question.

## Timeline (deadline 12 Dec)
| Dates | Goal |
|---|---|
| 24–27 Nov | Requirements + UML drafts, backend skeleton, DB schema, event bus, state machine |
| 28 Nov–3 Dec | Orders, pricing, assignment, WebSocket, dashboard UI with Google map + parcel photos |
| 4–7 Dec | Tracking page, booking, rider view, deploy to Azure |
| 8–10 Dec | k6 runs, evidence, report write-up, UML final |
| 11 Dec | Buffer, rehearse demo + viva |
| 12 Dec | Submit |

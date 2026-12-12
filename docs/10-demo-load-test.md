# 10 — Demo day: live load test in front of the instructor

About 10 minutes in total: 2 to set up, 6 to 7 for the run, 1 to wrap up. Use the `load` profile. It ramps to about 230 users in 6 minutes, takes the API from 1 to several replicas, and stays green (p95 about 100 ms from Pakistan, 0% errors). Don't use `stress` live. It runs for 9 minutes and is built to reach the breaking point.

## The night before
1. Check that `docs/09` and `docs/evidence/` are committed. If the live run goes wrong, the 12 Dec Azure run is the backup evidence.
2. Reseed so the demo starts clean (command in 08, "Reseed"). The `book` scenario leaves delivered orders behind.
3. Check that the API runs the relay build: `az containerapp show -g rg-raasta -n raasta-api --query "properties.template.containers[0].image" -o tsv` must show the 12 Dec relay image tag or later. Without it, the tracking page misses rider moves once Azure adds a second replica.

## 15 minutes before
1. Start Docker, then run `cd loadtest && docker compose up -d influxdb grafana`.
2. Raise the tracking limit for the run. Every k6 tracker comes from one laptop IP, so without this they get 429s:
   `az containerapp update -g rg-raasta -n raasta-api --set-env-vars TRACK_RATE_PER_MIN=100000`
   (This starts a new revision. Wait until `/healthz` answers.)
3. Make sure min replicas is 1, so the audience sees the scale-out happen: `az containerapp show -g rg-raasta -n raasta-api --query properties.template.scale`.
4. Get a tracking ID of a parcel that is on the road. Sign in as `dispatch@raasta.pk` (password `raasta-demo-123`), go to Orders, filter "In transit", and copy its tracking ID.

## Windows to open, in this order (left to right on the screen)
| # | Window | Where | Set it to |
|---|---|---|---|
| 1 | Terminal | `loadtest/` | `BASE_URL=https://raasta-api.victoriousglacier-48bc9e66.uaenorth.azurecontainerapps.io ./run.sh load` typed, but not yet run |
| 2 | Grafana | http://localhost:3000 (opens the "Raasta — k6 load test" dashboard) | Time range "Last 15 minutes", refresh 5 s |
| 3 | Azure portal: replicas | Container App `raasta-api` → Application → **Revisions and replicas** → open the active revision → Replicas | Refresh by hand; it is the most up-to-date replica count |
| 4 | Azure portal: metrics | `raasta-api` → Monitoring → **Metrics** → add **Replica Count** (max), **Requests** (sum), **CPU Usage** (max), time "Last 30 minutes" | Azure Monitor runs 1 to 3 minutes behind; tell the audience that |
| 5 | Public tracking page | https://blue-glacier-0bd551e00.3.azurestaticapps.net/track/<tracking ID> | Map visible, rider marker on screen |
| 6 (optional) | Dispatcher dashboard | Same site, signed in as dispatcher | Map and KPIs update live |

## Run order and what to point at
| Time | What happens | Point at |
|---|---|---|
| 0:00 | Press Enter in the terminal. | "k6 is outside the product. It drives the real API on Azure the way customers, riders and dispatchers would." |
| 0:00–1:00 | `setup()` signs in 11 accounts once and shares the tokens. The 11th sign-in waits about 60 s. | This is the sign-in rate limit (10 per minute) working; it's a security feature, not a bug. |
| 1:00–2:00 | Users ramp up. | Grafana **Active VUs** and **Requests / s** climb. **p95 response time by endpoint** stays flat. |
| 2:00–3:00 | Azure adds replicas (scale rule: 50 concurrent requests per replica). | Window 3: replicas go from 1 to 2 or more. That's horizontal scaling under load. |
| 3:00–5:00 | Full load, about 230 users. | Window 5: **the rider marker keeps moving** while several replicas run. Explain: a rider's ping can land on one replica and the tracking page's socket on another; `relay/relay.go` (an Observer on the event bus) sends each event through Postgres `LISTEN/NOTIFY` to the other replicas' hubs. Grafana **WebSocket: live event latency** shows the event arriving within tens of ms. |
| 5:00 | Show the numbers. | Grafana top row: **Failed requests 0%**, p95 in ms, **Deliveries completed** (each one went through the whole State machine with photos and the OTP). Window 4: Requests and CPU charts. |
| 6:00–7:00 | Ramp-down; k6 prints its summary. | Terminal: every threshold has a ✓ (p95 < 300 ms, errors < 1%, WS connect < 500 ms, WS event < 250 ms, checks > 99%). |
| After | Replicas drop back to 1 after the 5-minute cooldown. | Optional: Window 3 later. |

Lines that tie it to the course:
- **Event-driven style:** one rider ping is published once and reaches the ETA service, the audit log, the hub, and the relay, without the publisher knowing any of them (Observer).
- **NFR1 (performance):** p95 under 300 ms at about 230 concurrent users. On 12 Dec the system went up to 665 users and 800 req/s before p95 passed 300 ms, and that limit came from the laptop's network, not Azure (`docs/09`).

## Afterwards (the same day)
1. `az containerapp update -g rg-raasta -n raasta-api --set-env-vars TRACK_RATE_PER_MIN=120`
2. Reseed (08, "Reseed").
3. `cd loadtest && docker compose down`. Add `-v` only if you no longer need the Grafana data.

## If something goes wrong
| Symptom | Cause | Fix |
|---|---|---|
| Grafana shows "No data" | Wrong time range or influxdb not started | Set "Last 15 minutes"; `docker compose up -d influxdb grafana` |
| Many 429s on `GET /track` | Tracking limit not raised | Step 2 of "15 minutes before" (needs a new revision, about 30 s) |
| Replicas stay at 1 | Load too low, or the portal is behind | Refresh the Replicas page; the scale rule polls every 30 s |
| Rider marker frozen on the tracking page | That parcel's rider has no pings in the `riders` scenario | Pick another "In transit" parcel; the dispatcher map always shows movement |
| Laptop Wi-Fi is weak | Weak upload or download speed limits k6 first | Use a phone hotspot or a cable, or fall back to the 12 Dec screenshots in `docs/evidence/` |

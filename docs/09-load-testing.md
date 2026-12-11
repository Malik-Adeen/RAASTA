# 09 — Load testing with k6 (run from the laptop)

Not a product feature. Lives in `loadtest/`. Used for the demo and to back NFR1.

**Status (11 Dec):** `loadtest/main.js` written and run against the local API (smoke + demo profiles pass every threshold). Live results stream into InfluxDB 1.8 and a provisioned Grafana dashboard (`loadtest/docker-compose.yml`). Next: run the `load` profile against Azure and save the evidence.

## Files
| Path | What |
|---|---|
| `loadtest/main.js` | k6 script: 4 scenarios, 3 profiles (`smoke`, `demo`, `load`), thresholds |
| `loadtest/run.sh` | Starts InfluxDB + Grafana if needed, runs k6 in Docker (`grafana/k6:2.4.0`, host network), writes `results/summary-<profile>-<time>.json` |
| `loadtest/docker-compose.yml` | `influxdb:1.8` (db `k6`, port 8086), `grafana/grafana:13.4.0` (port 3000, anonymous admin), `k6` runner (profile `run`) |
| `loadtest/grafana/` | Provisioned datasource (`k6-influxdb`) and dashboard **Raasta — k6 load test** (home dashboard) |

Nothing to install on the laptop except Docker: k6 runs in its container. k6 2.4 marks the InfluxDB output deprecated (removal planned for k6 v3), so the image is pinned.

## Accounts and API limits the scripts must respect
- Logins (password `raasta-demo-123`): dispatcher `dispatch@raasta.pk`; customer `ayesha.khan@raasta.pk`; 9 riders `imran.qureshi`, `usman.tariq`, `hira.javed`, `faisal.mehmood`, `kamran.akhtar`, `ali.haider`, `zainab.raza`, `saad.iqbal`, `hamza.yousaf` `@raasta.pk`. With more rider VUs than riders, log each rider in once in `setup()` and share the tokens (VU *n* uses rider *n mod 9*); a rider only sees and moves its own orders.
- Sign-in limit: `LOGIN_RATE_PER_MIN` (default 10 per IP and per email). Logging in inside the VU loop from one laptop will get 429s: log in once in `setup()`, or set `LOGIN_RATE_PER_MIN=0` for the run and back to 10 after.
- Public tracking limit: `TRACK_RATE_PER_MIN` (default 120 per IP). The `track` scenario from one laptop needs it raised (e.g. 100000) for the run.
- Deactivated riders get 403 at sign-in; keep all 9 active.

## Scenarios
`setup()` logs in the dispatcher, the customer and the 9 riders once (waits out a 429 if the sign-in limit trips), reads each rider's id from `GET /riders/me`, and collects tracking IDs of parcels on the road. Every VU uses those shared tokens; no VU logs in.

| Scenario | What it does | `smoke` | `demo` | `load` |
|---|---|---|---|---|
| `browse` | Dispatcher: GET /dashboard/kpis, /alerts, /orders with a status filter, /orders/{id} | 1 | 3 | ramp 0→100 |
| `track` | Public: GET /track/{id}, then `/ws?trackingId=` held 60 s (`WS_HOLD_MS`); times every event (`ws_event_latency`) | 1 | 5 | ramp 0→80 |
| `riders` | Rider *n mod 9*: GET /riders/me/tasks, walks the route of a parcel on the road, POST /riders/me/location every 2 s | 1 | 9 | 20→40 |
| `book` | Customer POST /quotes + POST /orders; dispatcher auto-assign (`least_loaded`, 409 = no rider is expected); the assigned rider does pickup + pickup photo, depart, pings, out_for_delivery, delivery photo, deliver with the OTP | 1 iteration | 2 | 10 |

`smoke` runs 30 s, `demo` 15 min (`DURATION=`), `load` 6 min, about 230 VUs at peak. The `riders` and `book` scenarios are how the map moves during the demo (no in-app simulation). Photos: 6 small files from `k6-photos/` are opened in init code (each VU holds its own copy, so not all 115).

## Test photos (split by use)
| Folder | Count | Used by | What |
|---|---|---|---|
| `backend/cmd/seed/photos/pickup/p-01..32.jpg` | 32 | `cmd/seed` | AI-generated, Islamabad style: parcels on shop counters, desks, car boots, on the bike |
| `backend/cmd/seed/photos/delivery/d-01..32.jpg` | 32 | `cmd/seed` | AI-generated doorsteps, gates, hand-overs |
| `loadtest/fixtures/k6-photos/` | 115 | k6 rider scenario | 80 AI tiles (`gen-*`: close-ups, damaged, courier scenes) + 35 real CC0/public-domain photos (`real-*`, credits in `CREDITS.csv`) |

- Seed: orders at or past pickup get a pickup photo, delivered orders also get a delivery photo — one unique photo per order.
- k6: after `pickup` and `deliver`, POST a random file from `k6-photos/` to `/orders/{id}/photos/{stage}` (k6 `open(path, 'b')` in init code). All files are under the 2 MiB cap (largest about 1 MB).
- Sources: AI grids in `loadtest/fixtures/grids/` (prompts in `IMAGE-GEN-PROMPTS.md`, cut with `split-grids.ps1`); originals in `Generated-Images/`.

## Thresholds (fail the run if broken)
- `http_req_duration{p(95)} < 300`
- `http_req_failed < 1%`
- `ws_connecting{p(95)} < 500`
- custom metric `ws_event_latency{p(95)} < 250` (server `ts` vs receive time)
- `checks > 99%`

## Running
Local (API on :8080, database seeded with `backend/cmd/seed`; start the API with `TRACK_RATE_PER_MIN=0` so the `track` scenario is not throttled):
```
cd loadtest
./run.sh smoke                     # 30 s check of every path
DURATION=20m ./run.sh demo         # background traffic during the demo
./run.sh load                      # the NFR1 run
```
Grafana: http://localhost:3000 (opens on the Raasta dashboard: VUs, req/s and p95 per scenario and endpoint, errors by status, WebSocket event latency, events per type, per-endpoint table). Stop with `docker compose down` (add `-v` to drop the InfluxDB data).

Against Azure: `BASE_URL=https://<api> ./run.sh load` (WS URL is derived: `wss://<api>/ws`). Before the run set `TRACK_RATE_PER_MIN` high on the Container App (e.g. 100000) and put it back to 120 after.

## Results so far (local, 11 Dec; Omarchy laptop, API + Postgres on the same machine, so not evidence for Azure)
| Profile | VUs peak | Requests | req/s | p95 HTTP | Failed | WS connect p95 | WS event p95 | Deliveries | Thresholds |
|---|---|---|---|---|---|---|---|---|---|
| smoke | 4 | 133 | 1.1 | 151 ms (logins only) | 0% | 14 ms | (no events) | 1 | pass |
| demo (90 s) | 19 | 1,224 | 6.7 | 9.6 ms | 0% | 4.1 ms | 7 ms | 12 | pass |
| load (6 min) | 230 | 64,797 | 145 | 8.4 ms | 0% | 2.2 ms | 7 ms (49,934 events) | 230 | pass |

Summaries: `loadtest/results/summary-*.json`. The sign-in limit (10/min) makes `setup()` wait about 60 s for the 11th login; that is expected.

Note: `ws_event_latency` compares the server `ts` with the k6 clock, so it is exact on one machine and includes clock skew against Azure (laptop NTP keeps it within a few ms).
- Laptop upload bandwidth will cap the test before Azure does; keep total ≈200 VUs.
- During the run, show Container Apps metrics (replicas, requests, CPU) side by side with the k6 summary.
- Save the k6 summary JSON + screenshots into `docs/evidence/` for the report.

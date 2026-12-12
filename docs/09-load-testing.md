# 09 — Load testing with k6 (run from the laptop)

Not a product feature. Lives in `loadtest/`. Used for the demo and to back NFR1.

**Status (12 Dec):** smoke and `stress` run against the live Azure API; every threshold passed. Results, Grafana screenshots and Azure Monitor numbers are in `docs/evidence/` (see "Results on Azure" below). Live results stream into InfluxDB 1.8 and a provisioned Grafana dashboard (`loadtest/docker-compose.yml`).

## Files
| Path | What |
|---|---|
| `loadtest/main.js` | k6 script: 4 scenarios, 4 profiles (`smoke`, `demo`, `load`, `stress`), thresholds |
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

| Scenario | What it does | `smoke` | `demo` | `load` | `stress` |
|---|---|---|---|---|---|
| `browse` | Dispatcher: GET /dashboard/kpis, /alerts, /orders with a status filter, /orders/{id} | 1 | 3 | ramp 0→100 | ramp 0→450 |
| `track` | Public: GET /track/{id}, then `/ws?trackingId=` held 60 s (`WS_HOLD_MS`); times every event (`ws_event_latency`) | 1 | 5 | ramp 0→80 | ramp 0→150 |
| `riders` | Rider *n mod 9*: GET /riders/me/tasks, walks the route of a parcel on the road, POST /riders/me/location every 2 s | 1 | 9 | 20→40 | 9→60 |
| `book` | Customer POST /quotes + POST /orders; dispatcher auto-assign (`least_loaded`, 409 = no rider is expected); the assigned rider does pickup + pickup photo, depart, pings, out_for_delivery, delivery photo, deliver with the OTP | 1 iteration | 2 | 10 | 5 |

`smoke` runs 30 s, `demo` 15 min (`DURATION=`), `load` 6 min (about 230 VUs at peak), `stress` 8 min plus about 1 min of `setup()` (665 VUs at peak). `stress` keeps adding users to find the breaking point: read it from Grafana's per-interval p95, because the whole-run p95 hides the last minute. It also aborts the run early if errors pass 10% or the whole-run p95 passes 2 s, to save Azure credit. The `riders` and `book` scenarios are how the map moves during the demo (no in-app simulation). Photos: 6 small files from `k6-photos/` are opened in init code (each VU holds its own copy, so not all 115).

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
./run.sh stress                    # find the breaking point
```
Grafana: http://localhost:3000 (opens on the Raasta dashboard: VUs, req/s and p95 per scenario and endpoint, errors by status, WebSocket event latency, events per type, per-endpoint table). Stop with `docker compose down` (add `-v` to drop the InfluxDB data).

Against Azure: `BASE_URL=https://<api> ./run.sh stress` (WS URL is derived: `wss://<api>/ws`). Before the run: `az containerapp update -g rg-raasta -n raasta-api --set-env-vars TRACK_RATE_PER_MIN=100000`; after: set it back to 120 and reseed (the `book` scenario leaves delivered orders; reseed command in 08). `LOGIN_RATE_PER_MIN` can stay at 10: `setup()` waits out the 429 once.

## Results on Azure (12 Dec, the report evidence)
Live API in UAE North (Container Apps 0.5 vCPU / 1 GiB, 1 to 5 replicas, HTTP scale rule 50 concurrent requests; Postgres B1ms), load from one laptop in Islamabad. Round trip to UAE North is about 45 ms, which is the floor of every number.

| Profile | VUs peak | Requests | req/s avg (peak 30 s) | p95 HTTP | Failed | WS connect p95 | WS event p95 | Deliveries | Thresholds |
|---|---|---|---|---|---|---|---|---|---|
| smoke | 4 | 113 | 0.9 | 144 ms | 0% | 138 ms | (no events) | 1 | pass |
| stress (06:33–06:43 UTC) | 665 | 198,010 | 346 (803) | 148 ms | 0% (0 of 198,010) | 238 ms | 49 ms (18,140 events) | 145 | pass |

**Breaking point: about 650 VUs / 800 req/s.** p95 per 30 s stayed between 94 and 112 ms up to 525 VUs and 630 req/s, rose to 178 ms at 665 VUs and 803 req/s, then went over 300 ms (380 ms) in the 06:41:30 window while req/s fell to 683. No request failed at any point. The slow endpoints at the knee were the heavy ones: `GET /track/{id}` p95 780 ms and `GET /orders/{id}` 527 ms (both return the route geometry); the light ones stayed under 230 ms.

**What gave out first was most likely the laptop, not Azure** (medium confidence). At the knee the laptop was receiving about 10 MB/s (2.0 GB over the run), and the biggest responses slowed first, which is what a saturated client downlink looks like. On the Azure side the API had scaled to all 5 replicas by 06:37 but each used at most 0.25 of its 0.5 vCPU, and Postgres peaked at 59% CPU with 30 connections. So the system's real limit is above 800 req/s; finding it would need load from several machines or from inside Azure.

Replicas scaled 1 → 3 → 4 → 5 between 06:34 and 06:37 (Azure Monitor), which shows the autoscale rule working. Full 30 s table, Azure Monitor table, screenshots and summary JSON: `docs/evidence/`.

**Found during the run, then fixed: live events did not cross replicas.** The event bus and WebSocket hub are in-process, so with more than one replica a tracking page only got events for rider pings that landed on its own replica. Fixed the same day with `relay/relay.go` (Postgres `LISTEN/NOTIFY`, see 03 and DECISIONS). `loadtest/verify-relay.js` checks it: 8 tracking sockets, 20 pings, every socket must get all 20. On Azure with 3 replicas (12 Dec, 07:24 UTC), all 8 sockets got 20 of 20 and no request failed. The sign-in and tracking rate limits are still counted per replica (in memory), so with N replicas the real limit is up to N times the setting.

After the run: `TRACK_RATE_PER_MIN` back to 120, database reseeded (146 k6 orders removed; 40 seed orders, 12 users), admin and dispatcher sign-in checked on the live API.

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

# Evidence: k6 runs against the live Azure API (12 Dec 2026)

Target: `https://raasta-api.victoriousglacier-48bc9e66.uaenorth.azurecontainerapps.io` (Container Apps, UAE North, 0.5 vCPU / 1 GiB, 1 to 5 replicas; Postgres Flexible B1ms).
Load came from one laptop in Islamabad (k6 2.4 in Docker). Network round trip to UAE North is about 45 ms, which is the floor of every response time below.
Times are UTC (PKT = UTC+5, so 06:33 UTC = 11:33 on the screenshots).

| File | What |
|---|---|
| `k6-summary-smoke-azure-20261212.json` | Smoke run, 30 s, every path once |
| `k6-summary-stress-azure-20261212.json` | Stress run, 06:33 to 06:43 UTC |
| `grafana-stress-dashboard.png` | Whole Grafana dashboard for the stress run |
| `grafana-stress-vus.png`, `-rps.png`, `-latency.png`, `-p95-by-endpoint.png`, `-errors.png`, `-ws-latency.png` | Single panels |

## Stress run, every 30 s (from InfluxDB)
| UTC | VUs | req/s | p95 ms | median ms | MB/s received |
|---|---|---|---|---|---|
| 06:34:00 | 29 | 9.8 | 94 | 51 | 0.02 |
| 06:35:00 | 106 | 102.5 | 95 | 49 | 0.49 |
| 06:36:00 | 183 | 196.2 | 95 | 48 | 1.14 |
| 06:37:00 | 265 | 289.1 | 96 | 48 | 1.95 |
| 06:38:00 | 368 | 423.6 | 100 | 49 | 3.36 |
| 06:39:00 | 471 | 564.3 | 106 | 51 | 5.04 |
| 06:39:30 | 525 | 628.2 | 112 | 52 | 6.13 |
| 06:40:00 | 579 | 694.9 | 139 | 55 | 7.51 |
| 06:40:30 | 632 | 754.6 | 146 | 57 | 8.68 |
| 06:41:00 | 665 | 803.1 | 178 | 66 | 9.97 |
| **06:41:30** | **665** | **682.9** | **380** | 72 | 9.32 |
| 06:42:00 | 474 (ramp down) | 154.2 | 140 | 51 | 3.16 |

## Azure Monitor, per minute (max)
| UTC | API replicas | CPU per replica (cores of 0.5) | Postgres CPU % | Postgres connections |
|---|---|---|---|---|
| 06:34 | 1 | 0.005 | 5.8 | 10 |
| 06:35 | 3 | 0.07 | 14.8 | 20 |
| 06:36 | 4 | 0.06 | 16.3 | 20 |
| 06:37 | 5 | 0.06 | 21.5 | 28 |
| 06:38 | 5 | 0.09 | 25.4 | 28 |
| 06:39 | 5 | 0.13 | 35.1 | 29 |
| 06:40 | 5 | 0.17 | 45.0 | 30 |
| 06:41 | 5 | 0.23 | 54.8 | 29 |
| 06:42 | 5 | 0.25 | 58.8 | 28 |

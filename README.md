<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/readme/banner-dark.svg">
  <img alt="Raasta: parcel booking, dispatch and live tracking for Islamabad and Rawalpindi" src="docs/readme/banner-light.svg" width="100%">
</picture>

<p>
  <img alt="Go" src="https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white">
  <img alt="PostgreSQL" src="https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white">
  <img alt="React" src="https://img.shields.io/badge/React-19-149ECA?logo=react&logoColor=white">
  <img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-strict-3178C6?logo=typescript&logoColor=white">
  <img alt="Vite" src="https://img.shields.io/badge/Vite-8-646CFF?logo=vite&logoColor=white">
  <img alt="shadcn/ui" src="https://img.shields.io/badge/shadcn%2Fui-Tailwind%20v4-111111?logo=shadcnui&logoColor=white">
  <img alt="k6" src="https://img.shields.io/badge/k6-230%20VUs%2C%20p95%208.4%20ms-7D64FF?logo=k6&logoColor=white">
  <img alt="Azure" src="https://img.shields.io/badge/target-Azure-0078D4?logo=microsoftazure&logoColor=white">
</p>

<p>
  <a href="#what-it-does">What it does</a> &nbsp;&nbsp;
  <a href="#architecture">Architecture</a> &nbsp;&nbsp;
  <a href="#design-patterns">Patterns</a> &nbsp;&nbsp;
  <a href="#run-it-locally">Run it</a> &nbsp;&nbsp;
  <a href="#load-testing">Load testing</a> &nbsp;&nbsp;
  <a href="#documentation">Docs</a>
</p>

</div>

**Raasta** (Urdu for *the way*) books parcels, assigns them to riders, and tracks them live on a map from pickup to doorstep. A Go service publishes every change as a domain event; the dispatch dashboard, the rider app and the public tracking page all update over WebSocket as it happens.

Built for the Software Design & Architecture Lab at Bahria University (Fall 2026), topic #6: *Parcel Tracking & Delivery System*.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dispatch-dark.webp">
  <img alt="Dispatch dashboard with KPIs, the selected order's pickup photo, its route on a Google map, and the needs-attention list" src="docs/screenshots/dispatch-light.webp">
</picture>

## What it does

| Who | What they get |
|---|---|
| **Customer** | Book a parcel with map-pinned addresses and an instant quote, see the delivery code, follow it on *My parcels*, get in-app notifications, reschedule a failed delivery. |
| **Anyone with a tracking ID** | Public tracking page: progress, timeline, ETA, live map with the rider's position, pickup and delivery photos, and the rider's photo while the parcel is with them. |
| **Rider** | Installable mobile app (PWA): today's tasks, buttons that follow the parcel state machine, pickup and delivery photos (queued offline and uploaded later), 4-digit OTP to deliver, Navigate and Call, location sharing. |
| **Dispatcher** | Live dashboard with KPIs, alerts that close themselves when the cause goes away, orders table with filters, manual assign or auto-assign by strategy, live rider map, daily report. |
| **Admin** | Everything a dispatcher can do, plus riders (create, deactivate, photo) and the areas each rider covers. |

<table>
  <tr>
    <td width="68%"><img alt="Public tracking page with progress, live route map and the rider's photo" src="docs/screenshots/track.webp"></td>
    <td width="32%"><img alt="Rider app task list on a phone" src="docs/screenshots/rider-tasks.webp"></td>
  </tr>
  <tr>
    <td align="center"><sub>Public tracking: <code>/track/:id</code></sub></td>
    <td align="center"><sub>Rider app: <code>/rider</code></sub></td>
  </tr>
</table>

<details>
<summary><b>More screens</b> (orders, live map and areas, daily report)</summary>

<br>

**Orders:** filters by status, zone, rider and date; detail panel with every dispatcher action.
<img alt="Orders page" src="docs/screenshots/orders.webp">

**Live map & areas:** coverage per area, uncovered areas first, riders on the map.
<img alt="Live map and areas page" src="docs/screenshots/areas.webp">

**Daily report:** delivered, failed, success rate, COD collected, per rider, by hour and by area.
<img alt="Daily report page" src="docs/screenshots/reports.webp">

</details>

## Architecture

**Event-driven, with layered internals.** Inside the Go service, requests go handlers → services → repositories. Services never call the WebSocket hub, alerts, ETA, notifications or the audit log directly. They publish an event on an in-process bus, and each of those reacts on its own goroutine. Adding a reaction (SMS, say) means adding a subscriber, not editing a publisher.

```mermaid
flowchart LR
    subgraph Clients["Browser"]
        D[Dispatcher dashboard]
        C[Customer + public tracking]
        R[Rider PWA]
    end

    subgraph API["Go service"]
        H[HTTP handlers] --> S["Services<br/>Order, Assignment,<br/>Pricing, Rider"]
        S --> Repo[(Repositories)]
        S -- publish --> B{{Event bus}}
        B --> WS[WebSocket hub]
        B --> AL[AlertService]
        B --> ETA[ETAService]
        B --> N[NotificationService]
        B --> AU[AuditLog]
        AL -- alert.raised / resolved --> B
        ETA -- order.eta_changed --> B
        N -- notification.created --> B
    end

    Repo --> PG[(PostgreSQL 16)]
    AU --> PG
    Clients -- REST + JWT --> H
    WS -- "live events {type, payload, ts}" --> Clients
    K6[k6 load test] -. REST + WS .-> H
```

Events on the bus: `order.created`, `order.assigned`, `order.status_changed`, `order.eta_changed`, `order.photo_added`, `rider.location`, `rider.photo_updated`, `rider.areas_changed`, `alert.raised`, `alert.resolved`, `notification.created`. The only place subscribers are wired to topics is [`backend/cmd/api/main.go`](backend/cmd/api/main.go).

Why this style over a plain layered monolith, microservices or an external broker is argued in [`docs/03-architecture.md`](docs/03-architecture.md).

<details>
<summary><b>Parcel state machine</b></summary>

<br>

Illegal jumps (Booked → Delivered, for example) are impossible: every state rejects every action by default and allows only its own transitions. The API returns `409` for an illegal transition.

```mermaid
stateDiagram-v2
    [*] --> Booked
    Booked --> AtHub
    Booked --> Assigned: pickup from sender
    AtHub --> Assigned
    Assigned --> Assigned: reassign rider
    Assigned --> PickedUp
    PickedUp --> InTransit
    InTransit --> OutForDelivery
    OutForDelivery --> Delivered: OTP
    OutForDelivery --> Failed: reason
    Failed --> Rescheduled
    Failed --> ReturnedToSender
    Rescheduled --> Assigned
    Booked --> Cancelled
    AtHub --> Cancelled
    Assigned --> Cancelled
    Rescheduled --> Cancelled
    Delivered --> [*]
    ReturnedToSender --> [*]
    Cancelled --> [*]
```

</details>

## Design patterns

Five GoF patterns, each in its own clearly named file. Full write-up with the problem each one solves: [`docs/04-design-patterns.md`](docs/04-design-patterns.md).

| Pattern | Kind | What it does here | Code |
|---|---|---|---|
| **Factory Method** | Creational | One pricing creator per service type (Standard, Same-day, Fragile) creates its calculator; `Price()` stays in the creator. | [`pricing/factory.go`](backend/internal/pricing/factory.go) |
| **Adapter** | Structural | One `geo.Provider` interface over a built-in grid router and an OSRM server. | [`geo/provider.go`](backend/internal/geo/provider.go), [`simple_adapter.go`](backend/internal/geo/simple_adapter.go), [`osrm_adapter.go`](backend/internal/geo/osrm_adapter.go) |
| **Observer** | Behavioral | The event bus: services publish, subscribers react. | [`events/bus.go`](backend/internal/events/bus.go) |
| **State** | Behavioral | One type per parcel status; each allows only its legal actions. All 11 × 10 state/action pairs are tested. | [`order/state.go`](backend/internal/order/state.go) |
| **Strategy** | Behavioral | Rider auto-assignment picked at runtime: nearest, least loaded, or by zone. | [`assignment/strategy.go`](backend/internal/assignment/strategy.go) |

<details>
<summary><b>UML diagrams</b> (17, PlantUML)</summary>

<br>

Sources are in [`docs/uml/`](docs/uml/) and renders in [`docs/uml/rendered/`](docs/uml/rendered/).

| Architecture | Parcel states |
|---|---|
| <img alt="Architecture diagram" src="docs/uml/rendered/architecture.png"> | <img alt="Parcel state diagram" src="docs/uml/rendered/state-parcel.png"> |
| **Domain classes** | **Delivery activity** |
| <img alt="Domain class diagram" src="docs/uml/rendered/class-domain.png"> | <img alt="Delivery activity diagram" src="docs/uml/rendered/activity-delivery.png"> |

- Use cases: [customer](docs/uml/rendered/use-case-1-customer.png), [rider](docs/uml/rendered/use-case-2-rider.png), [dispatcher](docs/uml/rendered/use-case-3-dispatcher.png), [admin](docs/uml/rendered/use-case-4-admin.png)
- Sequences: [book a parcel](docs/uml/rendered/sequence-1-book.png), [assign and update status](docs/uml/rendered/sequence-2-assign-and-status.png), [live tracking](docs/uml/rendered/sequence-3-live-tracking.png)
- Classes: [full class diagram](docs/uml/rendered/class.png), [Factory Method](docs/uml/rendered/class-pattern-factory.png), [Adapter](docs/uml/rendered/class-pattern-adapter.png), [Observer](docs/uml/rendered/class-pattern-observer.png), [State](docs/uml/rendered/class-pattern-state.png), [Strategy](docs/uml/rendered/class-pattern-strategy.png)

</details>

## Tech stack

| Layer | Choices |
|---|---|
| **Backend** | Go, standard-library `net/http` routing (no framework), `pgx/v5`, `coder/websocket`, JWT (HS256), bcrypt |
| **Database** | PostgreSQL 16; migrations run on start; photos stored as `bytea` to avoid a paid blob store |
| **Frontend** | React 19, Vite, TypeScript (strict), Tailwind CSS v4 with shadcn/ui on Radix, TanStack Query, Sonner |
| **Maps** | Google Maps JavaScript API (rendering, markers, polylines) via `@vis.gl/react-google-maps`; route geometry comes from the backend. Falls back to an SVG map with no key. |
| **Rider app** | Hand-written service worker, web manifest, IndexedDB queue for offline photos |
| **Load testing** | k6 in Docker, InfluxDB 1.8, Grafana with a provisioned dashboard |
| **Deploy target** | Distroless non-root image (~24 MB) for Azure Container Apps, Azure Static Web Apps for the frontend; runbook and budget in [`docs/08-deployment-azure.md`](docs/08-deployment-azure.md) |

## Run it locally

You need Docker, Go 1.23+ and Node.js.

**1. Database and API**

```bash
cd backend
docker compose up -d db
cp .env.example .env          # then set JWT_SECRET (openssl rand -base64 48)
set -a && . ./.env && set +a
go run ./cmd/seed             # demo data: 9 riders, 3 hubs, 40 orders in every status
go run ./cmd/api              # http://localhost:8080, migrations run on start
```

**2. Frontend**

```bash
cd frontend
cp .env.example .env.local    # optional: VITE_GOOGLE_MAPS_API_KEY, otherwise an SVG map is used
npm ci
npm run dev                   # http://localhost:5173, proxies /api and /ws to :8080
```

Demo accounts are listed in [`backend/README.md`](backend/README.md#seed-demo-data). In dev the login page has quick sign-in buttons.

<details>
<summary><b>Tests and checks</b></summary>

<br>

```bash
cd backend && go vet ./... && go test ./...
cd frontend && npm run typecheck && npm run lint && npm run build
```

Store integration tests run against a real Postgres when `TEST_DATABASE_URL` is set (see [`backend/README.md`](backend/README.md#tests)).

</details>

<details>
<summary><b>Run the API from the Docker image</b></summary>

<br>

```bash
cd backend
docker compose --profile app up -d --build   # Postgres + the API image on http://localhost:8081
```

Same distroless image that goes to Azure, with a built-in health check (`api -healthcheck`).

</details>

## Load testing

k6 scripts live outside the product in [`loadtest/`](loadtest/). There is no simulation inside the app: rider movement and traffic during a demo come from k6. Four scenarios: a dispatcher browsing, the public tracking page holding a WebSocket, riders sending location pings, and full bookings driven all the way to delivery with photos and the OTP.

```bash
cd loadtest
./run.sh smoke     # 30 s check of every path
./run.sh load      # ~230 VUs for 6 minutes
```

Grafana opens on the Raasta dashboard at http://localhost:3000.

| Profile | Peak VUs | Requests | p95 HTTP | Failed | WS event p95 | Deliveries |
|---|---|---|---|---|---|---|
| smoke | 4 | 133 | 151 ms (logins only) | 0% | n/a | 1 |
| demo (90 s) | 19 | 1,224 | 9.6 ms | 0% | 7 ms | 12 |
| load (6 min) | 230 | 64,797 | **8.4 ms** | **0%** | 7 ms | 230 |

> [!NOTE]
> These numbers come from one laptop, with the API, Postgres and k6 on the same machine. They show the design holds up. They are not Azure numbers. Setup and thresholds are in [`docs/09-load-testing.md`](docs/09-load-testing.md).

## Documentation

| Doc | Covers |
|---|---|
| [Requirements](docs/01-requirements.md) | Roles, functional and non-functional requirements |
| [Features](docs/02-features.md) | Scope and priorities per role |
| [Architecture](docs/03-architecture.md) | Style, components, communication, alternatives |
| [Design patterns](docs/04-design-patterns.md) | The five patterns with file paths |
| [Data model](docs/05-data-model.md) | Tables and the state machine |
| [API](docs/06-api.md) | REST routes and WebSocket events |
| [UI spec](docs/07-ui-spec.md) | Design tokens, screens, dark theme |
| [Deployment](docs/08-deployment-azure.md) | Azure setup, budget, runbook |
| [Load testing](docs/09-load-testing.md) | k6 scenarios, thresholds, results |
| [Decisions](docs/DECISIONS.md) | Settled choices, with dates and reasons |
| [Report (PDF)](docs/report/Raasta-Report.pdf) | The submitted course report |

<details>
<summary><b>Repository layout</b></summary>

<br>

```
backend/
  cmd/api/          entry point; wires subscribers to the event bus
  cmd/seed/         Islamabad / Rawalpindi demo data and photos
  internal/
    events/         event bus (Observer)
    order/          order, state machine (State), OrderService
    pricing/        Factory Method
    assignment/     Strategy: nearest, least loaded, zone
    geo/            Adapter: grid router, OSRM
    ws/ alerts/ eta/ notify/ audit/   subscribers
    http/ auth/ rider/ admin/ store/  handlers, JWT, services, Postgres
frontend/
  src/features/     one folder per screen: dispatch, tracking, rider, customer, areas, reports, ...
  public/sw.js      rider app service worker
loadtest/           k6 script, run.sh, InfluxDB + Grafana
docs/               requirements, architecture, patterns, UML, report
```

</details>

---

<div align="center">
<sub>Software Design & Architecture Lab, Bahria University, Fall 2026</sub>
</div>

# 03 — Architecture

## Style: Event-Driven Architecture (layered internals)
State changes (order booked, rider assigned, location updated, status changed, delivery failed) are published as **domain events** on an event bus. Independent subscribers react: the WebSocket hub pushes to browsers, the alert service raises alerts, the ETA service recalculates, the notification service informs customers, the audit log stores everything.

Inside the Go service, code is layered: **handlers → services → repositories**, with the event bus between services and subscribers.

## Diagram (`uml/architecture.puml`; ASCII sketch below)
```
 Browser (React)                     Azure Container Apps                         Data
┌───────────────┐  REST (JSON)   ┌──────────────────────────────────────┐   ┌──────────┐
│ Dispatcher UI │──────────────▶ │ HTTP handlers (auth, orders, riders)│   │PostgreSQL│
│ Customer UI   │                │            │                         │   └────▲─────┘
│ Rider UI      │◀── WebSocket ──│ Services (Order, Assignment, Pricing)│        │
└──────┬────────┘                │            │ publish                 │  Repositories
       │ Maps JS API             │      ┌─────▼──────┐                  │────────┘
       ▼                         │      │ Event Bus  │                  │
 Google Maps (tiles)             │      └─┬──┬──┬──┬─┘  subscribe       │
                                 │   WS hub Alerts ETA Notify Audit Relay│
                                 └──────────────────────────────────────┘
 Relay: pg_notify on channel raasta_events ──▶ PostgreSQL ──▶ LISTEN on every
 other replica ──▶ that replica's WS hub (only the hub, never its bus)
 k6 (laptop) ── REST + WS load, rider location pings ──▶ API
```

## Components
| Component | Responsibility |
|---|---|
| Frontend (React, Vite, TS) | Dispatcher dashboard, customer booking + tracking, rider view. Static hosting. |
| HTTP handlers | Parse/validate requests, auth middleware, call services. |
| OrderService | Booking, lifecycle transitions via the State pattern, publishes events. |
| PricingService | Quote calculation (Factory Method: one creator per service type creates its pricing calculator). |
| AssignmentService | Picks a rider using the current Strategy. |
| EventBus | In-process publish/subscribe (Observer). Topic per event type. |
| WebSocket hub | Subscriber; fans events out to connected clients filtered by role/order. |
| Relay (`relay/relay.go`) | Subscriber; carries every event the hub gets to the other API replicas through PostgreSQL `LISTEN/NOTIFY` (channel `raasta_events`), and hands events from other replicas to the local hub only. Needed because Container Apps runs 1 to 5 replicas and a browser's WebSocket stays on one of them: without it a tracking page missed rider pings that landed on another replica (found in the Azure k6 run, 12 Dec). Each process has a random origin id and skips its own notifications; remote events never go back on the local bus, so audit, alerts, ETA and notifications still run once, on the replica that published. NOTIFY payloads are capped at 8000 bytes; every Raasta event is far smaller (an oversize one is logged and not relayed). |
| AlertService | Subscriber (`order.status_changed`, `order.assigned`, `order.eta_changed`); turns failures, delays, unassigned orders into alerts (`alert.raised`) and closes them when the cause goes away (`alert.resolved`). |
| ETAService | Subscriber; recomputes ETA on location updates. |
| NotificationService | Subscriber (`notify/notify.go`, implemented). On `order.assigned` and `order.status_changed` it writes an in-app notification for the order's customer (`notifications` table), publishes `notification.created` for the hub to push to that user only, and calls a stub `EmailSender` (log only) for out_for_delivery, delivered and failed. Orders without a customer-role user are skipped. |
| AuditLog | Subscriber; writes every event to `order_events`. |
| Repositories | PostgreSQL access (pgx). |
| MapProvider (Adapter) | One interface for geocoding/route geometry; adapters for a simple straight-line/grid router and optionally OSRM. |

## Communication
- Browser → API: REST over HTTPS, JWT bearer token.
- API → Browser: WebSocket (`/ws`), JSON messages `{type, payload, ts}`.
- Inside the API: synchronous calls handler→service→repository; asynchronous fan-out via EventBus (goroutines + channels).
- Map tiles: browser loads Google Maps JS API directly with the Demo Key.

## Why event-driven
- Live tracking is naturally a stream of events; many parts of the system react to the same event.
- New reactions (e.g. SMS later) are added as subscribers without touching publishers.
- Maps directly to the Observer pattern, so the architecture and the patterns support each other in the report.

## Alternatives considered
| Style | Why not chosen |
|---|---|
| Plain layered monolith | Every status change would have to call WS push, alerts, ETA, audit and notifications directly. The publisher grows with each new reaction, and the live-tracking stream has no natural home. |
| Microservices | Five-plus deployables, a broker and service discovery for a 3-person, 3-week prototype on about $50 of Azure credit. Cost and ops outweigh the benefit. |
| Event-driven, external broker (Service Bus/Kafka) | Same design, durable events, but adds cost and setup. The in-process bus keeps the `Bus` interface, so a broker can replace it later without touching publishers or subscribers. |

## How the code shows the style
- `events/bus.go`: `Bus.Subscribe(topic, Handler)` and `Bus.Publish(Event)`. Each subscriber gets its own goroutine and buffered channel, so a slow subscriber does not block the request.
- Services only call `Publish`. No service imports `ws`, `alerts`, `eta`, `notify` or `audit`.
- `cmd/api/main.go` is the only place that wires subscribers to topics.
- Events for one order are delivered to a subscriber in publish order (one channel per subscriber).
- Across replicas, `relay.Relay` extends the bus to every hub: one extra `pg_notify` per event on the publishing replica, one `LISTEN` connection per replica. Postgres delivers notifications in commit order per sender, so one order's events still arrive in order.

## Advantages
Loose coupling between producers and consumers; real-time UI; easy to extend; events double as an audit trail.

## Limitations
Harder to trace and debug; in-process bus loses events on crash, and NOTIFY is fire-and-forget (a replica that is reconnecting misses what was sent meanwhile; the browser refetches on reconnect) — acceptable for the prototype, a broker like Azure Service Bus would fix both; eventual consistency between views; ordering must be handled per order.

## Tech stack
- Backend: Go 1.23+ (built with 1.27), standard-library `net/http` `ServeMux` routing, `pgx/v5`, `coder/websocket`, `golang-jwt/jwt/v5` (HS256), `golang.org/x/crypto/bcrypt`. No web framework.
- DB: PostgreSQL 16.
- Frontend: React 19 + Vite + TypeScript, Tailwind CSS v4 utilities + shadcn/ui on Radix (accessible primitives, mapped onto our design tokens; CSS modules keep page layout), `@vis.gl/react-google-maps` (map + Places search on the booking form), TanStack Query, Sonner toasts. Parcel photos are plain images (no 3D library).
- Frontend service worker (`frontend/public/sw.js`, registered in production builds only, scope `/`): precaches the app shell (index.html, entry and rider chunks, their CSS, the Geist font, manifest, icons); navigations are network-first with the cached `index.html` as offline fallback; hashed `/assets/*` are cache-first; **`/api/*` and `/ws` are never cached** (always network) and neither are non-GET or cross-origin requests. The cache name carries a build hash, old caches are deleted on activate, `skipWaiting` + `clients.claim`, and a toast offers "Reload" when a new version takes over. Dev unregisters any worker. Offline parcel photos are not in the service worker: they live in IndexedDB and are uploaded by the page (`features/photos/useOfflineQueue.ts`) to the normal API.
- Frontend loading and caching: every page is a `React.lazy` chunk (`frontend/src/app/pages.ts` holds the loaders; `App.tsx` wraps the routes in one `<Suspense>`), so `/login` and `/track` never download dashboard code (orders table, dashboard, areas, booking). Hovering or focusing a sidebar link, a rider link, or an orders row warms the page chunk or the order detail query; sign-in warms the role's landing page. Stable vendor code is split in `vite.config.ts` (`build.rolldownOptions.output.codeSplitting.groups`: react, router, query, maps, cmdk, sonner, icons, radix core) so it stays cached across deploys; the Maps library loads only when a map or the booking address search mounts (`features/map/index.ts` no longer re-exports `places.ts`). TanStack Query: `staleTime` 30 s, no refetch on window focus, one retry for non-4xx errors; WebSocket events keep invalidating queries, which ignores `staleTime`. The Geist font file is preloaded from `index.html` at build time (small Vite plugin).
- Parcel photos: the rider uploads a pickup and a delivery photo (`POST /orders/{id}/photos/{stage}`); `OrderService.AddPhoto` stores it and publishes `order.photo_added` on the bus; AuditLog stores the event and `ws.Hub` pushes it to dispatchers and the public tracking page, which then refetches. Images live in Postgres (bytea), not Blob storage, to avoid another paid Azure service.
- Rider photos: the admin uploads one per rider (`PUT /riders/{id}/photo`); `RiderService.SetPhoto` stores it and publishes `rider.photo_updated`, which AuditLog stores and `ws.Hub` pushes to staff. The public tracking page shows the rider (first name, vehicle, photo) only while the parcel is with the rider; `OrderService` reads it through the small `order.RiderLookup` interface, implemented by `store.RidersRepo`.
- Infra: Docker, Azure Container Apps (API), Azure Static Web Apps (frontend), Postgres (see 08). The API image is a static binary on distroless, non-root, with a self health check (`api -healthcheck`); migrations run on start. The frontend calls the API on its own origin (`VITE_API_BASE`), so photo paths returned by the API are prefixed with it (`apiUrl()` in `api/client.ts`).
- Security: JWT secret only from env; role list on every route (`RequireAuth`) plus ownership checks (`canView`, `Hub.allowed`); sign-in rate limit per IP and per email; public tracking rate limit per IP; client IP from `X-Forwarded-For` only behind `TRUSTED_PROXY_HOPS` proxies; deactivated riders cannot sign in.
- Load test: k6.

## Backend package layout
```
backend/
  cmd/api/main.go
  internal/
    http/          handlers, middleware, router
    auth/          users, roles, JWT
    rider/         rider service, location updates, rider areas, area coverage, live rider view
    admin/         hubs, zones, reports/KPIs
    ws/            websocket hub (Observer subscriber)
    events/        bus.go (Observer), event types
    relay/         relay.go: bus events to and from the other replicas (Postgres LISTEN/NOTIFY)
    order/         order.go, state.go (State), contracts.go (Repository/Quoter/Publisher interfaces), service.go (OrderService)
    pricing/       factory.go (Factory Method), calculators
    assignment/    strategy.go (Strategy), nearest.go, leastloaded.go, zone.go
    geo/           provider.go (Adapter target), simple_adapter.go, osrm_adapter.go
    alerts/ eta/ audit/ notify/   subscribers (notify: in-app notifications + email stub)
    store/         postgres repositories (implement the interfaces above), migrations
  cmd/seed/        demo data (Islamabad/Rawalpindi)
```

Dependency rule: domain packages (`order`, `rider`, `auth`) define the interfaces they need; `store`, `pricing` and `geo` implement them. `store` imports the domain, never the reverse.

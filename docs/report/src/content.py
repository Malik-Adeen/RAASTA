# Report body. Uses the builders defined in build.py.

TASK('TASK 1: Requirements Analysis')

H('1.1 System Overview')
P('Raasta is a web-based parcel tracking and delivery system for a courier company operating in Islamabad and Rawalpindi. '
  'Customers book parcels and follow them live on a public tracking page. Dispatchers assign riders and watch deliveries on a map. '
  'Riders update each parcel\'s status, take pickup and delivery photos, and share their location from a phone browser. '
  'Admins manage riders and the areas they cover.')

H('1.2 Objectives')
B(['Book a parcel and receive a tracking ID and price in under a minute.',
   'Show every active parcel\'s status and rider position to dispatchers in real time.',
   'Assign riders manually or automatically with a selectable assignment strategy.',
   'Give customers a public tracking page with a live map, ETA and timeline.',
   'Record proof of delivery (OTP and photos) and handle failed deliveries and returns.'])

H('1.3 Stakeholders and User Roles')
TABLE([
    ['Role', 'Who', 'Main goals'],
    ['Customer', 'Sender or recipient', 'Book, track, get notified, cancel before pickup'],
    ['Dispatcher', 'Hub operations staff', 'See all orders, assign riders, resolve alerts, view reports'],
    ['Rider', 'Delivery courier', 'See tasks, update status, share location, record proof of delivery'],
    ['Admin', 'Company manager', 'Manage riders and their areas; everything a dispatcher can do'],
    ['Google Maps (external)', 'Map provider', 'Map tiles, markers and address search'],
], [1800, 2200, 5026])

H('1.4 Functional Requirements')
TABLE([
    ['ID', 'Requirement'],
    ['FR1', 'Customers register and log in; dispatchers, riders and admins log in with role-based access.'],
    ['FR2', 'Customers book a parcel (sender, recipient, map-pinned addresses, weight, dimensions, service type, payment type) and receive a tracking ID and price.'],
    ['FR3', 'Price is calculated from weight, volumetric weight, distance and service type.'],
    ['FR4', 'Anyone with a tracking ID sees status, timeline, ETA, live rider position, parcel photos and, while the parcel is with the rider, the rider\'s first name, vehicle and photo.'],
    ['FR5', 'Dispatchers list, search and filter orders by status, date, area and rider.'],
    ['FR6', 'Dispatchers assign or reassign a rider manually.'],
    ['FR7', 'The system auto-assigns a rider using a chosen strategy (nearest, least loaded, by zone).'],
    ['FR8', 'Riders see their tasks and move a parcel through its lifecycle (picked up, in transit, out for delivery, delivered, failed).'],
    ['FR9', 'Riders send location updates; dispatchers and customers see positions update live.'],
    ['FR10', 'Riders record proof of delivery (recipient OTP and photos).'],
    ['FR11', 'A failed delivery raises an alert, records a reason, and can be rescheduled or returned to sender.'],
    ['FR12', 'The dashboard shows today\'s KPIs and an alerts list.'],
    ['FR13', 'Customers are notified of status changes in-app (email is a stub).'],
    ['FR14', 'Admins manage riders: create, deactivate, vehicle, home zone, covered areas, verification photo.'],
    ['FR15', 'Every state change is stored as an event and shown in the order timeline.'],
    ['FR16', 'Staff see area coverage and watch active riders on a live map.'],
    ['FR17', 'Riders see their delivery history, profile and today\'s totals, and open an address in phone navigation.'],
    ['FR18', 'Dispatchers view a daily report: deliveries and failures per rider, failure reasons, by hour, by area, COD collected.'],
    ['FR19', 'Logged-in customers list their parcels, see the delivery code again, and cancel before pickup.'],
], [900, 8126])

H('1.5 Non-Functional Requirements')
TABLE([
    ['ID', 'Quality', 'Requirement'],
    ['NFR1', 'Performance', 'p95 REST latency < 300 ms and WebSocket fan-out < 250 ms at 200 concurrent virtual users (k6).'],
    ['NFR2', 'Availability', 'Deployed on Azure and reachable for the evaluation window.'],
    ['NFR3', 'Security', 'JWT auth, bcrypt passwords, role check on every endpoint, sign-in rate limit, HTTPS, Maps key restricted by referrer.'],
    ['NFR4', 'Usability', 'Dashboard works on desktop and tablet; rider view works on a phone; WCAG AA contrast; keyboard reachable.'],
    ['NFR5', 'Maintainability', 'Layered Go packages, each pattern in a named file, docs kept in sync with code.'],
    ['NFR6', 'Cost', 'Total Azure spend within USD 50 for the evaluation window.'],
    ['NFR7', 'Portability', 'Database and API run locally with Docker Compose using the same image as Azure.'],
], [900, 1700, 6426])
P('**Result:** NFR1 and NFR2 are met. The system is live on Azure, and under a k6 stress test of up to 665 users the whole-run p95 was 148 ms with 0% failed requests (section 5.6).')

H('1.6 Scope and Major Features')
P('**In scope:** booking with live price quote, public tracking with live map, manual and automatic rider assignment, rider workflow '
  'with pickup and delivery photos, OTP proof of delivery, failed deliveries, rescheduling and returns, alerts, KPIs, daily report, '
  'rider and area management, live rider map, in-app notifications, audit timeline.')
P('**Out of scope:** real payment gateway, SMS gateway, multi-stop route optimisation, native mobile apps, in-product simulation '
  '(demo load and rider movement come from external k6 scripts).')

# ------------------------------------------------------------------
TASK('TASK 2: UML Diagrams (PlantUML)')
P('All diagrams are written in PlantUML (sources in `docs/uml/`). Large diagrams are split into focused views. '
  'Colours mark design patterns consistently: purple = State, green = Factory Method, amber = Adapter, blue = Observer, pink = Strategy, grey = service.')

H('2.1 Use Case Diagrams')
P('One diagram per actor. Every use case is implemented and carries its FR number.')
IMG('use-case-1-customer', 'Use cases: Customer', max_h_in=6.0)
IMG('use-case-2-rider', 'Use cases: Rider', max_h_in=6.5)
IMG('use-case-3-dispatcher', 'Use cases: Dispatcher', max_h_in=8.0)
IMG('use-case-4-admin', 'Use cases: Admin (inherits every Dispatcher use case)')

H('2.2 Class Diagrams')
P('The overview shows the layers (handlers, services, event bus, subscribers, store). The domain model shows the entities stored in PostgreSQL. '
  'The class diagram of each pattern appears with that pattern in Task 4.')
IMG('class', 'Class overview of the Go backend')
IMG('class-domain', 'Domain model')

H('2.3 Sequence Diagrams')
IMG('sequence-1-book', 'Sequence 1: book a parcel (Adapter, Factory Method, Observer)')
IMG('sequence-2-assign-and-status', 'Sequence 2: auto-assign a rider and update status (Strategy, State, Observer)')
IMG('sequence-3-live-tracking', 'Sequence 3: live tracking over WebSocket')

H('2.4 Activity Diagram')
IMG('activity-delivery', 'Delivery flow with failure, reschedule and return branches', max_h_in=8.0)

H('2.5 State Diagram')
IMG('state-parcel', 'Parcel lifecycle (implemented with the State pattern)', max_h_in=7.5)

# ------------------------------------------------------------------
TASK('TASK 3: Architecture Design')

H('3.1 Architecture Style')
P('Raasta uses an **Event-Driven Architecture** with layered internals. Every state change (order booked, rider assigned, status changed, '
  'location updated, photo added) is published as a domain event on an in-process event bus. Independent subscribers react to it: '
  'the WebSocket hub pushes it to browsers, the alert service raises or closes alerts, the ETA service recalculates arrival time, '
  'the notification service informs the customer, and the audit log stores it. Inside the Go service, requests flow '
  'handlers → services → repositories. When Azure runs several copies (replicas) of the API, a relay subscriber carries each event '
  'to the other replicas through PostgreSQL LISTEN/NOTIFY, so every browser gets every live update whichever replica it is connected to.')

H('3.2 Architecture Diagram')
IMG('architecture', 'Event-driven architecture of Raasta', max_h_in=6.5)

H('3.3 Components')
TABLE([
    ['Component', 'Responsibility'],
    ['React frontend', 'Dispatcher dashboard, customer booking and tracking, rider app. Served as static files.'],
    ['HTTP handlers', 'Validate requests, check the JWT and role, call services.'],
    ['OrderService', 'Booking and lifecycle transitions through the State pattern; publishes order events.'],
    ['PricingService', 'Price quotes through the Factory Method pattern.'],
    ['AssignmentService', 'Picks a rider with the selected Strategy.'],
    ['RiderService', 'Rider profiles, location updates and covered areas; publishes rider events.'],
    ['events.Bus', 'In-process publish/subscribe (Observer), one topic per event type.'],
    ['ws.Hub', 'Subscriber; pushes events to connected browsers, filtered by role and order.'],
    ['AlertService', 'Subscriber; raises alerts for failed, unassigned and delayed orders and resolves them when the cause goes away.'],
    ['ETAService', 'Subscriber; recomputes ETA on each rider location update.'],
    ['NotificationService', 'Subscriber; writes in-app notifications for the customer.'],
    ['AuditLog', 'Subscriber; stores every event in `order_events` (order timeline).'],
    ['relay.Relay', 'Subscriber; sends each event to the other API replicas with PostgreSQL `pg_notify`, listens for theirs, and hands them to the local `ws.Hub` only.'],
    ['store (repositories)', 'PostgreSQL access through pgx.'],
    ['geo.Provider', 'Adapter over map/route providers (offline grid router or OSRM).'],
], [2400, 6626])

H('3.4 Communication Between Components')
B(['**Browser → API:** REST over HTTPS with a JWT bearer token.',
   '**API → Browser:** WebSocket (`/ws`) messages `{type, payload, ts}`.',
   '**Inside the API:** synchronous calls handler → service → repository; asynchronous fan-out through the event bus, one goroutine and buffered channel per subscriber.',
   '**Between API replicas:** PostgreSQL `LISTEN/NOTIFY` on the channel `raasta_events`, used by `relay.Relay`. Events from another replica go to the local WebSocket hub only, so audit, alerts, ETA and notifications still run once.',
   '**Maps:** the browser loads the Google Maps JavaScript API directly; route geometry comes from our backend.'])

H('3.5 Justification')
B(['Live tracking is a stream of events, and many parts of the system react to the same event.',
   'New reactions (for example SMS) are added as subscribers without changing the publishers.',
   'The style maps directly onto the Observer pattern, so architecture and patterns reinforce each other.'])
TABLE([
    ['Alternative', 'Why not chosen'],
    ['Layered monolith', 'Each status change would call WebSocket push, alerts, ETA, audit and notifications directly; the publisher grows with every new reaction.'],
    ['Microservices', 'Several deployables, a broker and service discovery for a 3-person, 3-week prototype on about USD 50 of Azure credit.'],
    ['Event-driven with external broker', 'Durable events but extra cost and setup. Our `Bus` interface lets a broker replace the in-process bus later.'],
], [2600, 6426])

H('3.6 How the Code Reflects the Style')
B(['`events/bus.go` provides `Subscribe(topic, handler)` and `Publish(event)`.',
   'Services only call `Publish`; no service imports `ws`, `alerts`, `eta`, `notify` or `audit`.',
   '`cmd/api/main.go` is the only place where subscribers are wired to topics.',
   'Scaling out did not change the style: `relay/relay.go` is one more subscriber, and the publishers do not know it exists.'])

H('3.7 Advantages and Limitations')
P('**Advantages:** loose coupling between producers and consumers, real-time UI, easy to extend, events double as an audit trail.')
P('**Limitations:** harder to trace and debug; the in-process bus loses queued events on a crash (acceptable for a prototype; '
  'Azure Service Bus would fix it); views are eventually consistent; ordering is guaranteed per subscriber only. '
  'PostgreSQL NOTIFY is fire-and-forget, so a replica that is reconnecting to the database misses the events sent in the meantime (the browser '
  'catches up when it refetches). The load test on Azure first showed that live events did not cross API replicas: with several replicas a '
  'tracking page missed some rider updates. This was fixed with the LISTEN/NOTIFY relay (section 3.4), which needs no new Azure service. '
  'A check with 3 replicas showed that 8 of 8 tracking pages received 20 of 20 rider updates.')

# ------------------------------------------------------------------
TASK('TASK 4: Design Patterns')
P('Five patterns are implemented: one creational, one structural and three behavioural.')
TABLE([
    ['Pattern', 'Category', 'Where (backend/internal/)'],
    ['Factory Method', 'Creational', '`pricing/factory.go`, `pricing/calculators.go`'],
    ['Adapter', 'Structural', '`geo/provider.go`, `geo/simple_adapter.go`, `geo/osrm_adapter.go`'],
    ['Observer', 'Behavioural', '`events/bus.go`, wired in `cmd/api/main.go`; `relay/relay.go` across replicas'],
    ['State', 'Behavioural', '`order/state.go`, used by `order/service.go`'],
    ['Strategy', 'Behavioural', '`assignment/strategy.go`, `nearest.go`, `leastloaded.go`, `zone.go`'],
], [2000, 1600, 5426])

H('4.1 Factory Method (Creational)')
P('**Problem:** price rules differ per service type (Standard, Same-day, Fragile). Callers should not switch on the type everywhere.')
P('**Why suitable:** each creator decides which calculator to create, while the pricing algorithm `Price()` is written once in the base creator. '
  'A new service type is one new creator and calculator.')
P('**Implementation:** `PricingFactory` declares the factory method `CreateCalculator()`. `StandardPricingFactory`, `SameDayPricingFactory` '
  'and `FragilePricingFactory` each return their own `PriceCalculator`. `PricingService` keeps one creator per service type.')
IMG('class-pattern-factory', 'Factory Method: pricing')
LABEL('CODE:')
CODE('''
// PricingFactory is the Creator.
type PricingFactory interface {
	CreateCalculator() PriceCalculator // the factory method
	Price(spec order.ParcelSpec, distanceKm float64) int
}

// Price is implemented once for every service type.
func (b *basePricingFactory) Price(spec order.ParcelSpec, km float64) int {
	return int(math.Round(b.self.CreateCalculator().Quote(spec, km)))
}

// SameDayPricingFactory is a ConcreteCreator.
func (f *SameDayPricingFactory) CreateCalculator() PriceCalculator {
	return SameDayCalculator{cfg: f.cfg}
}''', 'backend/internal/pricing/factory.go')

H('4.2 Adapter (Structural)')
P('**Problem:** route geometry and distances can come from providers with different APIs (an offline grid router, an OSRM server). '
  'The services need one interface.')
P('**Why suitable:** each provider is wrapped once; services, the ETA subscriber and the nearest-rider strategy depend only on `geo.Provider`. '
  'The provider is chosen at start-up from `GEO_PROVIDER`.')
P('**Implementation:** `Provider` is the target. `SimpleGridAdapter` adapts `gridRouter`; `OSRMAdapter` adapts `osrmClient`.')
IMG('class-pattern-adapter', 'Adapter: map provider')
LABEL('CODE:')
CODE('''
// Provider is the Adapter Target.
type Provider interface {
	Geocode(ctx context.Context, address string) (Point, error)
	Route(ctx context.Context, from, to Point) (Route, error)
	Distance(from, to Point) float64
}

// SimpleGridAdapter adapts gridRouter to Provider (offline, no network).
func (s *SimpleGridAdapter) Route(_ context.Context, from, to Point) (Route, error) {
	km := s.Distance(from, to)
	return Route{
		Points:      s.router.StraightLine(from, to, routePoints),
		DistanceKm:  km,
		DurationMin: km / avgSpeedKmh * 60,
	}, nil
}''', 'backend/internal/geo/provider.go, simple_adapter.go')

H('4.3 Observer (Behavioural)')
P('**Problem:** many parts must react to the same change (live UI, alerts, ETA, audit, notifications) without the publisher knowing them.')
P('**Why suitable:** it is the code-level form of our event-driven architecture. Publishers call `Publish`; subscribers register in one place.')
P('**Implementation:** `events.Bus` is the subject. Each `Subscribe` call gets its own buffered channel and goroutine, so a slow subscriber '
  'does not block the request and each subscriber receives events in publish order. `relay.Relay` is one more observer: it forwards events to '
  'the other API replicas through PostgreSQL LISTEN/NOTIFY and gives their events to the local `ws.Hub`.')
IMG('class-pattern-observer', 'Observer: event bus')
LABEL('CODE:')
CODE('''
func (b *Bus) Publish(e Event) {
	...
	for _, s := range b.subs[e.Type] {
		s.ch <- e // each subscriber's own goroutine calls Handle(e)
	}
}

// cmd/api/main.go: the only place subscribers are wired
bus.Subscribe(events.OrderStatusChanged, alertSvc)
bus.Subscribe(events.RiderLocation, etaSvc)
bus.Subscribe(events.OrderStatusChanged, notifySvc)
bus.Subscribe(events.NotificationCreated, hub)''', 'backend/internal/events/bus.go, backend/cmd/api/main.go')

H('4.4 State (Behavioural)')
P('**Problem:** the actions allowed on a parcel depend on its status; illegal jumps such as Booked → Delivered must be impossible.')
P('**Why suitable:** each status is a class that allows only its own transitions, so the rules live in one place and the API returns '
  '409 Conflict for anything else.')
P('**Implementation:** `OrderState` has one method per action. `baseState` rejects every action with `ErrIllegalTransition`; each of the '
  '11 concrete states overrides only what it allows. `OrderService.Transition` asks the current state for the next one.')
IMG('class-pattern-state', 'State: parcel lifecycle')
LABEL('CODE:')
CODE('''
func (AssignedState) PickUp(*Order) (OrderState, error) { return PickedUpState{}, nil }
func (PickedUpState) Depart(*Order) (OrderState, error) { return InTransitState{}, nil }

func (OutForDeliveryState) Deliver(o *Order, otp string) (OrderState, error) {
	if !o.CheckOTP(otp) {
		return nil, ErrInvalidOTP
	}
	...
}

// order/service.go: OrderService.Transition
case ActionPickUp:
	next, err = st.PickUp(o)
...
o.SetState(next)''', 'backend/internal/order/state.go, service.go')

H('4.5 Strategy (Behavioural)')
P('**Problem:** the rule for choosing a rider must be switchable at runtime: nearest, least loaded, or by zone.')
P('**Why suitable:** the dispatcher picks the rule in the UI; each rule is a separate class behind one interface, and new rules need no change to the service.')
P('**Implementation:** `AssignmentService` holds a map of strategies and calls `Pick` on the one named in the request.')
IMG('class-pattern-strategy', 'Strategy: rider assignment')
LABEL('CODE:')
CODE('''
type Strategy interface {
	Name() string
	Pick(o *order.Order, riders []rider.Rider) (*rider.Rider, error)
}

func (s *AssignmentService) AutoAssign(ctx context.Context, orderID, strategy string) (string, error) {
	st, ok := s.strategies[strategy]
	...
	r, err := st.Pick(o, riders)
	...
	s.orders.Assign(ctx, orderID, r.ID, st.Name())
}''', 'backend/internal/assignment/strategy.go, service.go')

# ------------------------------------------------------------------
TASK('TASK 5: Implementation (Working Prototype)')

H('5.1 Technology Stack')
TABLE([
    ['Layer', 'Technology'],
    ['Backend', 'Go (standard `net/http`), pgx, coder/websocket, golang-jwt, bcrypt'],
    ['Database', 'PostgreSQL 16'],
    ['Frontend', 'React 19, TypeScript, Vite, TanStack Query, Tailwind CSS, shadcn/ui'],
    ['Maps', 'Google Maps JavaScript API (Demo Key): rendering, markers, polylines, address search'],
    ['Deployment', 'Docker image (distroless) on Azure Container Apps; frontend on Azure Static Web Apps; Azure PostgreSQL'],
    ['Testing', 'Go unit and integration tests; k6 load tests with Grafana dashboards'],
], [1800, 7226])

H('5.2 Core Functionality')
B(['**Customer:** register, book a parcel with a live quote and map pin, see the tracking ID and delivery code, track live, receive notifications, cancel or reschedule.',
   '**Dispatcher:** dashboard with KPIs and alerts, orders table with filters, manual or strategy-based assignment, live map, area coverage, daily report.',
   '**Rider:** mobile task list, step-by-step status buttons, pickup and delivery photos, OTP delivery, fail with reason, live location sharing, history and profile.',
   '**Admin:** manage riders, their photos and covered areas, plus every dispatcher function.'])

H('5.3 How the Prototype Shows the Architecture and Patterns')
B(['Booking a parcel runs the Adapter (distance), Factory Method (price) and publishes `order.created` (Observer).',
   'Auto-assign runs the chosen Strategy, then the State pattern moves the order to Assigned and the event reaches the dashboard over WebSocket without a refresh.',
   'An illegal action (for example delivering an order that is only Assigned) returns 409 Conflict from the State pattern.',
   'A rider location update reaches the public tracking page as `rider.location` and `order.eta_changed` events.'])

H('5.4 Testing')
P('`go vet` and `go test ./...` pass for all backend packages, including store integration tests on PostgreSQL. The State tests cover all '
  '11 × 10 state/action pairs. The frontend passes type checking, linting and the production build.')

LABEL('OUTPUT:')
IMG('/tmp/claude-1000/s/829369019738/scratchpad/rep/img/shot-dispatch-light.png', 'Dispatcher dashboard: KPIs, alerts and live map')
IMG('/tmp/claude-1000/s/829369019738/scratchpad/rep/img/shot-orders.png', 'Orders page with the detail panel and auto-assign by strategy')
IMG('/tmp/claude-1000/s/829369019738/scratchpad/rep/img/shot-track.png', 'Public tracking page with live rider position and ETA')
IMG('/tmp/claude-1000/s/829369019738/scratchpad/rep/img/shot-rider-tasks.png', 'Rider app: task list on a phone', max_h_in=5.0)
IMG('/tmp/claude-1000/s/829369019738/scratchpad/rep/img/shot-areas.png', 'Area coverage and live rider map')
IMG('/tmp/claude-1000/s/829369019738/scratchpad/rep/img/shot-reports.png', 'Daily report')

H('5.5 Deployment on Azure')
P('The prototype is live at **https://blue-glacier-0bd551e00.3.azurestaticapps.net**. It runs on an Azure for Students subscription.')
TABLE([
    ['Part', 'Azure service', 'Setup'],
    ['Frontend', 'Static Web Apps (Free)', 'React build served from a global CDN'],
    ['API', 'Container Apps (Consumption), UAE North', '0.5 vCPU / 1 GiB per replica, autoscale 1 to 5 replicas on HTTP load, health checks on /healthz'],
    ['Database', 'PostgreSQL Flexible Server B1ms, UAE North', 'PostgreSQL 16, SSL required, firewall limited to Azure services'],
    ['Image', 'GitHub Container Registry', 'Built by GitHub Actions on every backend change'],
], [1500, 3000, 4526])
P('Secrets (database password, JWT key) are stored as Container Apps secrets and never committed. UAE North was used because Central India '
  'refused the database size for this subscription. Estimated cost is about USD 25 to 30 for the evaluation window, within the credit (NFR6).')

H('5.6 Load Testing (k6)')
P('k6 simulated four kinds of users at once: dispatchers browsing orders, public tracking pages holding a WebSocket open, riders sending '
  'location every 2 seconds, and customers booking parcels that were then assigned, picked up and delivered. The stress profile ramped up '
  'to 665 virtual users over 8 minutes against the live Azure API. Results streamed into Grafana.')
TABLE([
    ['Metric', 'Target (NFR1)', 'Result'],
    ['Peak virtual users', '200', '665'],
    ['Requests', '', '198,010 (peak about 800 per second)'],
    ['p95 response time (whole run)', '< 300 ms', '148 ms'],
    ['Failed requests', '< 1%', '0%'],
    ['WebSocket event latency p95', '< 250 ms', '49 ms (18,140 events)'],
    ['Deliveries completed during the test', '', '145'],
    ['API replicas', '', 'Scaled 1 → 5 automatically'],
], [3400, 1800, 3826])
P('**Breaking point:** p95 stayed between 94 and 112 ms up to 525 users and 630 requests per second. It crossed 300 ms only at about '
  '650 users and 800 requests per second, with no failed requests. At that point each API replica used at most half of its CPU and the database '
  'peaked at 59% CPU, while the test laptop was receiving about 10 MB/s. The limit reached was most likely the laptop\'s connection, not Azure.')
P('**Found and fixed:** while the API ran on 5 replicas, a tracking page only received rider updates handled by its own replica, because the event '
  'bus was in-process. The `relay.Relay` subscriber (PostgreSQL LISTEN/NOTIFY) fixed this. `loadtest/verify-relay.js` then ran against Azure with 3 replicas: '
  '8 public tracking sockets each received all 20 rider location updates, and no request failed.')
IMG('/tmp/claude-1000/s/829369019738/scratchpad/rep/img/grafana-stress-dashboard.png', 'Grafana dashboard of the stress test on Azure', max_h_in=7.8)

# ------------------------------------------------------------------
TASK('References')
refs = [
    'Bahria University, Software Design & Architecture Lab, Semester Project brief, Fall 2026.',
    'E. Gamma, R. Helm, R. Johnson, J. Vlissides, Design Patterns: Elements of Reusable Object-Oriented Software, Addison-Wesley, 1994.',
    'Go standard library: https://pkg.go.dev/std',
    'pgx v5 PostgreSQL driver: https://github.com/jackc/pgx',
    'coder/websocket: https://github.com/coder/websocket',
    'golang-jwt/jwt v5: https://github.com/golang-jwt/jwt',
    'golang.org/x/crypto/bcrypt: https://pkg.go.dev/golang.org/x/crypto/bcrypt',
    'PostgreSQL 16 documentation: https://www.postgresql.org/docs/16/',
    'React: https://react.dev; Vite: https://vite.dev; TypeScript: https://www.typescriptlang.org',
    'React Router: https://reactrouter.com; TanStack Query: https://tanstack.com/query',
    '@vis.gl/react-google-maps: https://visgl.github.io/react-google-maps/',
    'Tailwind CSS: https://tailwindcss.com; shadcn/ui: https://ui.shadcn.com; Radix UI: https://www.radix-ui.com',
    'cmdk: https://cmdk.paco.me; Sonner: https://sonner.emilkowal.ski; Lucide icons: https://lucide.dev; Geist font: https://vercel.com/font',
    'Google Maps Platform, Maps Demo Key: https://developers.google.com/maps/demo-key',
    'Onfleet, Courier management system features: https://onfleet.com/blog/courier-management-system/',
    'PlantUML: https://plantuml.com; Kroki: https://kroki.io',
    'Docker: https://docs.docker.com; Distroless images: https://github.com/GoogleContainerTools/distroless',
    'Microsoft Azure documentation: https://learn.microsoft.com/azure/',
    'k6 documentation: https://grafana.com/docs/k6/',
]
for k, r in enumerate(refs, 1):
    P(f'[{k}] {r}', jc='left', after=80, size=22)

# 01 — Requirements

## System overview
Raasta is a web system for a courier company operating in Islamabad and Rawalpindi. Customers book parcels and track them live. Dispatchers assign riders and watch deliveries on a map. Riders update parcel status and send their location from a phone browser.

## Objectives
- Book a parcel and get a tracking ID in under a minute.
- Show every active parcel's live position and status to dispatchers.
- Assign riders manually or automatically using a selectable assignment strategy.
- Give customers a public tracking page with a live map and timeline.
- Record proof of delivery and handle failed deliveries and returns.

## Stakeholders and user roles
| Role | Who | Main goals |
|---|---|---|
| Customer | Sender or recipient | Book, pay (COD/prepaid flag), track, get notified |
| Dispatcher | Hub operations staff | See all orders, assign riders, resolve alerts |
| Rider | Delivery courier | See assigned tasks, update status, share location, record proof of delivery |
| Admin | Company manager | Manage riders and their areas; everything a dispatcher can do (incl. reports); pricing and hubs are future work |
| (External) Google Maps | Map provider | Map tiles and markers |

## Functional requirements
FR1 Customers can register and log in; dispatchers, riders and admins log in with role-based access.
FR2 Customers can book a parcel (sender, recipient, addresses with map pin, weight, dimensions, service type, payment type). The system returns a tracking ID and a price.
FR3 The system calculates price from weight, dimensions (volumetric weight), distance and service type.
FR4 Anyone with a tracking ID can view a public tracking page with status, timeline, ETA, live rider position, parcel photos and, while the parcel is with the rider, the rider's first name, vehicle and photo.
FR5 Dispatchers can list, search and filter orders by status, date, area and rider.
FR6 Dispatchers can assign or reassign a rider manually.
FR7 The system can auto-assign a rider using a chosen strategy (nearest, least loaded, by zone).
FR8 Riders can see their assigned tasks in order and move a parcel through its lifecycle (picked up, in transit, out for delivery, delivered, failed).
FR9 Riders send location updates; dispatchers and customers see positions update live without refreshing.
FR10 Riders record proof of delivery (OTP from recipient and/or photo).
FR11 Failed deliveries create an alert, record a reason, and can be rescheduled or returned to sender.
FR12 The dashboard shows today's KPIs (total, pending, in transit, delivered, failed) and an alerts list.
FR13 The system notifies customers of status changes (in-app; email stub).
FR14 Admins can manage riders (create, deactivate, vehicle type, home zone, covered areas, verification photo).
FR15 Every state change is stored as an event (audit trail) and shown in the order timeline.
FR16 Staff can see which areas have riders and which have orders waiting with none, and watch active riders on a live map.
FR17 Riders can see their finished deliveries (history) and their profile with today's totals (delivered, failed, cash collected), and open a task's address in phone navigation.
FR18 Dispatchers can view a daily report: deliveries and failures per rider, failure reasons, deliveries by hour and by area, COD collected.
FR19 Logged-in customers can list their parcels, see a parcel's delivery code again, and cancel a parcel before pickup.

## Non-functional requirements
NFR1 Performance: p95 REST latency < 300 ms and WebSocket fan-out < 250 ms at 200 concurrent virtual users (measured with k6).
NFR2 Availability: deployed on Azure, reachable for the 3-week evaluation window.
NFR3 Security: JWT auth (secret from the environment), bcrypt passwords, role checks on every endpoint, sign-in rate limit, HTTPS only, Maps key restricted by HTTP referrer.
NFR4 Usability: dashboard works on desktop and tablet; rider view works on a phone; WCAG AA contrast; keyboard reachable.
NFR5 Maintainability: layered Go packages, patterns in named files, docs kept in sync.
NFR6 Cost: total Azure spend ≤ USD 50 for the evaluation window.
NFR7 Portability: the database and the API image run locally with `docker compose --profile app up` (the same image as Azure); the frontend runs with `npm run dev` or as static files.

## Scope
In scope: booking, pricing, tracking, assignment, rider workflow, proof of delivery, failed/returns, alerts, KPIs, live map, parcel photos (pickup and delivery).
Out of scope: real payment gateway, SMS gateway, route optimisation across many stops, native mobile apps, in-product simulation.

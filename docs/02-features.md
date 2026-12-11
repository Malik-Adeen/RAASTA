# 02 — Features

Researched against common courier/delivery management systems (Onfleet, ClickPost, LogiNext, typical courier management products). Their shared core: order management, dispatch dashboard, rider app, real-time GPS tracking, proof of delivery, customer notifications, reports.

Priority: **P0** = must ship for the demo. **P1** = ship if time allows. **P2** = mention in report as future work.

## Dispatcher dashboard (approved design: Dispatch dashboard v2)
| Feature | Priority | Notes |
|---|---|---|
| KPI strip: total, pending, in transit, delivered, failed (+ change vs yesterday) | P0 | |
| Orders table: search, filter by status/date/area/rider, pagination | P0 | |
| Select order → detail card (parcel photos, from/to, ETA, payment, rider, timeline) | P0 | |
| Live map of the selected order: route polyline, start, destination, rider marker | P0 | Google Maps Demo Key |
| Live updates over WebSocket (positions, status, alerts) | P0 | Observer |
| Alerts that close themselves when the cause goes away, with a fixing action per alert (Assign, Reschedule, View) and Dismiss with a 30 min snooze | P0 | Observer |
| Needs-attention list: failed, unassigned, delayed, returned | P0 | |
| Assign / reassign rider (manual) | P0 | |
| Auto-assign with selectable strategy | P0 | Strategy |
| Create order from dashboard | P1 (done) | Same booking page (`/book`), open to dispatcher and admin |
| All-riders map view (fleet) | P1 (done 2 Dec) | Live rider map on `/areas` (see Admin) |
| Daily report (`/reports`, FR18): delivered, failed, success rate, COD collected, average delivery time; per-rider table, failure reasons, deliveries by hour, by area; any past day; Print / Save PDF | P1 (done 2 Dec) | On-time % is not built: orders have no promised time (`eta_at` is a moving estimate). |
| Export orders CSV | P2 | |

## Customer
| Feature | Priority |
|---|---|
| Book a parcel with map-pinned addresses, size, weight, service, payment type | P0 |
| Instant price quote | P0 |
| Public tracking page by tracking ID: status, timeline, ETA, live map, parcel photos | P0 |
| My parcels list (logged-in) | P1, done |
| In-app notifications on status change (bell with unread count, live toast; email is a log-only stub) | P1, done |
| Reschedule after failed delivery | P1, done (My parcels) |
| Rate the delivery | P2 |

## Rider (mobile web view)
| Feature | Priority |
|---|---|
| Today's tasks in order | P0 |
| Status buttons following the parcel state machine | P0 |
| Location ping (browser geolocation, or k6 script for demos) | P0 |
| Proof of delivery: recipient OTP | P0 |
| Proof of delivery: photo upload (pickup + delivery photo, required in the rider UI, shown on the order card and public tracking page) | P0 (done 2 Dec, moved up at the student's request) |
| Mark failed with reason | P0 |
| Open address in Google Maps navigation | P0 (FR17, done 2 Dec: Navigate button, pickup address while assigned, drop-off after) |

### Rider app (`/rider`, done 2 Dec)
Mobile-first, works on desktop. One shell with a top bar and a bottom tab bar; the shell stays mounted so tabs switch at once.
| Screen | What it does |
|---|---|
| Tasks `/rider` | Today strip (active, delivered today, COD to collect), location-sharing switch, tasks grouped "Now" and "To pick up". Each card: tracking id, status, next step, area to area, recipient, COD, Call and Navigate. |
| Task `/rider/task/:id` | Own page (deep-linkable, Back works). Step tracker, details, **Photos with a pickup slot and a delivery slot always visible** (Take photo with the camera, or Choose from gallery; thumbnail, Retake, upload progress, retry), then the action for the current step. Delivery needs the delivery photo and the 4-digit code; "Couldn't deliver" asks for a reason and cannot be undone. Finished orders open read-only. |
| Install and offline (done 2 Dec) | Installable rider app (manifest, service worker, "Install app" on Profile). Photos taken with no connection are saved on the phone (IndexedDB) and upload by themselves when online; a queued photo counts for the pickup / delivery photo rule, but status changes need the network. |
| History `/rider/history` | Finished orders from `GET /riders/me/history`, grouped Today / Yesterday / date, status, time, COD. |
| Profile `/rider/profile` | Photo, name, phone, vehicle, home area and areas, today's stats (delivered, failed, COD collected), theme, Sign out. |

## Admin
| Feature | Priority |
|---|---|
| Manage riders (create, deactivate, vehicle, home zone, photo) | P0 |
| Rider areas: a rider covers several gazetteer areas (home area always included). Admin edits them on the Riders page (chips, searchable picker) and on the Areas page; `ZoneStrategy` uses them | P0 (done 2 Dec) |
| Area coverage page (`/areas`, "Live map & areas", dispatcher and admin): areas sorted uncovered-and-waiting first, riders covering each (avatars), waiting and active orders, "Uncovered" warning, map with one marker per area coloured by coverage; admin adds or removes riders per area | P0 (done 2 Dec) |
| Live rider map: every active rider on the map as a droplet pin with their photo, ring colour free / on delivery / offline, hover card with areas and tasks, positions move on `rider.location` | P0 (done 2 Dec) |
| Rider verification photo: the admin uploads it; the customer sees it (with first name and vehicle) on the tracking page while the parcel is with the rider; dispatchers see it on the riders page and order card | P0 (done 2 Dec) |
| Pricing settings (base, per kg, per km, service multipliers) | P1, not built (prices come from `pricing.DefaultConfig()`) |
| Hubs and zones (editing) | P2 (hubs are seeded and read-only) |

## Platform
| Feature | Priority |
|---|---|
| Role-based auth (customer, dispatcher, rider, admin) | P0 |
| Event log / audit trail per order | P0 |
| Health endpoint + structured logs (for Azure monitoring during k6) | P0 |
| Seed script with Islamabad/Rawalpindi demo data | P0 |
| Rate limiting on public tracking endpoint | P1, done (`TRACK_RATE_PER_MIN`) |
| Sign-in rate limit, deactivated riders blocked, role check on every route | P0, done 3 Dec (security pass) |
| Docker image (distroless, self health check) + Static Web Apps config, ready for Azure | P0, done 3 Dec |

## Parcel photos (replaces the 3D element)
The rider takes a pickup photo and a delivery photo. The order card, rider task page and tracking page show them; before the first photo they show "Photos appear when the rider collects the parcel". The 3D parcel viewer was removed on 2 Dec at the student's request, so the app uses real photos only. The booking page shows the typed dimensions as text.

## Not building
In-product simulation, payments, SMS, multi-stop route optimisation, native apps.

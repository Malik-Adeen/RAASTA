# 06 — API and WebSocket contract

Base path `/api/v1`. JSON. Auth: `Authorization: Bearer <JWT>` unless marked public.

## Auth
| Method | Path | Role |
|---|---|---|
| POST | /auth/register | public (customers) |
| POST | /auth/login | public (429 after `LOGIN_RATE_PER_MIN` attempts a minute per IP or per email; 403 for a deactivated rider) |
| GET | /auth/me | any |

## Orders
| Method | Path | Role | Purpose |
|---|---|---|---|
| POST | /quotes | public | Price quote (Factory) |
| POST | /orders | customer, dispatcher | Book parcel |
| GET | /orders | dispatcher, admin | List/search/filter/paginate |
| GET | /orders/mine | customer | Same filters, always the caller's own orders ("My parcels") |
| GET | /orders/{id} | owner, dispatcher, rider | Detail + timeline + `photos`. A rider only gets orders assigned to them; any other id answers 404 (existence is not leaked), same for a customer and another customer's order. |
| POST | /orders/{id}/assign | dispatcher | Manual assign `{riderId}` |
| POST | /orders/{id}/auto-assign | dispatcher | Strategy-based `{strategy}` |
| POST | /orders/{id}/transition | rider, dispatcher, customer (own: cancel, reschedule) | `{action: receive_at_hub|pickup|depart|out_for_delivery|deliver|fail|reschedule|return|cancel, reason?, otp?, hubId?}` (State; `hubId` for receive_at_hub) |
| GET | /track/{trackingId} | public, rate-limited | Public tracking view (no OTP, no phones), includes `photos` and, while the parcel is with the rider, `rider` |
| POST | /orders/{id}/photos/{stage} | rider (assigned), dispatcher | Parcel photo, `stage` = `pickup` or `delivery`. Body = raw image (`image/jpeg`, `png`, `webp`), ≤2 MiB → 201 `{stage, takenAt, url}`. Pickup allowed in assigned/picked_up/at_hub/in_transit, delivery in out_for_delivery/delivered (else 409). Publishes `order.photo_added`. |
| GET | /track/{trackingId}/photos/{stage} | public, rate-limited | The image bytes (`Cache-Control: private, max-age=300`) |
| GET | /track/{trackingId}/rider-photo | public, rate-limited | Photo of the rider currently assigned, so the customer can verify who is at the door. 200 image (`Cache-Control: private, max-age=300`) only while the order is `assigned`, `picked_up`, `in_transit` or `out_for_delivery`; 404 in every other status, with no rider, or no photo. The tracking ID is the secret, as for parcel photos. |

`/track` gains `rider?: {name, vehicle, hasPhoto}` only in those four statuses (omitted otherwise): `name` is the first name only, `vehicle` is `bike` or `van`. Rider phone and email are never in a public response.

Roles: **admin is a superset of dispatcher** (every dispatcher endpoint accepts admin; admin is not a customer or rider).

Object-level rules: customer sees and acts on own orders only (actions `cancel` before pickup, i.e. booked/at_hub/assigned/rescheduled, and `reschedule` after a failure); rider only on orders assigned to them (actions `pickup, depart, out_for_delivery, deliver, fail`); dispatcher/admin any. A forbidden GET returns 404 so order ids do not leak.

`photos: [{stage, takenAt, url}]` (always an array) is on `GET /orders/{id}`, order lists, rider tasks and `/track`. `GET /orders/{id}` also returns `deliveryOtp`, but only to the customer who owns the order (so a lost code can be shown again); never to riders, dispatchers or the public. Transitions do not require photos at the API level (k6 drives transitions without them); the rider UI requires them.

`POST /orders` → 201 `{orderId, trackingId, pricePkr, distanceKm, status, deliveryOtp}`. The OTP is returned only here (the customer gives it to the recipient).
`GET /orders` query: `status` (comma list), `riderId`, `zone`, `q`, `from`, `to`, `limit` (≤100), `offset` → `{items, total, limit, offset}`.

Errors: body `{"error": "message"}`. 400 validation, unknown action/strategy; 401 missing or bad token; 403 wrong role, or a write on someone else's order; 404 not found; 409 illegal transition, concurrent change, no rider available, email taken, photo not allowed in this status; 413 photo over 2 MiB; 415 not an image; 422 wrong delivery OTP, or unknown/empty rider areas; 429 tracking rate limit.

## Riders
| Method | Path | Role |
|---|---|---|
| GET | /riders | dispatcher, admin | Items carry `hasPhoto: boolean` (never the bytes) and `areas: string[]` (sorted; `zone` is the home area and is always in `areas`) |
| POST | /riders | admin | Optional `areas: string[]` (default `[zone]`; the home zone is always added). Unknown area name -> 422. |
| PUT | /riders/{id}/areas | admin | `{areas: string[]}` replaces the rider's areas, returns the rider (200). Names must be gazetteer areas (case-insensitive, stored canonical); the home area is added back if missing. 422 for an unknown name or an empty list, 404 unknown rider. Publishes `rider.areas_changed`. |
| GET | /riders/live | dispatcher, admin | Active riders for the live map, two queries: `{items: [{id, name, vehicle, zone, areas, hasPhoto, lastLat?, lastLng?, lastSeenAt?, status, currentTask, assignedTasks}]}`. `status` is computed server-side: `offline` (no ping or last ping over 10 min ago), else `busy` (has an assigned/picked_up/in_transit/out_for_delivery order), else `free`. `currentTask` = the most advanced order past pickup (`{orderId, trackingId, status, dropArea}`) or null; `assignedTasks` = assigned, not yet picked up (always an array). |
| PATCH | /riders/{id} | admin | `{active}` |
| PUT | /riders/{id}/photo | admin | Rider verification photo. Body = raw image (`image/jpeg`, `png`, `webp`), ≤2 MiB (exempt from the 1 MB body cap like the parcel photo POST) → 204. Replaces the old photo. 415 not an image, 413 too large, 404 unknown rider. Publishes `rider.photo_updated`. |
| GET | /riders/{id}/photo | dispatcher, admin, rider (own id only, else 403) | The image bytes, `Cache-Control: private, max-age=300`; 404 if the rider has no photo |
| GET | /riders/me | rider | Own profile: `{id, name, phone, vehicle, zone, areas, active, hasPhoto, load, lastLat?, lastLng?, lastSeenAt?, today: {deliveredCount, failedCount, codCollectedPkr, activeCount}}`. `today` is the Asia/Karachi calendar day (UTC+5): delivered and failed are counted from the `delivered` / `failed` status events of the rider's orders in the day, `codCollectedPkr` sums `pricePkr` of COD orders delivered in the day, `activeCount` is the live load (not per day). |
| GET | /riders/me/tasks | rider | In-progress orders (assigned .. out_for_delivery), same order DTO (with `photos`) |
| GET | /riders/me/history | rider | `?limit=` (default 30, max 100) `&offset=`. The rider's finished orders (`delivered`, `failed`, `returned_to_sender`, `rescheduled` while `rider_id` is still them), newest first by `updated_at`. Same list response and Order DTO as `/riders/me/tasks`. The caller is always the rider in the token; `riderId` and `status` query parameters are ignored. |
| POST | /riders/me/location | rider | `{lat, lng, orderId?}` (k6 uses this) |

## Notifications (FR13)
Any authenticated user; every call is scoped to the caller's own user id. In practice only customers get rows.
| Method | Path | Role | Purpose |
|---|---|---|---|
| GET | /notifications?limit=&offset= | any | `{items: [{id, orderId, trackingId, text, read, createdAt}], unread}`, newest first. `limit` 1-100 (default 20), `offset` >= 0. |
| POST | /notifications/{id}/read | any | 204. 404 if the id is unknown or belongs to someone else. Idempotent. |
| POST | /notifications/read-all | any | 204. Marks only the caller's rows. |

## Areas
| Method | Path | Role | Purpose |
|---|---|---|---|
| GET | /areas | dispatcher, admin | Every gazetteer area: `{items: [{name, center: {lat, lng}, riders: [{id, name, hasPhoto}], waitingOrders, activeOrders}]}`. `riders` = active riders whose areas include it; `waitingOrders` = booked/at_hub/rescheduled with no rider and `zone` = the area; `activeOrders` = assigned/picked_up/in_transit/out_for_delivery in the area. |

## Reports (FR18)
| Method | Path | Role | Purpose |
|---|---|---|---|
| GET | /reports/daily?date=YYYY-MM-DD | dispatcher, admin | One Asia/Karachi day (default today). 400 on a bad format or a future date. Counts come from `order_events` timestamps (not `orders.updated_at`), so past days stay correct; an order counts once per status per day. |

```json
{
  "date": "2026-12-02",
  "totals": { "booked": 12, "delivered": 8, "failed": 2, "cancelled": 1, "returned": 0,
              "codCollectedPkr": 14500, "avgDeliveryMinutes": 38.5 },
  "perRider": [ { "riderId": "uuid", "name": "Ali Raza", "hasPhoto": true, "delivered": 5, "failed": 1,
                  "codCollectedPkr": 9000, "avgDeliveryMinutes": 31.2, "activeNow": 2 } ],
  "failureReasons": [ { "reason": "Customer unavailable", "count": 2 } ],
  "byHour": [0, 0, "... 24 delivery counts, local hour 0..23 ..."],
  "byArea": [ { "area": "F-7", "delivered": 4, "failed": 1 } ]
}
```
- `booked` = orders created that day; `delivered/failed/cancelled/returned` = orders that reached that status that day. `codCollectedPkr` = price of orders delivered that day with `payment_type = cod`. `avgDeliveryMinutes` = latest `picked_up` event to the `delivered` event, `null` when nothing was delivered.
- `perRider` is sorted by `delivered` desc and includes active riders with no activity; `activeNow` is live (assigned to out_for_delivery), not historical.
- `failureReasons` come from the `reason` in the `failed` status event payload; empty becomes "No reason given". `byArea` uses `orders.zone` (the drop area), "Unknown area" when empty.
- No `onTimeRate`: an order has no promised delivery time (`eta_at` is a live estimate that moves), so there is nothing to measure against.

## Dashboard
| GET | /dashboard/kpis | dispatcher |
| GET | /alerts | dispatcher |
| POST | /alerts/{id}/resolve | dispatcher | **Dismiss** (UI label). Marks the alert resolved with resolution `dismissed` and publishes `alert.resolved` (reason `dismissed`). The 60 s sweep will not re-raise an `unassigned` or `delayed` alert for the same order for 30 minutes after a dismiss. Alerts that closed themselves (see below) do not snooze. 404 unknown id. |
| GET | /hubs | dispatcher, admin |
| GET | /strategies | dispatcher | names for the auto-assign dropdown: `least_loaded, nearest, zone` |

## Ops
| GET | /healthz | public |

## WebSocket `/ws?token=...` (or `?trackingId=` for public tracking)
Server → client message: `{ "type": string, "payload": object, "ts": RFC3339 }`

A socket gets the same events whichever API replica it is connected to: `relay/relay.go` forwards events between replicas through Postgres `LISTEN/NOTIFY` (see 03).
| type | payload |
|---|---|
| order.created | order summary |
| order.assigned | orderId, riderId, strategy |
| order.status_changed | orderId, from, to, reason? |
| rider.location | riderId, orderId?, lat, lng |
| order.eta_changed | orderId, etaAt |
| order.photo_added | orderId, stage, takenAt (no image bytes) |
| rider.photo_updated | riderId (staff sockets only; no image bytes) |
| rider.areas_changed | riderId, areas (full set after the change; staff sockets only) |
| alert.raised | alert (alertId, orderId, kind, message, createdAt) |
| alert.resolved | alertId, orderId, kind, reason (`auto` or `dismissed`) |
| notification.created | id, userId, orderId, trackingId, text, createdAt, status (the order status that caused it). Sent ONLY to authenticated sockets whose user id equals `userId`: not broadcast to staff, never to public `?trackingId=` sockets. Not stored in `order_events`. |

Alerts close themselves when the cause goes away (AlertService, Observer): `unassigned` on `order.assigned` or when the order leaves booked/at_hub/rescheduled; `delayed` when the order reaches delivered, failed, returned_to_sender or cancelled, or `order.eta_changed` gives a future ETA; `failed` when the order is rescheduled, returned or cancelled. `returned` is informational and stays until dismissed. Each auto-close publishes `alert.resolved` with reason `auto`. The dashboard row's primary action fixes the cause with existing endpoints: unassigned = `POST /orders/{id}/auto-assign {strategy: least_loaded}`, failed = `POST /orders/{id}/transition {action: reschedule}`, delayed = select the order.Client → server: `{ "type": "subscribe", "orderId": "..." }` to follow one order.

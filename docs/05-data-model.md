# 05 — Data model (PostgreSQL)

Matches migrations 0001–0007 (checked against the live schema 3 Dec). Update when migrations change.

| Table | Key columns |
|---|---|
| users | id, name, email, phone, password_hash, role (customer, dispatcher, rider, admin), created_at |
| riders | user_id (PK/FK users), vehicle (bike, van), zone, active, last_lat, last_lng, last_seen_at, photo (bytea, nullable), photo_content_type (migration 0004; verification photo shown to the customer, ≤2 MiB, client sends ≤800 px JPEG; list/get never load it and expose only `hasPhoto`), (load is derived: count of the rider's active orders; column dropped in 0002) |
| rider_areas | rider_id (FK riders, ON DELETE CASCADE), area (gazetteer name); PK (rider_id, area) (migration 0006). Areas a rider covers; backfilled from `riders.zone`. `riders.zone` is the home area and the service keeps it in the set (setting areas without it adds it back). |
| hubs | id, name, lat, lng |
| orders | id, tracking_id (PK-YY-NNNNN), customer_id, sender_name/phone, recipient_name/phone, pickup_address, pickup_lat/lng, drop_address, drop_lat/lng, weight_kg, length_cm, width_cm, height_cm, service_type, payment_type, price_pkr, zone, hub_id (FK hubs, nullable), status, rider_id, eta_at, delivery_otp, created_at, updated_at |
| order_events | id, order_id, type, from_status, to_status, actor_id, payload jsonb, created_at |
| rider_locations | id, rider_id, order_id, lat, lng, recorded_at (append-only history of location pings; the live position is `riders.last_lat/lng`. No pruning in the prototype: a 1 h k6 run adds a few hundred thousand small rows, well within 32 GB) |
| route_points | order_id, seq, lat, lng (route geometry from the geo adapter) |
| alerts | id, order_id, kind (failed, unassigned, delayed, returned), message, resolved, created_at, resolved_at, resolution (auto, dismissed; migration 0005) |
| notifications | id, user_id, order_id (ON DELETE CASCADE), text, read, created_at. Written by `notify.NotificationService`, one row per customer-visible status change. Migration 0007 adds `(user_id, created_at DESC)` for the list and a partial index `(user_id) WHERE NOT read` for the unread badge. |
| proofs | id, order_id, kind (otp, photo), photo_url, verified_at; for photos (migration 0003): stage (pickup, delivery), content_type, data (bytea, ≤2 MiB, client sends ≤1280 px JPEG), taken_by (riders.user_id), created_at. One photo per (order, stage); a retake replaces it. |

## Notes
- `status` uses the state machine in `04-design-patterns.md`; transitions only through `order/state.go`. Stored values: `booked, at_hub, assigned, picked_up, in_transit, out_for_delivery, delivered, failed, rescheduled, returned_to_sender, cancelled` (CHECK constraint).
- `zone` on orders is the pickup area (e.g. `F-7`); `ZoneStrategy` matches it against the rider's `rider_areas` (the home `riders.zone` is always one of them). Area coverage counts active riders only.
- `hub_id` is set by `receive_at_hub`.
- Tracking ID format `PK-YY-NNNNN`, e.g. `PK-26-46041` (year of booking + 5 random digits).
- Seed data: 9 riders (with portraits when `cmd/seed/photos/riders` has them), ~40 orders (pickup and delivery photos on every collected parcel) across F-7, G-9, Blue Area, I-8, Saddar, F-10, Bahria Town, I-10, Satellite Town (rider home zones, each rider also covers 1-2 nearest areas, F-6, E-11 and PWD stay uncovered on purpose; drop areas come from the whole gazetteer).

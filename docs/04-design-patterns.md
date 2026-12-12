# 04 — Design patterns

Brief requires ≥3 (one creational, one structural, one behavioral). We commit to five. Fill the "Code" column with real file paths as they are written.

| Pattern | Category | Problem it solves | Where | Code |
|---|---|---|---|---|
| Factory Method | Creational | Price rules differ per service type (Standard, Same-day, Fragile). Callers should not `switch` on type everywhere. | Creator interface `PricingFactory` (factory method `CreateCalculator()` + `Price()`), with `Price()` written once in the embedded abstract base `basePricingFactory`; concrete creators `StandardPricingFactory`, `SameDayPricingFactory`, `FragilePricingFactory` each create their `PriceCalculator` (`StandardCalculator`, …). `PricingService` holds one creator per service type. In Go: `PricingFactory` interface + embedded base struct. | `backend/internal/pricing/factory.go` (creators), `calculators.go` (products), `service.go` (`PricingService` client); test `pricing_test.go` |
| Adapter | Structural | Route geometry and geocoding can come from different providers with different APIs. The app needs one interface. | `geo.Provider` interface; `SimpleGridAdapter`, `OSRMAdapter` wrap each source. | `backend/internal/geo/provider.go` (Target), `simple_adapter.go` (`SimpleGridAdapter` + adaptee `gridRouter`), `osrm_adapter.go` (`OSRMAdapter` + adaptee `osrmClient`), `new.go` (picks one from `GEO_PROVIDER`) |
| Observer | Behavioral | Many parts must react to the same change (UI push, alerts, ETA, audit, notifications) without the publisher knowing them. | `events.Bus` with `Subscribe(topic, handler)` / `Publish(event)`. | `backend/internal/events/bus.go`, wired in `backend/cmd/api/main.go`; event types in `events/event.go` (incl. `order.photo_added`, `rider.photo_updated`), subscribers `audit/audit.go`, `ws/hub.go`, `relay/relay.go` (forwards events to the hubs on other API replicas via Postgres LISTEN/NOTIFY, and delivers theirs to the local hub only), `alerts/alerts.go`, `eta/eta.go`, `notify/notify.go` (reacts to `order.assigned` / `order.status_changed`, publishes `notification.created`, which only the hub and the relay receive; audit skips it); payloads `events/payloads.go` |
| State | Behavioral | A parcel's allowed actions depend on its status; illegal jumps (e.g. Booked → Delivered) must be impossible. | `OrderState` interface with one method per API action (`ReceiveAtHub/Assign/PickUp/Depart/OutForDelivery/Deliver/Fail/Reschedule/Return/Cancel`); one state type per status embeds `baseState`, which rejects every action with `ErrIllegalTransition` by default. `StateFor(status)` rebuilds the state when an order is loaded from the DB. | `backend/internal/order/state.go` (context: `order.go`; used by `service.go` `OrderService.Assign/Transition`; test: `state_test.go`, all 11×10 state/action pairs) |
| Strategy | Behavioral | Rider assignment rule must be switchable at runtime (nearest, least loaded, by zone). | `assignment.Strategy` interface; dispatcher picks it in the UI. | `backend/internal/assignment/strategy.go` (interface), `nearest.go`, `leastloaded.go`, `zone.go` (picks the least loaded active rider whose `areas` contain the order's zone, home area included), `service.go` (`AssignmentService` context) |

## Parcel state machine (State pattern)
```
Booked → AtHub → Assigned     (Booked → Assigned also allowed: pickup from sender) → PickedUp → InTransit → OutForDelivery → Delivered
                    ↑                                    │
                    └──── Rescheduled ◀── Failed ◀───────┘
                                          Failed → ReturnedToSender
Booked/AtHub/Assigned/Rescheduled → Cancelled   (any time before pickup)
Assigned → Assigned (reassign rider)
```

## For each pattern, the report needs
1. Name and category. 2. Problem. 3. Why suitable here. 4. Where and how implemented. 5. Code excerpt (short, from the real file).

## Viva notes
- Factory Method vs Simple Factory: a `switch`-based `For(type)` would be a Simple Factory. Ours is GoF Factory Method because subclasses override `CreateCalculator()` while `Price()` stays in the creator.
- Observer vs event-driven: Observer is the code-level pattern; event-driven is the system-level style built on it.
- Strategy vs State: Strategy is chosen from outside (dispatcher picks the rule); State changes itself as the parcel moves.

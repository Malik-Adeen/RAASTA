package store

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"raasta/internal/events"
	"raasta/internal/geo"
	"raasta/internal/order"
)

func TestOrdersRepoIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	var custID, riderID, hubID string
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(pool.QueryRow(ctx, `INSERT INTO users (name,email,password_hash,role)
		VALUES ('C','orders-c-'||gen_random_uuid()||'@x.pk','h','customer') RETURNING id`).Scan(&custID))
	must(pool.QueryRow(ctx, `INSERT INTO users (name,email,password_hash,role)
		VALUES ('R','orders-r-'||gen_random_uuid()||'@x.pk','h','rider') RETURNING id`).Scan(&riderID))
	_, err = pool.Exec(ctx, `INSERT INTO riders (user_id, vehicle) VALUES ($1,'bike')`, riderID)
	must(err)
	must(pool.QueryRow(ctx, `INSERT INTO hubs (name,lat,lng) VALUES ('H',33.7,73.0) RETURNING id`).Scan(&hubID))

	repo := NewOrdersRepo(pool)
	mk := func(tid, recipient string) *order.Order {
		o := order.NewOrder()
		o.TrackingID = tid
		o.CustomerID = custID
		o.Sender = order.Contact{Name: "Sender", Phone: "0300"}
		o.Recipient = order.Contact{Name: recipient, Phone: "0311"}
		o.Pickup = order.Location{Address: "A", Lat: 33.69, Lng: 73.05}
		o.Drop = order.Location{Address: "B", Lat: 33.72, Lng: 73.08}
		o.Parcel = order.ParcelSpec{WeightKg: 1.5, LengthCm: 10, WidthCm: 20, HeightCm: 30}
		o.ServiceType, o.PaymentType = order.ServiceSameDay, order.PaymentCOD
		o.PricePKR = 700
		o.Zone = "G-10"
		o.SetDeliveryOTP("4821")
		return o
	}
	suffix := time.Now().Format("150405.000000")
	o := mk("PK-T-"+suffix, "Zed"+suffix)
	route := []geo.Point{{Lat: 33.69, Lng: 73.05}, {Lat: 33.70, Lng: 73.06}, {Lat: 33.72, Lng: 73.08}}
	must(repo.Create(ctx, o, route))
	if o.ID == "" || o.CreatedAt.IsZero() {
		t.Fatalf("ids not set: %+v", o)
	}
	if err := repo.Create(ctx, mk(o.TrackingID, "dup"), nil); !errors.Is(err, order.ErrDuplicate) {
		t.Fatalf("duplicate: %v", err)
	}

	got, err := repo.Get(ctx, o.ID)
	must(err)
	if got.DeliveryOTP() != "4821" || got.Status() != order.StatusBooked || got.Parcel.WeightKg != 1.5 ||
		got.Zone != "G-10" || got.PricePKR != 700 || got.Drop.Lat != 33.72 {
		t.Fatalf("round trip: %+v", got)
	}
	byT, err := repo.GetByTrackingID(ctx, o.TrackingID)
	must(err)
	if byT.ID != o.ID {
		t.Fatal("tracking lookup")
	}
	if _, err := repo.Get(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, order.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	rt, err := repo.Route(ctx, o.ID)
	must(err)
	if len(rt) != 3 || rt[1].Lat != 33.70 {
		t.Fatalf("route %v", rt)
	}

	// UpdateState: success, stale from, unknown rider/hub.
	next, err := got.State().Assign(got, riderID)
	must(err)
	got.SetState(next)
	must(repo.UpdateState(ctx, got, order.StatusBooked))
	if got.UpdatedAt.IsZero() {
		t.Error("UpdatedAt not set")
	}
	again, _ := repo.Get(ctx, o.ID)
	if again.Status() != order.StatusAssigned || again.RiderID == nil || *again.RiderID != riderID {
		t.Fatalf("after update: %+v", again)
	}
	if err := repo.UpdateState(ctx, got, order.StatusBooked); !errors.Is(err, order.ErrConflict) {
		t.Fatalf("stale: %v", err)
	}
	bad := "00000000-0000-0000-0000-000000000001"
	again.RiderID = &bad
	if err := repo.UpdateState(ctx, again, order.StatusAssigned); !errors.Is(err, order.ErrRiderNotFound) {
		t.Fatalf("rider fk: %v", err)
	}
	again.RiderID = &riderID
	again.HubID = &bad
	if err := repo.UpdateState(ctx, again, order.StatusAssigned); !errors.Is(err, order.ErrHubNotFound) {
		t.Fatalf("hub fk: %v", err)
	}

	// Walk to delivered; proofs row appears.
	again.HubID = &hubID
	cur := again
	for _, step := range []func(*order.Order) (order.OrderState, error){
		func(o *order.Order) (order.OrderState, error) { return o.State().PickUp(o) },
		func(o *order.Order) (order.OrderState, error) { return o.State().Depart(o) },
		func(o *order.Order) (order.OrderState, error) { return o.State().OutForDelivery(o) },
		func(o *order.Order) (order.OrderState, error) { return o.State().Deliver(o, "4821") },
	} {
		from := cur.Status()
		ns, err := step(cur)
		must(err)
		cur.SetState(ns)
		must(repo.UpdateState(ctx, cur, from))
	}
	var proofs int
	must(pool.QueryRow(ctx, `SELECT count(*) FROM proofs WHERE order_id=$1 AND kind='otp' AND verified_at IS NOT NULL`, o.ID).Scan(&proofs))
	if proofs != 1 {
		t.Fatalf("proofs = %d", proofs)
	}

	// List filters.
	other := mk("PK-T-B"+suffix, "Other")
	must(repo.Create(ctx, other, nil))
	list, total, err := repo.List(ctx, order.ListFilter{Statuses: []order.Status{order.StatusDelivered}, Search: "zed" + suffix})
	must(err)
	if total != 1 || len(list) != 1 || list[0].ID != o.ID {
		t.Fatalf("status+search: total=%d len=%d", total, len(list))
	}
	list, total, err = repo.List(ctx, order.ListFilter{Statuses: []order.Status{order.StatusBooked}, RiderID: "", Search: other.TrackingID, Limit: 5})
	must(err)
	if total != 1 || list[0].ID != other.ID {
		t.Fatalf("booked search: total=%d", total)
	}
	list, _, err = repo.List(ctx, order.ListFilter{RiderID: riderID})
	must(err)
	if len(list) != 1 || list[0].ID != o.ID {
		t.Fatalf("rider filter: %d", len(list))
	}

	// Timeline from EventsRepo with from/to filled.
	er := NewEventsRepo(pool)
	must(er.InsertEvent(ctx, events.Event{Type: events.OrderStatusChanged, OrderID: o.ID, TS: time.Now().UTC(),
		Payload: events.StatusChangedPayload{OrderID: o.ID, From: "booked", To: "assigned"}}))
	tl, err := repo.Timeline(ctx, o.ID)
	must(err)
	if len(tl) != 1 || tl[0].FromStatus != "booked" || tl[0].ToStatus != "assigned" || tl[0].Type != "order.status_changed" {
		t.Fatalf("timeline %+v", tl)
	}
	if m, ok := tl[0].Payload.(map[string]any); !ok || m["to"] != "assigned" {
		t.Fatalf("payload %+v", tl[0].Payload)
	}
}

package store

import (
	"context"
	"math"
	"os"
	"testing"
	"time"
)

// Seeds orders and status events on a day far in the past (4 Mar 2001, PKT)
// so other data in the test database cannot change the totals.
func TestDailyReportIntegration(t *testing.T) {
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

	pkt := time.FixedZone("PKT", 5*3600)
	day := time.Date(2001, 3, 4, 0, 0, 0, 0, pkt)
	at := func(h, m int) time.Time { return day.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute) }

	var cust, riderA, riderB string
	mkUser := func(name, role string) string {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO users (name, email, password_hash, role)
			VALUES ($1, 'rep-' || gen_random_uuid() || '@x.pk', 'h', $2) RETURNING id::text`, name, role).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	cust = mkUser("Cust", "customer")
	riderA, riderB = mkUser("Rep A", "rider"), mkUser("Rep B", "rider")
	for _, id := range []string{riderA, riderB} {
		if _, err := pool.Exec(ctx, `INSERT INTO riders (user_id, vehicle) VALUES ($1, 'bike')`, id); err != nil {
			t.Fatal(err)
		}
	}
	var orderIDs []string
	defer func() {
		for _, id := range orderIDs {
			pool.Exec(ctx, `DELETE FROM orders WHERE id = $1::uuid`, id)
		}
		pool.Exec(ctx, `DELETE FROM riders WHERE user_id = ANY($1::uuid[])`, []string{riderA, riderB})
		pool.Exec(ctx, `DELETE FROM users WHERE id = ANY($1::uuid[])`, []string{cust, riderA, riderB})
	}()

	type ev struct {
		to  string
		at  time.Time
		why string
	}
	mkOrder := func(rider *string, pay string, price int, zone string, created time.Time, evs ...ev) {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO orders (tracking_id, customer_id, sender_name, sender_phone,
			recipient_name, recipient_phone, pickup_address, drop_address, weight_kg, length_cm, width_cm, height_cm,
			service_type, payment_type, price_pkr, zone, rider_id, created_at)
			VALUES ('PK-RP-' || gen_random_uuid(), $1,'s','1','r','2','a','b',1,1,1,1,'standard',$2,$3,$4,$5,$6)
			RETURNING id::text`, cust, pay, price, zone, rider, created).Scan(&id); err != nil {
			t.Fatal(err)
		}
		orderIDs = append(orderIDs, id)
		for _, e := range evs {
			payload := `{}`
			if e.why != "" {
				payload = `{"reason":"` + e.why + `"}`
			}
			if _, err := pool.Exec(ctx, `INSERT INTO order_events (order_id, type, to_status, payload, created_at)
				VALUES ($1, 'order.status_changed', $2, $3::jsonb, $4)`, id, e.to, payload, e.at); err != nil {
				t.Fatal(err)
			}
		}
	}
	a, b := &riderA, &riderB
	mkOrder(a, "cod", 500, "F-7", at(9, 0), ev{"picked_up", at(10, 0), ""}, ev{"delivered", at(10, 30), ""})
	mkOrder(a, "cod", 300, "F-7", at(9, 5), ev{"picked_up", at(11, 0), ""}, ev{"delivered", at(11, 20), ""})
	// created the day before, delivered today; also failed yesterday (outside the window)
	mkOrder(a, "cod", 100, "F-7", at(-5, 0), ev{"picked_up", at(8, 0), ""}, ev{"delivered", at(8, 15), ""})
	mkOrder(b, "prepaid", 200, "G-9", at(9, 10), ev{"failed", at(-1, -1), "Old"}, ev{"picked_up", at(12, 0), ""}, ev{"delivered", at(12, 40), ""})
	mkOrder(b, "cod", 400, "G-9", at(9, 20), ev{"failed", at(14, 0), "Customer unavailable"})
	mkOrder(b, "cod", 400, "F-7", at(9, 30), ev{"failed", at(15, 0), ""})
	mkOrder(b, "cod", 400, "G-9", at(9, 40), ev{"failed", at(15, 30), "Customer unavailable"})
	mkOrder(nil, "cod", 100, "", at(9, 50), ev{"cancelled", at(16, 0), ""})
	mkOrder(b, "cod", 100, "G-9", at(10, 0), ev{"returned_to_sender", at(17, 0), ""})

	rep, err := NewReportsRepo(pool).DailyReport(ctx, day, day.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	tt := rep.Totals
	if tt.Booked != 8 || tt.Delivered != 4 || tt.Failed != 3 || tt.Cancelled != 1 || tt.Returned != 1 || tt.CodCollectedPKR != 900 {
		t.Fatalf("totals = %+v", tt)
	}
	if tt.AvgDeliveryMinutes == nil || math.Abs(*tt.AvgDeliveryMinutes-26.25) > 0.01 {
		t.Fatalf("avg = %v", tt.AvgDeliveryMinutes)
	}

	var ra, rb *struct{ d, f, cod int }
	var avgA *float64
	order := []string{}
	for _, x := range rep.PerRider {
		switch x.RiderID {
		case riderA:
			ra = &struct{ d, f, cod int }{x.Delivered, x.Failed, x.CodCollectedPKR}
			avgA = x.AvgDeliveryMinutes
			order = append(order, "A")
		case riderB:
			rb = &struct{ d, f, cod int }{x.Delivered, x.Failed, x.CodCollectedPKR}
			order = append(order, "B")
		}
	}
	if ra == nil || rb == nil || *ra != (struct{ d, f, cod int }{3, 0, 900}) || *rb != (struct{ d, f, cod int }{1, 3, 0}) {
		t.Fatalf("per rider A=%v B=%v", ra, rb)
	}
	if avgA == nil || math.Abs(*avgA-(30+20+15)/3.0) > 0.01 {
		t.Fatalf("avg A = %v", avgA)
	}
	if len(order) != 2 || order[0] != "A" {
		t.Fatalf("rider order = %v (want delivered desc)", order)
	}

	reasons := map[string]int{}
	for _, f := range rep.FailureReasons {
		reasons[f.Reason] = f.Count
	}
	if len(reasons) != 2 || reasons["Customer unavailable"] != 2 || reasons["No reason given"] != 1 {
		t.Fatalf("reasons = %+v", rep.FailureReasons)
	}
	if rep.FailureReasons[0].Reason != "Customer unavailable" {
		t.Fatalf("reasons not sorted by count: %+v", rep.FailureReasons)
	}

	if len(rep.ByHour) != 24 || rep.ByHour[8] != 1 || rep.ByHour[10] != 1 || rep.ByHour[11] != 1 || rep.ByHour[12] != 1 {
		t.Fatalf("byHour = %v", rep.ByHour)
	}
	sum := 0
	for _, n := range rep.ByHour {
		sum += n
	}
	if sum != 4 {
		t.Fatalf("byHour sum = %d", sum)
	}

	areas := map[string][2]int{}
	for _, x := range rep.ByArea {
		areas[x.Area] = [2]int{x.Delivered, x.Failed}
	}
	if areas["F-7"] != [2]int{3, 1} || areas["G-9"] != [2]int{1, 2} || len(areas) != 2 {
		t.Fatalf("areas = %+v", rep.ByArea)
	}

	// an empty day still returns 24 buckets and zeroed totals for these riders
	empty, err := NewReportsRepo(pool).DailyReport(ctx, day.AddDate(0, 0, -30), day.AddDate(0, 0, -29))
	if err != nil {
		t.Fatal(err)
	}
	if empty.Totals.Delivered != 0 || len(empty.ByHour) != 24 || empty.Totals.AvgDeliveryMinutes != nil {
		t.Fatalf("empty day = %+v", empty.Totals)
	}
	found := false
	for _, x := range empty.PerRider {
		found = found || (x.RiderID == riderA && x.Delivered == 0)
	}
	if !found {
		t.Fatal("active rider with no activity missing from perRider")
	}
}

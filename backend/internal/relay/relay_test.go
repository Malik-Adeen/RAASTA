package relay

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"raasta/internal/events"
	"raasta/internal/store"
)

func TestEncodeDecodeRoundTrip(t *testing.T) {
	ts := time.Date(2026, 12, 12, 7, 0, 0, 0, time.UTC)
	cases := []events.Event{
		{Type: events.OrderAssigned, OrderID: "o1", TS: ts, Payload: events.AssignedPayload{OrderID: "o1", RiderID: "r1", Strategy: "zone"}},
		{Type: events.NotificationCreated, OrderID: "o1", TS: ts, Payload: events.NotificationPayload{ID: "n1", UserID: "u1", OrderID: "o1", Text: "hi"}},
		{Type: events.RiderLocation, OrderID: "o1", TS: ts, Payload: map[string]any{"riderId": "r1", "lat": 33.7, "lng": 73.0}},
	}
	for _, in := range cases {
		b, err := encode("A", in)
		if err != nil {
			t.Fatalf("%s: encode: %v", in.Type, err)
		}
		out, origin, err := decode(b)
		if err != nil {
			t.Fatalf("%s: decode: %v", in.Type, err)
		}
		if origin != "A" || out.Type != in.Type || out.OrderID != in.OrderID || !out.TS.Equal(in.TS) {
			t.Fatalf("%s: got %+v origin %q", in.Type, out, origin)
		}
		// The hub type-asserts these two payloads for routing.
		switch in.Type {
		case events.OrderAssigned:
			if p, ok := out.Payload.(events.AssignedPayload); !ok || p.RiderID != "r1" {
				t.Fatalf("assigned payload: %#v", out.Payload)
			}
		case events.NotificationCreated:
			if p, ok := out.Payload.(events.NotificationPayload); !ok || p.UserID != "u1" {
				t.Fatalf("notification payload: %#v", out.Payload)
			}
		default:
			want, _ := json.Marshal(in.Payload)
			got, _ := json.Marshal(out.Payload)
			if string(got) != string(want) {
				t.Fatalf("payload: got %s want %s", got, want)
			}
		}
	}
}

func TestEncodeRejectsOversize(t *testing.T) {
	_, err := encode("A", events.Event{Type: events.RiderLocation, Payload: strings.Repeat("x", 9000)})
	if err == nil {
		t.Fatal("want error for a payload over the NOTIFY limit")
	}
}

type sink struct {
	mu  sync.Mutex
	got []events.Event
}

func (s *sink) Handle(e events.Event) { s.mu.Lock(); s.got = append(s.got, e); s.mu.Unlock() }
func (s *sink) list() []events.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]events.Event(nil), s.got...)
}

// Two relays on one database stand in for two API replicas.
func TestRelayBetweenReplicas(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pool, err := store.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	hubA, hubB := &sink{}, &sink{}
	a, b := New(pool, hubA), New(pool, hubB)
	go a.Run(ctx)
	go b.Run(ctx)
	time.Sleep(300 * time.Millisecond) // let both LISTEN

	a.Handle(events.Event{Type: events.RiderLocation, OrderID: "o1", TS: time.Now().UTC(), Payload: map[string]any{"lat": 1.0}})

	deadline := time.Now().Add(3 * time.Second)
	for len(hubB.list()) == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if got := hubB.list(); len(got) != 1 || got[0].Type != events.RiderLocation || got[0].OrderID != "o1" {
		t.Fatalf("replica B got %+v", got)
	}
	time.Sleep(200 * time.Millisecond)
	if got := hubA.list(); len(got) != 0 {
		t.Fatalf("replica A must skip its own event, got %+v", got)
	}
}

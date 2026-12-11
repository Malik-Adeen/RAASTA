package order

import (
	"errors"
	"testing"
)

var allStatuses = []Status{
	StatusBooked, StatusAtHub, StatusAssigned, StatusPickedUp, StatusInTransit,
	StatusOutForDelivery, StatusDelivered, StatusFailed, StatusRescheduled,
	StatusReturnedToSender, StatusCancelled,
}

type action struct {
	name string
	do   func(s OrderState, o *Order) (OrderState, error)
}

var actions = []action{
	{"ReceiveAtHub", func(s OrderState, o *Order) (OrderState, error) { return s.ReceiveAtHub(o) }},
	{"Assign", func(s OrderState, o *Order) (OrderState, error) { return s.Assign(o, "rider-1") }},
	{"PickUp", func(s OrderState, o *Order) (OrderState, error) { return s.PickUp(o) }},
	{"Depart", func(s OrderState, o *Order) (OrderState, error) { return s.Depart(o) }},
	{"OutForDelivery", func(s OrderState, o *Order) (OrderState, error) { return s.OutForDelivery(o) }},
	{"Deliver", func(s OrderState, o *Order) (OrderState, error) { return s.Deliver(o, "1234") }},
	{"Fail", func(s OrderState, o *Order) (OrderState, error) { return s.Fail(o, "nobody home") }},
	{"Reschedule", func(s OrderState, o *Order) (OrderState, error) { return s.Reschedule(o) }},
	{"Return", func(s OrderState, o *Order) (OrderState, error) { return s.Return(o) }},
	{"Cancel", func(s OrderState, o *Order) (OrderState, error) { return s.Cancel(o) }},
}

// allowed[from][action] = next status
var allowed = map[Status]map[string]Status{
	StatusBooked:         {"ReceiveAtHub": StatusAtHub, "Assign": StatusAssigned, "Cancel": StatusCancelled},
	StatusAtHub:          {"Assign": StatusAssigned, "Cancel": StatusCancelled},
	StatusRescheduled:    {"Assign": StatusAssigned, "Cancel": StatusCancelled},
	StatusAssigned:       {"Assign": StatusAssigned, "PickUp": StatusPickedUp, "Cancel": StatusCancelled},
	StatusPickedUp:       {"Depart": StatusInTransit},
	StatusInTransit:      {"OutForDelivery": StatusOutForDelivery},
	StatusOutForDelivery: {"Deliver": StatusDelivered, "Fail": StatusFailed},
	StatusFailed:         {"Reschedule": StatusRescheduled, "Return": StatusReturnedToSender},
}

func TestTransitionMatrix(t *testing.T) {
	for _, from := range allStatuses {
		for _, a := range actions {
			t.Run(string(from)+"/"+a.name, func(t *testing.T) {
				s, err := StateFor(from)
				if err != nil {
					t.Fatal(err)
				}
				o := NewOrder()
				o.SetState(s)
				o.SetDeliveryOTP("1234")
				next, err := a.do(s, o)
				want, ok := allowed[from][a.name]
				if !ok {
					if !errors.Is(err, ErrIllegalTransition) || next != nil {
						t.Fatalf("want ErrIllegalTransition, got %v, %v", next, err)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if next.Status() != want {
					t.Fatalf("next = %s, want %s", next.Status(), want)
				}
				if o.Status() != from {
					t.Fatalf("state mutated o.state")
				}
			})
		}
	}
}

func TestDeliverOTP(t *testing.T) {
	o := NewOrder()
	o.SetState(OutForDeliveryState{})
	o.SetDeliveryOTP("4321")
	for _, otp := range []string{"", "0000", "43210"} {
		if _, err := o.State().Deliver(o, otp); !errors.Is(err, ErrInvalidOTP) {
			t.Fatalf("otp %q: err = %v", otp, err)
		}
	}
	next, err := o.State().Deliver(o, "4321")
	if err != nil || next.Status() != StatusDelivered {
		t.Fatalf("got %v, %v", next, err)
	}
	// An order with no OTP set cannot be delivered with an empty OTP.
	o2 := NewOrder()
	o2.SetState(OutForDeliveryState{})
	if _, err := o2.State().Deliver(o2, ""); !errors.Is(err, ErrInvalidOTP) {
		t.Fatalf("err = %v", err)
	}
}

func TestFailRequiresReason(t *testing.T) {
	o := NewOrder()
	o.SetState(OutForDeliveryState{})
	for _, r := range []string{"", "   "} {
		if _, err := o.State().Fail(o, r); !errors.Is(err, ErrReasonRequired) {
			t.Fatalf("reason %q: err = %v", r, err)
		}
	}
}

func TestAssignRequiresRider(t *testing.T) {
	for _, st := range []Status{StatusBooked, StatusAtHub, StatusAssigned, StatusRescheduled} {
		s, _ := StateFor(st)
		o := NewOrder()
		if _, err := s.Assign(o, ""); !errors.Is(err, ErrRiderRequired) {
			t.Fatalf("%s: err = %v", st, err)
		}
		if o.RiderID != nil {
			t.Fatalf("%s: rider set on error", st)
		}
	}
}

func TestAssignSetsRider(t *testing.T) {
	o := NewOrder()
	if _, err := o.State().Assign(o, "r1"); err != nil {
		t.Fatal(err)
	}
	if o.RiderID == nil || *o.RiderID != "r1" {
		t.Fatalf("RiderID = %v", o.RiderID)
	}
}

func TestStateForRoundTrip(t *testing.T) {
	for _, st := range allStatuses {
		s, err := StateFor(st)
		if err != nil || s.Status() != st {
			t.Fatalf("%s: %v, %v", st, s, err)
		}
	}
	if s, err := StateFor("teleported"); err == nil || s != nil {
		t.Fatalf("unknown status accepted: %v", s)
	}
}

func apply(t *testing.T, o *Order, next OrderState, err error, want Status) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	o.SetState(next)
	if o.Status() != want {
		t.Fatalf("status = %s, want %s", o.Status(), want)
	}
}

func TestHappyPath(t *testing.T) {
	o := NewOrder()
	o.SetDeliveryOTP("9999")
	if o.Status() != StatusBooked {
		t.Fatal("new order not booked")
	}
	n, err := o.State().ReceiveAtHub(o)
	apply(t, o, n, err, StatusAtHub)
	n, err = o.State().Assign(o, "r1")
	apply(t, o, n, err, StatusAssigned)
	n, err = o.State().PickUp(o)
	apply(t, o, n, err, StatusPickedUp)
	n, err = o.State().Depart(o)
	apply(t, o, n, err, StatusInTransit)
	n, err = o.State().OutForDelivery(o)
	apply(t, o, n, err, StatusOutForDelivery)
	n, err = o.State().Deliver(o, "9999")
	apply(t, o, n, err, StatusDelivered)
}

func TestFailurePath(t *testing.T) {
	o := NewOrder()
	o.SetState(OutForDeliveryState{})
	n, err := o.State().Fail(o, "refused")
	apply(t, o, n, err, StatusFailed)
	n, err = o.State().Reschedule(o)
	apply(t, o, n, err, StatusRescheduled)
	n, err = o.State().Assign(o, "r2")
	apply(t, o, n, err, StatusAssigned)
}

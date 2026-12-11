// This file is the GoF State pattern for the parcel lifecycle; see
// docs/uml/state-parcel.puml. Order is the Context, each status is a
// concrete state. States return the next state; the caller applies it with
// Order.SetState.
package order

import (
	"errors"
	"fmt"
	"strings"
)

var ErrIllegalTransition = errors.New("illegal transition")
var ErrInvalidOTP = errors.New("invalid delivery OTP")
var ErrReasonRequired = errors.New("reason required")
var ErrRiderRequired = errors.New("rider id required")

type OrderState interface {
	Status() Status
	ReceiveAtHub(o *Order) (OrderState, error)
	Assign(o *Order, riderID string) (OrderState, error)
	PickUp(o *Order) (OrderState, error)
	Depart(o *Order) (OrderState, error)
	OutForDelivery(o *Order) (OrderState, error)
	Deliver(o *Order, otp string) (OrderState, error)
	Fail(o *Order, reason string) (OrderState, error)
	Reschedule(o *Order) (OrderState, error)
	Return(o *Order) (OrderState, error)
	Cancel(o *Order) (OrderState, error)
}

// baseState rejects every action; concrete states override what they allow.
type baseState struct{}

func (baseState) ReceiveAtHub(*Order) (OrderState, error)   { return nil, ErrIllegalTransition }
func (baseState) Assign(*Order, string) (OrderState, error) { return nil, ErrIllegalTransition }
func (baseState) PickUp(*Order) (OrderState, error)         { return nil, ErrIllegalTransition }
func (baseState) Depart(*Order) (OrderState, error)         { return nil, ErrIllegalTransition }
func (baseState) OutForDelivery(*Order) (OrderState, error) { return nil, ErrIllegalTransition }
func (baseState) Deliver(*Order, string) (OrderState, error) {
	return nil, ErrIllegalTransition
}
func (baseState) Fail(*Order, string) (OrderState, error) { return nil, ErrIllegalTransition }
func (baseState) Reschedule(*Order) (OrderState, error)   { return nil, ErrIllegalTransition }
func (baseState) Return(*Order) (OrderState, error)       { return nil, ErrIllegalTransition }
func (baseState) Cancel(*Order) (OrderState, error)       { return nil, ErrIllegalTransition }

func assignRider(o *Order, riderID string) (OrderState, error) {
	if strings.TrimSpace(riderID) == "" {
		return nil, ErrRiderRequired
	}
	id := riderID
	o.RiderID = &id
	return AssignedState{}, nil
}

type BookedState struct{ baseState }
type AtHubState struct{ baseState }
type AssignedState struct{ baseState }
type PickedUpState struct{ baseState }
type InTransitState struct{ baseState }
type OutForDeliveryState struct{ baseState }
type DeliveredState struct{ baseState }
type FailedState struct{ baseState }
type RescheduledState struct{ baseState }
type ReturnedToSenderState struct{ baseState }
type CancelledState struct{ baseState }

func (BookedState) Status() Status           { return StatusBooked }
func (AtHubState) Status() Status            { return StatusAtHub }
func (AssignedState) Status() Status         { return StatusAssigned }
func (PickedUpState) Status() Status         { return StatusPickedUp }
func (InTransitState) Status() Status        { return StatusInTransit }
func (OutForDeliveryState) Status() Status   { return StatusOutForDelivery }
func (DeliveredState) Status() Status        { return StatusDelivered }
func (FailedState) Status() Status           { return StatusFailed }
func (RescheduledState) Status() Status      { return StatusRescheduled }
func (ReturnedToSenderState) Status() Status { return StatusReturnedToSender }
func (CancelledState) Status() Status        { return StatusCancelled }

func (BookedState) ReceiveAtHub(*Order) (OrderState, error) { return AtHubState{}, nil }
func (BookedState) Assign(o *Order, riderID string) (OrderState, error) {
	return assignRider(o, riderID)
}
func (BookedState) Cancel(*Order) (OrderState, error) { return CancelledState{}, nil }

func (AtHubState) Assign(o *Order, riderID string) (OrderState, error) {
	return assignRider(o, riderID)
}
func (AtHubState) Cancel(*Order) (OrderState, error) { return CancelledState{}, nil }

func (AssignedState) Assign(o *Order, riderID string) (OrderState, error) {
	return assignRider(o, riderID)
}
func (AssignedState) PickUp(*Order) (OrderState, error) { return PickedUpState{}, nil }

// Cancel before pickup: the parcel never left the sender. The rider's load
// drops automatically because load is derived from active orders.
func (AssignedState) Cancel(*Order) (OrderState, error) { return CancelledState{}, nil }

func (PickedUpState) Depart(*Order) (OrderState, error) { return InTransitState{}, nil }

func (InTransitState) OutForDelivery(*Order) (OrderState, error) {
	return OutForDeliveryState{}, nil
}

func (OutForDeliveryState) Deliver(o *Order, otp string) (OrderState, error) {
	if !o.CheckOTP(otp) {
		return nil, ErrInvalidOTP
	}
	return DeliveredState{}, nil
}
func (OutForDeliveryState) Fail(_ *Order, reason string) (OrderState, error) {
	if strings.TrimSpace(reason) == "" {
		return nil, ErrReasonRequired
	}
	return FailedState{}, nil
}

func (FailedState) Reschedule(*Order) (OrderState, error) { return RescheduledState{}, nil }
func (FailedState) Return(*Order) (OrderState, error)     { return ReturnedToSenderState{}, nil }

func (RescheduledState) Assign(o *Order, riderID string) (OrderState, error) {
	return assignRider(o, riderID)
}
func (RescheduledState) Cancel(*Order) (OrderState, error) { return CancelledState{}, nil }

// StateFor rebuilds a state from a persisted Status value.
func StateFor(s Status) (OrderState, error) {
	switch s {
	case StatusBooked:
		return BookedState{}, nil
	case StatusAtHub:
		return AtHubState{}, nil
	case StatusAssigned:
		return AssignedState{}, nil
	case StatusPickedUp:
		return PickedUpState{}, nil
	case StatusInTransit:
		return InTransitState{}, nil
	case StatusOutForDelivery:
		return OutForDeliveryState{}, nil
	case StatusDelivered:
		return DeliveredState{}, nil
	case StatusFailed:
		return FailedState{}, nil
	case StatusRescheduled:
		return RescheduledState{}, nil
	case StatusReturnedToSender:
		return ReturnedToSenderState{}, nil
	case StatusCancelled:
		return CancelledState{}, nil
	}
	return nil, fmt.Errorf("unknown status %q", s)
}

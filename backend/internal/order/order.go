package order

import (
	"crypto/subtle"
	"time"
)

type ServiceType string

const (
	ServiceStandard ServiceType = "standard"
	ServiceSameDay  ServiceType = "same_day"
	ServiceFragile  ServiceType = "fragile"
)

type PaymentType string

const (
	PaymentCOD     PaymentType = "cod"
	PaymentPrepaid PaymentType = "prepaid"
)

type Contact struct {
	Name, Phone string
}

type Location struct {
	Address  string
	Lat, Lng float64
}

type ParcelSpec struct {
	WeightKg float64 `json:"weightKg"`
	LengthCm float64 `json:"lengthCm"`
	WidthCm  float64 `json:"widthCm"`
	HeightCm float64 `json:"heightCm"`
}

// VolumetricKg returns the volumetric weight, L*W*H/5000.
func (p ParcelSpec) VolumetricKg() float64 {
	return p.LengthCm * p.WidthCm * p.HeightCm / 5000
}

// Order is the Context of the State pattern.
type Order struct {
	ID, TrackingID, CustomerID string
	Sender, Recipient          Contact
	Pickup, Drop               Location
	Parcel                     ParcelSpec
	ServiceType                ServiceType
	PaymentType                PaymentType
	PricePKR                   int
	Zone                       string
	HubID, RiderID             *string
	EtaAt                      *time.Time
	CreatedAt, UpdatedAt       time.Time
	deliveryOTP                string
	state                      OrderState
}

// NewOrder returns an order in BookedState.
func NewOrder() *Order {
	return &Order{state: BookedState{}}
}

func (o *Order) Status() Status { return o.state.Status() }

func (o *Order) SetState(s OrderState) { o.state = s }

func (o *Order) State() OrderState { return o.state }

func (o *Order) SetDeliveryOTP(otp string) { o.deliveryOTP = otp }

// DeliveryOTP returns the OTP for persistence and for the booking response
// (shown to the customer only). Never put it in events or public views.
func (o *Order) DeliveryOTP() string { return o.deliveryOTP }

// CheckOTP compares otp to the delivery OTP in constant time. An empty otp
// never matches.
func (o *Order) CheckOTP(otp string) bool {
	if otp == "" || o.deliveryOTP == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(otp), []byte(o.deliveryOTP)) == 1
}

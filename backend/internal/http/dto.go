package http

import (
	"time"

	"raasta/internal/auth"
	"raasta/internal/geo"
	"raasta/internal/order"
)

// ---- requests ----

type registerReq struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type locationDTO struct {
	Address string  `json:"address"`
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
}

func (l locationDTO) toOrder() order.Location {
	return order.Location{Address: l.Address, Lat: l.Lat, Lng: l.Lng}
}

type contactDTO struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type quoteReq struct {
	Pickup      locationDTO       `json:"pickup"`
	Drop        locationDTO       `json:"drop"`
	Parcel      order.ParcelSpec  `json:"parcel"`
	ServiceType order.ServiceType `json:"serviceType"`
}

type bookReq struct {
	Sender      contactDTO        `json:"sender"`
	Recipient   contactDTO        `json:"recipient"`
	Pickup      locationDTO       `json:"pickup"`
	Drop        locationDTO       `json:"drop"`
	Parcel      order.ParcelSpec  `json:"parcel"`
	ServiceType order.ServiceType `json:"serviceType"`
	PaymentType order.PaymentType `json:"paymentType"`
}

type assignReq struct {
	RiderID string `json:"riderId"`
}

type autoAssignReq struct {
	Strategy string `json:"strategy"`
}

type transitionReq struct {
	Action order.Action `json:"action"`
	Reason string       `json:"reason"`
	OTP    string       `json:"otp"`
	HubID  string       `json:"hubId"`
}

type createRiderReq struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Vehicle  string `json:"vehicle"`
	Zone     string `json:"zone"`
	// Areas is optional; the home zone is always added (default [zone]).
	Areas []string `json:"areas"`
}

type putAreasReq struct {
	Areas []string `json:"areas"`
}

type patchRiderReq struct {
	Active *bool `json:"active"`
}

type locationReq struct {
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
	OrderID string  `json:"orderId"`
}

// ---- responses ----

type authResp struct {
	User  auth.User `json:"user"`
	Token string    `json:"token"`
}

type quoteResp struct {
	PricePKR    int               `json:"pricePkr"`
	DistanceKm  float64           `json:"distanceKm"`
	ServiceType order.ServiceType `json:"serviceType"`
}

// bookResp is the only response that carries the delivery OTP.
type bookResp struct {
	OrderID     string       `json:"orderId"`
	TrackingID  string       `json:"trackingId"`
	PricePKR    int          `json:"pricePkr"`
	DistanceKm  *float64     `json:"distanceKm,omitempty"`
	Status      order.Status `json:"status"`
	DeliveryOTP string       `json:"deliveryOtp"`
}

type orderDTO struct {
	ID          string            `json:"id"`
	TrackingID  string            `json:"trackingId"`
	CustomerID  string            `json:"customerId"`
	Sender      contactDTO        `json:"sender"`
	Recipient   contactDTO        `json:"recipient"`
	Pickup      locationDTO       `json:"pickup"`
	Drop        locationDTO       `json:"drop"`
	Parcel      order.ParcelSpec  `json:"parcel"`
	ServiceType order.ServiceType `json:"serviceType"`
	PaymentType order.PaymentType `json:"paymentType"`
	PricePKR    int               `json:"pricePkr"`
	Zone        string            `json:"zone"`
	HubID       *string           `json:"hubId"`
	RiderID     *string           `json:"riderId"`
	Status      order.Status      `json:"status"`
	EtaAt       *time.Time        `json:"etaAt"`
	CreatedAt   time.Time         `json:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
	Photos      []order.PhotoView `json:"photos"` // always an array
}

// toOrderDTO never includes the delivery OTP.
func toOrderDTO(o *order.Order) orderDTO {
	return orderDTO{
		ID: o.ID, TrackingID: o.TrackingID, CustomerID: o.CustomerID,
		Sender:      contactDTO{o.Sender.Name, o.Sender.Phone},
		Recipient:   contactDTO{o.Recipient.Name, o.Recipient.Phone},
		Pickup:      locationDTO{o.Pickup.Address, o.Pickup.Lat, o.Pickup.Lng},
		Drop:        locationDTO{o.Drop.Address, o.Drop.Lat, o.Drop.Lng},
		Parcel:      o.Parcel,
		ServiceType: o.ServiceType, PaymentType: o.PaymentType,
		PricePKR: o.PricePKR, Zone: o.Zone, HubID: o.HubID, RiderID: o.RiderID,
		Status: o.Status(), EtaAt: o.EtaAt, CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt,
		Photos: []order.PhotoView{},
	}
}

type orderDetailDTO struct {
	orderDTO
	Timeline []order.TimelineEntry `json:"timeline"`
	Route    []geo.Point           `json:"route"`
	// DeliveryOTP is filled only for the customer who owns the order, so a
	// lost booking screen does not make the parcel undeliverable.
	DeliveryOTP string `json:"deliveryOtp,omitempty"`
}

type listResp struct {
	Items  []orderDTO `json:"items"`
	Total  int        `json:"total"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
}

type assignResp struct {
	OrderID  string       `json:"orderId"`
	RiderID  string       `json:"riderId"`
	Strategy string       `json:"strategy"`
	Status   order.Status `json:"status"`
}

type photoResp struct {
	Stage   order.PhotoStage `json:"stage"`
	TakenAt time.Time        `json:"takenAt"`
	URL     string           `json:"url"`
}

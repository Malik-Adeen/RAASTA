package pricing

import (
	"context"
	"fmt"
	"math"

	"raasta/internal/geo"
	"raasta/internal/order"
)

// ErrUnknownServiceType is returned for a service type with no creator.
var ErrUnknownServiceType = fmt.Errorf("%w: unknown service type", order.ErrValidation)

const (
	maxWeightKg = 50.0
	maxDimCm    = 200.0
)

// PricingService is the Client: it picks a creator per service type and never
// switches on the type to build prices.
type PricingService struct {
	creators map[order.ServiceType]PricingFactory
	geo      geo.Provider
}

var _ order.Quoter = (*PricingService)(nil)

func NewPricingService(cfg PricingConfig, g geo.Provider) *PricingService {
	return &PricingService{
		geo: g,
		creators: map[order.ServiceType]PricingFactory{
			order.ServiceStandard: NewStandardPricingFactory(cfg),
			order.ServiceSameDay:  NewSameDayPricingFactory(cfg),
			order.ServiceFragile:  NewFragilePricingFactory(cfg),
		},
	}
}

func (s *PricingService) Quote(_ context.Context, r order.QuoteRequest) (order.Quote, error) {
	if err := validateParcel(r.Parcel); err != nil {
		return order.Quote{}, err
	}
	f, ok := s.creators[r.ServiceType]
	if !ok {
		return order.Quote{}, ErrUnknownServiceType
	}
	km := s.geo.Distance(
		geo.Point{Lat: r.Pickup.Lat, Lng: r.Pickup.Lng},
		geo.Point{Lat: r.Drop.Lat, Lng: r.Drop.Lng},
	)
	return order.Quote{
		PricePKR:   f.Price(r.Parcel, km),
		DistanceKm: math.Round(km*10) / 10,
	}, nil
}

func validateParcel(p order.ParcelSpec) error {
	if p.WeightKg <= 0 || p.WeightKg > maxWeightKg {
		return fmt.Errorf("%w: weight must be > 0 and <= %.0f kg", order.ErrValidation, maxWeightKg)
	}
	for _, d := range []float64{p.LengthCm, p.WidthCm, p.HeightCm} {
		if d <= 0 || d > maxDimCm {
			return fmt.Errorf("%w: each dimension must be > 0 and <= %.0f cm", order.ErrValidation, maxDimCm)
		}
	}
	return nil
}

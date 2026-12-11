package pricing

import (
	"math"

	"raasta/internal/order"
)

// PricingConfig holds tariff numbers (PKR).
type PricingConfig struct {
	BaseFee, PerKg, PerKm               float64
	SameDayMultiplier                   float64
	FragileMultiplier, FragileSurcharge float64
	MinFee                              float64
}

func DefaultConfig() PricingConfig {
	return PricingConfig{
		BaseFee: 150, PerKg: 40, PerKm: 12,
		SameDayMultiplier: 1.6,
		FragileMultiplier: 1.3, FragileSurcharge: 100,
		MinFee: 200,
	}
}

// PriceCalculator is the Product of the Factory Method.
type PriceCalculator interface {
	Quote(spec order.ParcelSpec, distanceKm float64) float64
}

// StandardCalculator is a ConcreteProduct.
type StandardCalculator struct{ cfg PricingConfig }

func (c StandardCalculator) Quote(spec order.ParcelSpec, km float64) float64 {
	w := math.Max(spec.WeightKg, spec.VolumetricKg())
	return math.Max(c.cfg.MinFee, c.cfg.BaseFee+c.cfg.PerKg*w+c.cfg.PerKm*km)
}

// SameDayCalculator is a ConcreteProduct: standard x multiplier.
type SameDayCalculator struct{ cfg PricingConfig }

func (c SameDayCalculator) Quote(spec order.ParcelSpec, km float64) float64 {
	return StandardCalculator(c).Quote(spec, km) * c.cfg.SameDayMultiplier
}

// FragileCalculator is a ConcreteProduct: standard x multiplier + surcharge.
type FragileCalculator struct{ cfg PricingConfig }

func (c FragileCalculator) Quote(spec order.ParcelSpec, km float64) float64 {
	return StandardCalculator(c).Quote(spec, km)*c.cfg.FragileMultiplier + c.cfg.FragileSurcharge
}

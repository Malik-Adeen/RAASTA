// Package pricing is the Factory Method pattern (GoF): PricingFactory is the
// Creator; each concrete creator decides WHICH PriceCalculator to create and
// the shared Price() template method uses it. This is deliberately not a
// switch-based Simple Factory.
package pricing

import (
	"math"

	"raasta/internal/order"
)

// PricingFactory is the Creator.
type PricingFactory interface {
	CreateCalculator() PriceCalculator // the factory method
	Price(spec order.ParcelSpec, distanceKm float64) int
}

// basePricingFactory holds the behaviour common to all creators. Go has no
// virtual dispatch through embedding, so self points back at the concrete
// creator so Price() can call its overridden CreateCalculator().
type basePricingFactory struct {
	cfg  PricingConfig
	self interface{ CreateCalculator() PriceCalculator }
}

// Price is implemented once for every service type.
func (b *basePricingFactory) Price(spec order.ParcelSpec, km float64) int {
	return int(math.Round(b.self.CreateCalculator().Quote(spec, km)))
}

// StandardPricingFactory is a ConcreteCreator.
type StandardPricingFactory struct{ basePricingFactory }

func NewStandardPricingFactory(cfg PricingConfig) *StandardPricingFactory {
	f := &StandardPricingFactory{}
	f.cfg, f.self = cfg, f
	return f
}

func (f *StandardPricingFactory) CreateCalculator() PriceCalculator {
	return StandardCalculator{cfg: f.cfg}
}

// SameDayPricingFactory is a ConcreteCreator.
type SameDayPricingFactory struct{ basePricingFactory }

func NewSameDayPricingFactory(cfg PricingConfig) *SameDayPricingFactory {
	f := &SameDayPricingFactory{}
	f.cfg, f.self = cfg, f
	return f
}

func (f *SameDayPricingFactory) CreateCalculator() PriceCalculator {
	return SameDayCalculator{cfg: f.cfg}
}

// FragilePricingFactory is a ConcreteCreator.
type FragilePricingFactory struct{ basePricingFactory }

func NewFragilePricingFactory(cfg PricingConfig) *FragilePricingFactory {
	f := &FragilePricingFactory{}
	f.cfg, f.self = cfg, f
	return f
}

func (f *FragilePricingFactory) CreateCalculator() PriceCalculator {
	return FragileCalculator{cfg: f.cfg}
}

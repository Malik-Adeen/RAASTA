package pricing

import (
	"context"
	"errors"
	"testing"

	"raasta/internal/geo"
	"raasta/internal/order"
)

type fakeGeo struct{ km float64 }

func (fakeGeo) Geocode(context.Context, string) (geo.Point, error) { return geo.Point{}, nil }
func (fakeGeo) Route(context.Context, geo.Point, geo.Point) (geo.Route, error) {
	return geo.Route{}, nil
}
func (f fakeGeo) Distance(geo.Point, geo.Point) float64 { return f.km }

var spec = order.ParcelSpec{WeightKg: 2, LengthCm: 10, WidthCm: 10, HeightCm: 10}

func TestCreatorsReturnRightCalculator(t *testing.T) {
	cfg := DefaultConfig()
	if _, ok := NewStandardPricingFactory(cfg).CreateCalculator().(StandardCalculator); !ok {
		t.Fatal("standard")
	}
	if _, ok := NewSameDayPricingFactory(cfg).CreateCalculator().(SameDayCalculator); !ok {
		t.Fatal("sameday")
	}
	if _, ok := NewFragilePricingFactory(cfg).CreateCalculator().(FragileCalculator); !ok {
		t.Fatal("fragile")
	}
}

func TestStandardPrice(t *testing.T) {
	// 150 + 40*2 + 12*10 = 350
	if got := NewStandardPricingFactory(DefaultConfig()).Price(spec, 10); got != 350 {
		t.Fatalf("got %d", got)
	}
}

func TestVolumetricWeight(t *testing.T) {
	big := order.ParcelSpec{WeightKg: 1, LengthCm: 50, WidthCm: 50, HeightCm: 50} // 25 kg vol
	// 150 + 40*25 + 0 = 1150
	if got := NewStandardPricingFactory(DefaultConfig()).Price(big, 0); got != 1150 {
		t.Fatalf("got %d", got)
	}
}

func TestMinFee(t *testing.T) {
	cfg := DefaultConfig()
	cfg.BaseFee, cfg.PerKg, cfg.PerKm = 10, 0, 0
	if got := NewStandardPricingFactory(cfg).Price(spec, 1); got != 200 {
		t.Fatalf("got %d", got)
	}
}

func TestSameDayAndFragile(t *testing.T) {
	cfg := DefaultConfig()
	std := NewStandardPricingFactory(cfg).Price(spec, 10)
	sd := NewSameDayPricingFactory(cfg).Price(spec, 10)
	fr := NewFragilePricingFactory(cfg).Price(spec, 10)
	if sd <= std {
		t.Fatalf("same-day %d <= standard %d", sd, std)
	}
	if sd != 560 { // 350*1.6
		t.Fatalf("sd %d", sd)
	}
	if fr != 555 { // 350*1.3+100
		t.Fatalf("fr %d", fr)
	}
}

func TestServiceQuote(t *testing.T) {
	s := NewPricingService(DefaultConfig(), fakeGeo{km: 10.04})
	q, err := s.Quote(context.Background(), order.QuoteRequest{Parcel: spec, ServiceType: order.ServiceStandard})
	if err != nil {
		t.Fatal(err)
	}
	if q.DistanceKm != 10.0 || q.PricePKR != 350 { // 150+80+120.48=350.48
		t.Fatalf("quote %+v", q)
	}
}

func TestServiceValidation(t *testing.T) {
	s := NewPricingService(DefaultConfig(), fakeGeo{km: 5})
	ctx := context.Background()
	bad := []order.QuoteRequest{
		{Parcel: order.ParcelSpec{WeightKg: 0, LengthCm: 1, WidthCm: 1, HeightCm: 1}, ServiceType: order.ServiceStandard},
		{Parcel: order.ParcelSpec{WeightKg: 51, LengthCm: 1, WidthCm: 1, HeightCm: 1}, ServiceType: order.ServiceStandard},
		{Parcel: order.ParcelSpec{WeightKg: 1, LengthCm: 201, WidthCm: 1, HeightCm: 1}, ServiceType: order.ServiceStandard},
		{Parcel: order.ParcelSpec{WeightKg: 1, LengthCm: 1, WidthCm: 0, HeightCm: 1}, ServiceType: order.ServiceStandard},
		{Parcel: spec, ServiceType: "teleport"},
	}
	for i, r := range bad {
		if _, err := s.Quote(ctx, r); !errors.Is(err, order.ErrValidation) {
			t.Fatalf("case %d: %v", i, err)
		}
	}
	if _, err := s.Quote(ctx, bad[4]); !errors.Is(err, ErrUnknownServiceType) {
		t.Fatal("want ErrUnknownServiceType")
	}
}

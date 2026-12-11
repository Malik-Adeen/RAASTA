package assignment

import (
	"raasta/internal/order"
	"raasta/internal/rider"
)

// LeastLoadedStrategy picks the rider with the fewest active parcels.
type LeastLoadedStrategy struct{}

func NewLeastLoadedStrategy() *LeastLoadedStrategy { return &LeastLoadedStrategy{} }

func (s *LeastLoadedStrategy) Name() string { return "least_loaded" }

func (s *LeastLoadedStrategy) Pick(_ *order.Order, riders []rider.Rider) (*rider.Rider, error) {
	return leastLoaded(eligible(riders))
}

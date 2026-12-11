// Package assignment is the Strategy pattern: AssignmentService (Context)
// picks a rider with whichever Strategy the dispatcher selects at runtime.
package assignment

import (
	"errors"

	"raasta/internal/order"
	"raasta/internal/rider"
)

// MaxLoad is the most active parcels a rider may carry.
const MaxLoad = 8

var (
	ErrNoRider         = errors.New("no rider available")
	ErrUnknownStrategy = errors.New("unknown assignment strategy")
)

// Strategy is the pattern's interface.
type Strategy interface {
	Name() string
	Pick(o *order.Order, riders []rider.Rider) (*rider.Rider, error)
}

// eligible drops inactive and fully loaded riders.
func eligible(riders []rider.Rider) []rider.Rider {
	out := make([]rider.Rider, 0, len(riders))
	for _, r := range riders {
		if r.Active && r.Load < MaxLoad {
			out = append(out, r)
		}
	}
	return out
}

// leastLoaded returns the lowest-load rider (ties: lowest ID), or ErrNoRider.
func leastLoaded(riders []rider.Rider) (*rider.Rider, error) {
	var best *rider.Rider
	for i := range riders {
		r := &riders[i]
		if best == nil || r.Load < best.Load || (r.Load == best.Load && r.ID < best.ID) {
			best = r
		}
	}
	if best == nil {
		return nil, ErrNoRider
	}
	c := *best
	return &c, nil
}

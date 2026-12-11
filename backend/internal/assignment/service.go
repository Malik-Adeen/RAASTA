package assignment

import (
	"context"
	"fmt"
	"sort"

	"raasta/internal/order"
	"raasta/internal/rider"
)

// RiderLister loads riders that may take work.
type RiderLister interface {
	ListAvailable(ctx context.Context) ([]rider.Rider, error)
}

// OrderAssigner is the slice of OrderService that assignment needs.
type OrderAssigner interface {
	Get(ctx context.Context, id string) (*order.Order, error)
	Assign(ctx context.Context, orderID, riderID, strategy string) (*order.Order, error)
}

// AssignmentService is the Strategy Context.
type AssignmentService struct {
	strategies map[string]Strategy
	riders     RiderLister
	orders     OrderAssigner
}

func NewAssignmentService(riders RiderLister, orders OrderAssigner, strategies ...Strategy) *AssignmentService {
	m := make(map[string]Strategy, len(strategies))
	for _, s := range strategies {
		m[s.Name()] = s
	}
	return &AssignmentService{strategies: m, riders: riders, orders: orders}
}

// AutoAssign picks a rider with the named strategy, assigns the order and
// returns the rider ID. The order is untouched when no rider is found.
func (s *AssignmentService) AutoAssign(ctx context.Context, orderID, strategy string) (string, error) {
	st, ok := s.strategies[strategy]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnknownStrategy, strategy)
	}
	o, err := s.orders.Get(ctx, orderID)
	if err != nil {
		return "", err
	}
	riders, err := s.riders.ListAvailable(ctx)
	if err != nil {
		return "", err
	}
	r, err := st.Pick(o, riders)
	if err != nil {
		return "", err
	}
	if _, err := s.orders.Assign(ctx, orderID, r.ID, st.Name()); err != nil {
		return "", err
	}
	return r.ID, nil
}

// Strategies returns the registered strategy names, sorted.
func (s *AssignmentService) Strategies() []string {
	names := make([]string, 0, len(s.strategies))
	for n := range s.strategies {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

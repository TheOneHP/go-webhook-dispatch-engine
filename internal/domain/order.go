package domain

import (
	"errors"
	"fmt"
	"time"
)

// OrderStatus represents a deterministic lifecycle state for a dispatch order.
type OrderStatus string

const (
	StatusPending   OrderStatus = "pending"
	StatusAssigned  OrderStatus = "assigned"
	StatusInTransit OrderStatus = "in_transit"
	StatusDelivered OrderStatus = "delivered"
	StatusCancelled OrderStatus = "cancelled"
)

var (
	ErrInvalidTransition = errors.New("invalid order state transition")
	ErrInvalidOrderID    = errors.New("order_id must not be empty")
	ErrCourierRequired   = errors.New("courier_id is required when assigning an order")
)

var allowedTransitions = map[OrderStatus]map[OrderStatus]bool{
	StatusPending: {
		StatusAssigned:  true,
		StatusCancelled: true,
	},
	StatusAssigned: {
		StatusInTransit: true,
		StatusCancelled: true,
	},
	StatusInTransit: {
		StatusDelivered: true,
		StatusCancelled: true,
	},
	StatusDelivered: {},
	StatusCancelled: {},
}

// Order is a pure domain entity with deterministic state transitions.
type Order struct {
	ID        string      `json:"order_id"`
	Status    OrderStatus `json:"status"`
	CourierID string      `json:"courier_id,omitempty"`
	UpdatedAt time.Time   `json:"updated_at"`
}

// NewOrder creates a new order in the initial pending state.
func NewOrder(id string, now time.Time) (Order, error) {
	if id == "" {
		return Order{}, ErrInvalidOrderID
	}
	return Order{
		ID:        id,
		Status:    StatusPending,
		UpdatedAt: now.UTC(),
	}, nil
}

// Transition validates and applies a state change on the order.
func (o *Order) Transition(next OrderStatus, courierID string, now time.Time) error {
	allowed := allowedTransitions[o.Status]
	if !allowed[next] {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, o.Status, next)
	}
	if next == StatusAssigned && courierID == "" {
		return ErrCourierRequired
	}
	if courierID != "" {
		o.CourierID = courierID
	}
	o.Status = next
	o.UpdatedAt = now.UTC()
	return nil
}

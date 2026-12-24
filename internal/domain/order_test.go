package domain

import (
	"errors"
	"testing"
	"time"
)

func TestOrderValidTransitions(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	order, err := NewOrder("ord-100", now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if order.Status != StatusPending {
		t.Fatalf("expected pending, got %s", order.Status)
	}

	if err := order.Transition(StatusAssigned, "courier-7", now.Add(time.Minute)); err != nil {
		t.Fatalf("assign failed: %v", err)
	}
	if order.CourierID != "courier-7" {
		t.Fatalf("expected courier-7, got %s", order.CourierID)
	}

	if err := order.Transition(StatusInTransit, "", now.Add(2*time.Minute)); err != nil {
		t.Fatalf("in_transit failed: %v", err)
	}
	if err := order.Transition(StatusDelivered, "", now.Add(3*time.Minute)); err != nil {
		t.Fatalf("delivered failed: %v", err)
	}
}

func TestOrderInvalidTransitions(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	order, _ := NewOrder("ord-101", now)

	if err := order.Transition(StatusDelivered, "", now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
	if err := order.Transition(StatusAssigned, "", now); !errors.Is(err, ErrCourierRequired) {
		t.Fatalf("expected ErrCourierRequired, got %v", err)
	}

	_ = order.Transition(StatusCancelled, "", now)
	if err := order.Transition(StatusAssigned, "courier-1", now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition from cancelled, got %v", err)
	}
}

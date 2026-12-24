package engine

import (
	"errors"
	"sync"
	"time"

	"github.com/TheOneHP/go-webhook-dispatch-engine/internal/domain"
)

var (
	ErrDuplicateEvent = errors.New("duplicate webhook event")
	ErrOrderNotFound  = errors.New("order not found")
	ErrInvalidEvent   = errors.New("event_id and order_id are required")
)

// DispatchEvent is the domain command decoded from an authenticated webhook.
type DispatchEvent struct {
	EventID   string             `json:"event_id"`
	OrderID   string             `json:"order_id"`
	Action    domain.OrderStatus `json:"action"`
	CourierID string             `json:"courier_id,omitempty"`
}

// DispatchResult captures the outcome of processing a webhook event.
type DispatchResult struct {
	Duplicate bool         `json:"duplicate"`
	Order     domain.Order `json:"order"`
}

// Dispatcher coordinates thread-safe order state transitions and TTL idempotency.
type Dispatcher struct {
	mu             sync.RWMutex
	orders         map[string]domain.Order
	seenEvents     map[string]time.Time
	idempotencyTTL time.Duration
	nowFn          func() time.Time
}

// NewDispatcher creates a Dispatcher with the given idempotency TTL.
func NewDispatcher(idempotencyTTL time.Duration, nowFn func() time.Time) *Dispatcher {
	if nowFn == nil {
		nowFn = time.Now
	}
	if idempotencyTTL <= 0 {
		idempotencyTTL = 10 * time.Minute
	}
	return &Dispatcher{
		orders:         make(map[string]domain.Order),
		seenEvents:     make(map[string]time.Time),
		idempotencyTTL: idempotencyTTL,
		nowFn:          nowFn,
	}
}

func (d *Dispatcher) pruneExpiredLocked(now time.Time) {
	for id, exp := range d.seenEvents {
		if !now.Before(exp) {
			delete(d.seenEvents, id)
		}
	}
}

// Process applies a DispatchEvent idempotently.
func (d *Dispatcher) Process(ev DispatchEvent) (DispatchResult, error) {
	if ev.EventID == "" || ev.OrderID == "" {
		return DispatchResult{}, ErrInvalidEvent
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	now := d.nowFn().UTC()
	d.pruneExpiredLocked(now)

	if exp, seen := d.seenEvents[ev.EventID]; seen && now.Before(exp) {
		ord := d.orders[ev.OrderID]
		return DispatchResult{Duplicate: true, Order: ord}, nil
	}

	order, exists := d.orders[ev.OrderID]
	if !exists {
		if ev.Action != domain.StatusPending {
			return DispatchResult{}, ErrOrderNotFound
		}
		created, err := domain.NewOrder(ev.OrderID, now)
		if err != nil {
			return DispatchResult{}, err
		}
		d.orders[ev.OrderID] = created
		d.seenEvents[ev.EventID] = now.Add(d.idempotencyTTL)
		return DispatchResult{Duplicate: false, Order: created}, nil
	}

	if err := order.Transition(ev.Action, ev.CourierID, now); err != nil {
		return DispatchResult{}, err
	}
	d.orders[ev.OrderID] = order
	d.seenEvents[ev.EventID] = now.Add(d.idempotencyTTL)
	return DispatchResult{Duplicate: false, Order: order}, nil
}

// GetOrder returns an order by ID.
func (d *Dispatcher) GetOrder(orderID string) (domain.Order, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	order, ok := d.orders[orderID]
	if !ok {
		return domain.Order{}, ErrOrderNotFound
	}
	return order, nil
}

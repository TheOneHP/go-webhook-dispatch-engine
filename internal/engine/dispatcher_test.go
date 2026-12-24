package engine

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/TheOneHP/go-webhook-dispatch-engine/internal/domain"
)

func TestDispatcherIdempotencyAndTTL(t *testing.T) {
	current := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	d := NewDispatcher(5*time.Minute, func() time.Time { return current })

	res1, err := d.Process(DispatchEvent{
		EventID: "evt-1",
		OrderID: "ord-1",
		Action:  domain.StatusPending,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res1.Duplicate || res1.Order.Status != domain.StatusPending {
		t.Fatalf("unexpected result: %+v", res1)
	}

	// Duplicate within TTL is safely acknowledged without re-executing
	resDup, err := d.Process(DispatchEvent{
		EventID: "evt-1",
		OrderID: "ord-1",
		Action:  domain.StatusPending,
	})
	if err != nil {
		t.Fatalf("unexpected error on duplicate: %v", err)
	}
	if !resDup.Duplicate {
		t.Fatalf("expected Duplicate=true")
	}

	// Advance past TTL and assign
	current = current.Add(6 * time.Minute)
	res2, err := d.Process(DispatchEvent{
		EventID:   "evt-2",
		OrderID:   "ord-1",
		Action:    domain.StatusAssigned,
		CourierID: "courier-9",
	})
	if err != nil {
		t.Fatalf("assign failed: %v", err)
	}
	if res2.Order.Status != domain.StatusAssigned {
		t.Fatalf("expected assigned, got %s", res2.Order.Status)
	}
}

func TestDispatcherConcurrentSafety(t *testing.T) {
	d := NewDispatcher(time.Minute, nil)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			id := fmt.Sprintf("ord-%d", idx)
			_, _ = d.Process(DispatchEvent{
				EventID: fmt.Sprintf("evt-create-%d", idx),
				OrderID: id,
				Action:  domain.StatusPending,
			})
			_, _ = d.Process(DispatchEvent{
				EventID:   fmt.Sprintf("evt-assign-%d", idx),
				OrderID:   id,
				Action:    domain.StatusAssigned,
				CourierID: "c-1",
			})
		}(i)
	}
	wg.Wait()

	ord, err := d.GetOrder("ord-0")
	if err != nil || ord.Status != domain.StatusAssigned {
		t.Fatalf("expected assigned ord-0, got %+v, err=%v", ord, err)
	}
}

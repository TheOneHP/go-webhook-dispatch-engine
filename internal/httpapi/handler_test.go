package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/TheOneHP/go-webhook-dispatch-engine/internal/domain"
	"github.com/TheOneHP/go-webhook-dispatch-engine/internal/engine"
)

func TestWebhookEndToEnd(t *testing.T) {
	const secret = "test-webhook-secret"
	srv := NewServer(engine.NewDispatcher(5*time.Minute, nil), secret)

	postSigned := func(payload string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/webhooks/dispatch", bytes.NewBufferString(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Webhook-Signature", SignPayload(secret, []byte(payload)))
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec
	}

	// 1. Reject invalid HMAC
	badReq := httptest.NewRequest(http.MethodPost, "/v1/webhooks/dispatch", bytes.NewBufferString(`{"event_id":"e1","order_id":"o1","action":"pending"}`))
	badReq.Header.Set("X-Webhook-Signature", "sha256=deadbeef")
	badRec := httptest.NewRecorder()
	srv.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", badRec.Code)
	}

	// 2. Create order
	createRec := postSigned(`{"event_id":"e1","order_id":"o1","action":"pending"}`)
	if createRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", createRec.Code, createRec.Body.String())
	}

	// 3. Duplicate event_id returns duplicate=true
	dupRec := postSigned(`{"event_id":"e1","order_id":"o1","action":"pending"}`)
	if dupRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on duplicate, got %d", dupRec.Code)
	}
	var dupRes engine.DispatchResult
	_ = json.Unmarshal(dupRec.Body.Bytes(), &dupRes)
	if !dupRes.Duplicate {
		t.Fatalf("expected duplicate=true")
	}

	// 4. Invalid state transition returns 409 Conflict
	conflictRec := postSigned(`{"event_id":"e2","order_id":"o1","action":"delivered"}`)
	if conflictRec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", conflictRec.Code)
	}

	// 5. Valid transition + GET order
	assignRec := postSigned(`{"event_id":"e3","order_id":"o1","action":"assigned","courier_id":"c-42"}`)
	if assignRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", assignRec.Code)
	}
	getReq := httptest.NewRequest(http.MethodGet, "/v1/orders/o1", nil)
	getRec := httptest.NewRecorder()
	srv.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET, got %d", getRec.Code)
	}
	var ord domain.Order
	_ = json.Unmarshal(getRec.Body.Bytes(), &ord)
	if ord.Status != domain.StatusAssigned || ord.CourierID != "c-42" {
		t.Fatalf("unexpected order: %+v", ord)
	}
}

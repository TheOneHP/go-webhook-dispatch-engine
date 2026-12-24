# Go Webhook Dispatch Engine

A zero-dependency **Go 1.25** webhook dispatch engine featuring constant-time **HMAC-SHA256** signature verification, **TTL-based idempotency**, a deterministic **order state machine**, and static `CGO_ENABLED=0` builds.

## Architecture

```text
Incoming Webhook (POST /v1/webhooks/dispatch)
  │
  ▼
1. HMAC-SHA256 Signature Gate (internal/httpapi/signature.go)
   └─ Constant-time hmac.Equal check before payload processing
  │
  ▼
2. Idempotency & Concurrency Engine (internal/engine/dispatcher.go)
   └─ Thread-safe event_id deduplication with configurable TTL
  │
  ▼
3. Pure Domain State Machine (internal/domain/order.go)
   └─ Deterministic transitions: pending -> assigned -> in_transit -> delivered | cancelled
```

## Key Features

- **Zero External Dependencies:** Built 100% on the Go standard library (`net/http`, `crypto/hmac`, `sync`).
- **Constant-Time Webhook Auth:** Rejects unsigned or tampered payloads with `401 Unauthorized`.
- **Idempotent Delivery:** Safely handles duplicate webhook retries within the TTL window (`duplicate: true`).
- **Deterministic State Machine:** Rejects invalid lifecycle transitions (`409 Conflict`) and missing courier assignments.
- **Static `CGO_ENABLED=0` Binary & Race-Checked CI:** Verified with `go test -race ./...` and `go vet ./...` (see [ADR-0001](docs/adr/0001-pure-domain-and-idempotent-webhooks.md)).

## Quickstart

### Local (Go 1.25+)

```bash
WEBHOOK_SECRET=my-secret go run ./cmd/server
```

### Docker Compose

```bash
docker compose up -d --build
```

## API Example

```bash
# Compute signature and dispatch an order creation event
PAYLOAD='{"event_id":"evt-001","order_id":"ord-100","action":"pending"}'
SIG="sha256=$(printf '%s' "$PAYLOAD" | openssl dgst -sha256 -hmac "dev-webhook-secret" | awk '{print $2}')"

curl -s http://127.0.0.1:8080/v1/webhooks/dispatch \
  -H "Content-Type: application/json" \
  -H "X-Webhook-Signature: $SIG" \
  -d "$PAYLOAD"

# Inspect order state
curl -s http://127.0.0.1:8080/v1/orders/ord-100
```

## Running Tests & Static Build

```bash
go vet ./...
go test -race -v ./...
CGO_ENABLED=0 go build -o bin/dispatch-engine ./cmd/server
```

## Author

**Hiago Pereira** — Applied AI & Solutions Engineer  
[LinkedIn](https://www.linkedin.com/in/hiago-pereira-dev) · [Website](https://thpsystems.com.br)

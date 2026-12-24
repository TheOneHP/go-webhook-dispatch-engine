# Go Webhook Dispatch Engine

[![CI](https://github.com/TheOneHP/go-webhook-dispatch-engine/actions/workflows/ci.yml/badge.svg)](https://github.com/TheOneHP/go-webhook-dispatch-engine/actions/workflows/ci.yml)

A zero-dependency **Go 1.25** webhook dispatch engine featuring constant-time **HMAC-SHA256** signature verification, **TTL-based idempotency**, a deterministic **order state machine**, and static `CGO_ENABLED=0` builds.

## Architecture

```text
Incoming Webhook (POST /v1/webhooks/dispatch)
  │
  ▼
1. HMAC-SHA256 Signature Gate (internal/httpapi/signature.go)
   └─ Constant-time hmac.Equal check before JSON unmarshaling
  │
  ▼
2. Idempotency & Concurrency Engine (internal/engine/dispatcher.go)
   └─ Thread-safe event_id deduplication with configurable TTL
  │
  ▼
3. Pure Domain State Machine (internal/domain/order.go)
   └─ Deterministic transitions: pending -> assigned -> in_transit -> delivered | cancelled
```

## Run in 1 Command

```bash
WEBHOOK_SECRET=dev-webhook-secret go run ./cmd/server
```

Or with Docker:

```bash
docker compose up --build
```

## Trade-offs & Design Decisions

- **Zero external dependencies (`net/http` + `crypto/hmac` + `sync`) vs. web frameworks:** Eliminates supply-chain bloat, enables static `CGO_ENABLED=0` Alpine/scratch binaries, and keeps cold starts sub-millisecond (see [ADR-0001](docs/adr/0001-pure-domain-and-idempotent-webhooks.md)).
- **In-memory TTL idempotency map vs. Redis:** Thread-safe under `sync.RWMutex` and verified with `-race` for single-node deployments; multi-instance clusters should swap `seenEvents` for Redis `SET NX EX`.
- **Synchronous state validation vs. async queue:** Returns immediate `401` / `409 Conflict` feedback to webhook callers; high-throughput fan-out can publish accepted domain events to NATS/Kafka after the state transition.

## Test Status

- **CI:** Passing on `main` (`go vet ./...` + `go test -race -v ./...` + `CGO_ENABLED=0 go build ./cmd/server` — all domain, concurrency/idempotency, and `httptest` E2E tests passing).
- Run locally:

```bash
go vet ./... && go test -race -v ./...
```

## Author

**Hiago Pereira** — Applied AI & Solutions Engineer  
[LinkedIn](https://www.linkedin.com/in/hiago-pereira-dev) · [Website](https://thpsystems.com.br)

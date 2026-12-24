# ADR-0001: Pure Domain State Machine & Idempotent Webhook Processing

## Status
Accepted

## Context
Webhook-driven logistics and dispatch backends frequently suffer from duplicate webhook deliveries (at-least-once delivery), out-of-order state updates, and tight coupling between HTTP handlers and storage.

## Decision
1. **Zero-Dependency Pure Domain (`internal/domain`):** Order lifecycle transitions (`pending -> assigned -> in_transit -> delivered | cancelled`) are enforced in pure Go with explicit sentinel errors.
2. **Constant-Time HMAC-SHA256 Verification (`internal/httpapi`):** Every webhook request is authenticated with `hmac.Equal` before JSON unmarshaling.
3. **TTL Idempotency (`internal/engine`):** Each `event_id` is tracked with a configurable TTL under a `sync.RWMutex` so duplicate deliveries return `duplicate: true` without re-applying transitions.
4. **Static Binary (`CGO_ENABLED=0`):** Built exclusively on the Go standard library (`net/http`, `crypto/hmac`, `sync`), enabling minimal container images without CGO or C runtime dependencies.

## Consequences
- Zero external runtime dependencies and sub-millisecond cold starts.
- Safe concurrent processing verified by `go test -race ./...`.

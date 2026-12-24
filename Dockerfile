FROM golang:1.25-alpine AS builder

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/dispatch-engine ./cmd/server

FROM alpine:3.21

RUN adduser -D -H appuser
USER appuser

COPY --from=builder /out/dispatch-engine /usr/local/bin/dispatch-engine

EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/dispatch-engine"]

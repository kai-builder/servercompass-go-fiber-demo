# syntax=docker/dockerfile:1
# ── Stage 1: build ───────────────────────────────────────────────────────────
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy module files first so this expensive download layer is cached
# independently of any source-code changes.
COPY go.mod go.sum ./
RUN go mod download

# Copy source and produce a static, stripped binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o server .

# ── Stage 2: minimal runtime ─────────────────────────────────────────────────
FROM alpine:3.21

# ca-certificates for outbound HTTPS; wget for HEALTHCHECK
RUN apk add --no-cache ca-certificates wget

WORKDIR /app
COPY --from=builder /app/server .

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://localhost:8080/health || exit 1

CMD ["./server"]

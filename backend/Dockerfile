# ─────────────────────────────────────────────
# Stage 1 — Build (shared for api & worker)
# ─────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Cache dependencies separately from source.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build API binary.
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

# Build Worker binary.
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/worker ./cmd/worker

# ─────────────────────────────────────────────
# Stage 2a — API runtime image
# ─────────────────────────────────────────────
FROM alpine:3.20 AS api

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /bin/api ./api

EXPOSE 8080
CMD ["./api"]

# ─────────────────────────────────────────────
# Stage 2b — Worker runtime image
# ─────────────────────────────────────────────
FROM alpine:3.20 AS worker

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /bin/worker ./worker

CMD ["./worker"]

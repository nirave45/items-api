# ── Stage 1: Build ────────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy dependency files first — cached layer, only re-runs when deps change
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build a static binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o items-api ./cmd/server

# ── Stage 2: Run ──────────────────────────────────────────────────────────────
# Distroless image — no shell, no package manager, minimal attack surface
FROM gcr.io/distroless/static-debian12

WORKDIR /app
COPY --from=builder /app/items-api .

EXPOSE 8080

ENTRYPOINT ["/app/items-api"]

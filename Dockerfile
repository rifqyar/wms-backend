# ============================================================
# WMS Backend — Multi-stage Dockerfile
# ============================================================
# Stage 1: Builder
# Stage 2: Production image (distroless/minimal)
# ============================================================

# ---- Stage 1: Build --------------------------------------------
FROM golang:1.25-alpine AS builder

# Install build dependencies.
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /build

# Cache dependency downloads separately from source compilation.
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source and build the binary.
COPY . .

RUN mkdir -p /build/runtime && \
    find internal -path "*/migrations/*.sql" -type f -exec sh -c 'for file do mkdir -p "/build/runtime/$(dirname "$file")"; cp "$file" "/build/runtime/$file"; done' sh {} +

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=$(git describe --tags --always --dirty 2>/dev/null || echo dev)" \
    -o wms-backend \
    ./cmd/api/main.go

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o wms-seeder \
    ./cmd/seeder

# ---- Stage 2: Production Image ---------------------------------
FROM gcr.io/distroless/static-debian12:nonroot AS production

# Copy timezone data and CA certificates from builder.
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

WORKDIR /app

# Copy the compiled binaries.
COPY --from=builder /build/wms-backend /wms-backend
COPY --from=builder /build/wms-seeder /wms-seeder

# Copy default configuration (environment variables override these at runtime).
COPY --from=builder /build/configs /app/configs
COPY --from=builder /build/configs /configs

# Migrations are discovered from the project root at runtime.
COPY --from=builder /build/go.mod /app/go.mod
COPY --from=builder /build/runtime/internal /app/internal

# Run as nonroot user (UID 65532 in distroless/nonroot).
USER nonroot:nonroot

# Expose the HTTP port.
EXPOSE 8080

# Health check — uses the liveness endpoint.
HEALTHCHECK --interval=30s --timeout=10s --start-period=15s --retries=3 \
    CMD ["/wms-backend", "-healthcheck"]

ENTRYPOINT ["/wms-backend"]

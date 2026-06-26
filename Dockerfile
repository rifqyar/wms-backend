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

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=$(git describe --tags --always --dirty 2>/dev/null || echo dev)" \
    -o wms-backend \
    ./cmd/api/main.go

# ---- Stage 2: Production Image ---------------------------------
FROM gcr.io/distroless/static-debian12:nonroot AS production

# Copy timezone data and CA certificates from builder.
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the compiled binary.
COPY --from=builder /build/wms-backend /wms-backend

# Copy default configuration (environment variables override these at runtime).
COPY --from=builder /build/configs /configs
COPY --from=builder /build/configs /home/nonroot/configs

# Run as nonroot user (UID 65532 in distroless/nonroot).
USER nonroot:nonroot

# Expose the HTTP port.
EXPOSE 8080

# Health check — uses the liveness endpoint.
HEALTHCHECK --interval=30s --timeout=10s --start-period=15s --retries=3 \
    CMD ["/wms-backend", "-healthcheck"] || exit 1

ENTRYPOINT ["/wms-backend"]

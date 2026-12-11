# ==============================================================================
# Pulse API - Multi-stage build (cgo / glibc / arm64)
# ==============================================================================
# Catatan penting:
# - helper/image.go memakai github.com/chai2010/webp yang WAJIB cgo,
#   jadi binary TIDAK static dan TIDAK bisa jalan di Alpine (musl).
#   Runtime harus glibc -> debian:bookworm-slim.
# - Semua node klaster aarch64: build dengan GOARCH=arm64.
# ==============================================================================

# ---------- Stage 1: builder ----------
FROM golang:1.25-bookworm AS builder

# gcc + libc headers untuk cgo (webp encoder)
RUN apt-get update \
 && apt-get install -y --no-install-recommends gcc libc6-dev ca-certificates \
 && rm -rf /var/lib/apt/lists/*

WORKDIR /src

# Layer caching: dependensi dulu, source belakangan
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=1 \
    GOOS=linux \
    GOARCH=arm64

RUN go build -trimpath -ldflags="-s -w" -o /out/pulse-api .

# ---------- Stage 2: runtime ----------
FROM debian:bookworm-slim

RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates tzdata curl \
 && rm -rf /var/lib/apt/lists/* \
 && useradd -r -u 10001 -s /usr/sbin/nologin appuser

WORKDIR /app

COPY --from=builder /out/pulse-api /app/pulse-api

# Migrasi SQL ikut disalin agar AUTO_MIGRATE bisa jalan di container
COPY --from=builder /src/internal/database/migration /app/internal/database/migration

RUN mkdir -p /app/data && chmod +x /app/pulse-api && chown -R appuser:appuser /app

USER appuser

# APP_PORT default 3000 (lihat .env.example). Override lewat env bila perlu.
ENV APP_PORT=3000

EXPOSE 3000

# Relay menyediakan /health
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
  CMD curl -fsS "http://127.0.0.1:${APP_PORT}/health" || exit 1

ENTRYPOINT ["/app/pulse-api"]

# syntax=docker/dockerfile:1
# Raasta API: static Go binary on a distroless base (no shell, runs as non-root).
#   docker build --build-arg VERSION=$(date +%Y%m%d-%H%M) -t raasta-api .
# Migrations are embedded and run on start; all config comes from env vars (see .env.example).

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
ARG VERSION=dev
# Cache mounts keep modules and compiled packages between builds (seconds instead of minutes).
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
ARG VERSION=dev
LABEL org.opencontainers.image.title="raasta-api" \
      org.opencontainers.image.description="Raasta parcel tracking API (Go, REST + WebSocket)" \
      org.opencontainers.image.version="${VERSION}"
COPY --from=build /out/api /api
ENV PORT=8080
EXPOSE 8080
USER nonroot:nonroot
# Docker / compose use this; Azure Container Apps uses its own HTTP probes on /healthz.
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 CMD ["/api", "-healthcheck"]
ENTRYPOINT ["/api"]

## Multi-stage Dockerfile for the KEDA external scaler (Alpine-based)
## Goals
## - Small, secure runtime image (non-root, CA certs for HTTPS)
## - Multi-arch friendly (amd64/arm64) for Mac M1 and Ubuntu
## - Reproducible builds with cached go modules

# syntax=docker/dockerfile:1

ARG GO_VERSION=1.23.8
ARG ALPINE_VERSION=3.20

############################
# Builder stage
############################
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine${ALPINE_VERSION} AS builder

# Git + CA certs for fetching modules over HTTPS
RUN apk add --no-cache ca-certificates git

WORKDIR /src

# Leverage build cache: copy mod files first, download deps, then copy the rest
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download -x

# Copy sources
COPY . .

# Build statically (CGO_DISABLED=0) for portability
ARG TARGETOS
ARG TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w" -o /out/scaler ./cmd

############################
# Runtime stage
############################
FROM alpine:${ALPINE_VERSION} AS runtime

# CA certs for HTTPS (Prometheus), tzdata for consistent logging timestamps
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app && adduser -S -G app -u 65532 app \
    && mkdir -p /app

# Copy the compiled binary
COPY --from=builder /out/scaler /app/scaler

# Run as non-root for better security
USER 65532:65532

# gRPC listen port (matches START_ADDR default)
EXPOSE 8080

# Sensible defaults; override via env/Helm values in Kubernetes
ENV START_ADDR=":8080"
ENV ENV="prod"

# 12-factor: log to stdout/stderr; no shell entrypoint needed
ENTRYPOINT ["/app/scaler"]

.PHONY: help test run build-image build-image-prod smoke

GOCACHE := $(CURDIR)/.gocache
GOTMPDIR := $(CURDIR)/.gotmp
GO_VERSION ?= 1.23
IMAGE_NAME ?= autoscaler
IMAGE_TAG  ?= dev
# Default to building for Mac M1 local workflow
PLATFORM   ?= linux/arm64
# For prod multi-arch push, set REGISTRY (e.g., ghcr.io/youruser or your.registry.local)
REGISTRY   ?=

help:
	@echo "Targets:"
	@echo "  test          Run unit tests with local cache dirs"
	@echo "  run           Run the scaler locally (ENV=dev, :8080)"
	@echo "  build-image   Build $(IMAGE_NAME):$(IMAGE_TAG) for $(PLATFORM) (load locally)"
	@echo "  build-image-prod   Build and push multi-arch (amd64,arm64) image to REGISTRY"
	@echo "  smoke         Run gRPC smoke scenarios"

test:
	GOCACHE=$(GOCACHE) GOTMPDIR=$(GOTMPDIR) go test ./... -v

run:
	ENV=dev START_ADDR=:8080 go run ./cmd

build-image:
	# Use buildx to build and load a single-arch image locally (default: arm64)
	docker buildx build --load \
	  --platform $(PLATFORM) \
	  --build-arg GO_VERSION=$(GO_VERSION) \
	  -t $(IMAGE_NAME):$(IMAGE_TAG) .

build-image-prod:
	@if [ -z "$(REGISTRY)" ]; then echo "REGISTRY is required (e.g., ghcr.io/you or registry.local)"; exit 1; fi
	# Build and push a multi-arch image suitable for Ubuntu bare-metal nodes
	docker buildx build --push \
	  --platform linux/amd64,linux/arm64 \
	  --build-arg GO_VERSION=$(GO_VERSION) \
	  -t $(REGISTRY)/$(IMAGE_NAME):$(IMAGE_TAG) .

smoke:
	cd tests/grpc-smoke && bash scenarios.sh

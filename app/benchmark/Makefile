.PHONY: build test clean run help

GO_VERSION ?= 1.23
BINARY_NAME ?= benchmark
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

help:
	@echo "Targets:"
	@echo "  build        Build the benchmark binary"
	@echo "  build-linux  Build for Linux (amd64)"
	@echo "  test         Run unit tests"
	@echo "  run          Run with default scenario"
	@echo "  clean        Remove build artifacts"
	@echo "  deps         Download dependencies"

build:
	go build -o $(BINARY_NAME) ./cmd

build-linux:
	GOOS=linux GOARCH=amd64 go build -o $(BINARY_NAME)-linux-amd64 ./cmd

test:
	go test -v ./...

run: build
	./$(BINARY_NAME) run --config scenarios/default.yaml

clean:
	rm -f $(BINARY_NAME) $(BINARY_NAME)-linux-amd64
	rm -rf results/

deps:
	go mod tidy
	go mod download

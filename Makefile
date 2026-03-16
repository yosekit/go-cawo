.PHONY: build build-server run run-server test clean install deps prepare-data

build:
	go build -o bin/cawo ./cmd/cawo

build-server:
	go build -o bin/cawo-server ./cmd/cawo-server

build-all: build build-server

prepare-data:
	mkdir -p data
run:
	go run ./cmd/cawo

run-server:
	go run ./cmd/cawo-server --mock

test:
	go test -v ./...

clean:
	rm -rf bin/
	rm -rf data/*
	rm -f cawo cawo-server

install: build
	go install ./cmd/cawo

deps:
	go mod download
	go mod tidy

fmt:
	go fmt ./...

lint:
	golangci-lint run

help:
	@echo "Available targets:"
	@echo "  build        - Build the cawo CLI binary"
	@echo "  build-server - Build the cawo-server binary"
	@echo "  build-all    - Build both binaries"
	@echo "  run          - Run CLI without building"
	@echo "  run-server   - Run server in mock mode"
	@echo "  test         - Run tests"
	@echo "  clean   - Remove build artifacts"
	@echo "  install - Install to GOPATH"
	@echo "  deps    - Download dependencies"
	@echo "  fmt     - Format code"
	@echo "  lint    - Run linter"

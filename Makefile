.PHONY: build run test clean install deps

build:
	go build -o bin/cawo ./cmd/cawo

run:
	go run ./cmd/cawo

test:
	go test -v ./...

clean:
	rm -rf bin/
	rm -f cawo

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
	@echo "  build   - Build the cawo binary"
	@echo "  run     - Run without building"
	@echo "  test    - Run tests"
	@echo "  clean   - Remove build artifacts"
	@echo "  install - Install to GOPATH"
	@echo "  deps    - Download dependencies"
	@echo "  fmt     - Format code"
	@echo "  lint    - Run linter"

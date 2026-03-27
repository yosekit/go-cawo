.PHONY: build build-server run run-server run-executor test clean install deps prepare-data build-example

build:
	go build -o bin/cawo ./cmd/cawo

build-server:
	go build -o bin/cawo-server ./cmd/cawo-server

build-all: build build-server

build-example:
	go build -o bin/executor-example ./examples/executor_test.go
	go build -o bin/api-client-example ./examples/api_client_example.go

prepare-data:
	mkdir -p data

run:
	go run ./cmd/cawo

run-server:
	go run ./cmd/cawo-server --mock

run-executor:
	go run ./cmd/cawo-server --mock --executor

run-executor-real:
	@if [ -z "$$ELECTRICITY_MAPS_API_KEY" ]; then \
		echo "Error: ELECTRICITY_MAPS_API_KEY environment variable is not set"; \
		echo "Set it with: export ELECTRICITY_MAPS_API_KEY=your_key_here"; \
		exit 1; \
	fi
	go run ./cmd/cawo-server --executor

test:
	go test -v ./...

test-executor:
	bash test_executor.sh

clean:
	rm -rf bin/
	rm -rf data/*
	rm -f cawo cawo-server

clean-docker:
	@echo "Cleaning up CAWO Docker containers and networks..."
	docker rm -f $$(docker ps -a --filter "label=cawo.execution=true" -q) 2>/dev/null || true
	docker network rm $$(docker network ls --filter "name=cawo-" -q) 2>/dev/null || true
	@echo "✓ Docker cleanup completed"

install: build
	go install ./cmd/cawo

deps:
	go mod download
	go mod tidy

fmt:
	go fmt ./...

lint:
	golangci-lint run

docker-check:
	@if ! command -v docker >/dev/null 2>&1; then \
		echo "❌ Docker is not installed"; \
		exit 1; \
	fi
	@if ! docker info >/dev/null 2>&1; then \
		echo "❌ Docker daemon is not running"; \
		exit 1; \
	fi
	@echo "✓ Docker is installed and running"

setup-docker:
	@echo "Setting up Docker permissions..."
	@if ! groups $$USER | grep -q '\bdocker\b'; then \
		echo "Adding user to docker group..."; \
		sudo usermod -aG docker $$USER; \
		echo "Please log out and log back in for changes to take effect"; \
	else \
		echo "✓ User already in docker group"; \
	fi

help:
	@echo "=== CAWO Makefile ==="
	@echo ""
	@echo "Основные команды:"
	@echo "  build                - Сборка CLI бинарника"
	@echo "  build-server         - Сборка сервера"
	@echo "  build-all            - Сборка всех бинарников"
	@echo "  build-example        - Сборка примеров"
	@echo ""
	@echo "Запуск:"
	@echo "  run                  - Запуск CLI без сборки"
	@echo "  run-server           - Запуск сервера в mock режиме"
	@echo "  run-executor         - Запуск сервера с executor (mock режим)"
	@echo "  run-executor-real    - Запуск с реальным API ключом"
	@echo ""
	@echo "Тестирование:"
	@echo "  test                 - Запуск unit тестов"
	@echo "  test-executor        - Запуск интеграционного теста executor"
	@echo ""
	@echo "Утилиты:"
	@echo "  clean                - Удаление артефактов сборки"
	@echo "  clean-docker         - Очистка Docker контейнеров и сетей CAWO"
	@echo "  install              - Установка в GOPATH"
	@echo "  deps                 - Загрузка зависимостей"
	@echo "  fmt                  - Форматирование кода"
	@echo "  lint                 - Запуск линтера"
	@echo ""
	@echo "Docker:"
	@echo "  docker-check         - Проверка установки Docker"
	@echo "  setup-docker         - Настройка прав Docker"
	@echo ""
	@echo "Пример использования:"
	@echo "  make docker-check setup-docker build-server run-executor"
	@echo ""

.PHONY: help
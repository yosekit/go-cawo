.PHONY: build build-server build-server-go web-build build-controller run run-server run-executor test clean install deps prepare-data build-example helm-template sync-chart-sql db-up db-down db-reset up up-k8s down logs

build:
	go build -o bin/cawo ./cmd/cawo

# Сборка React-панели в web/dist (нужен Node.js + npm)
web-build:
	@command -v npm >/dev/null 2>&1 || { echo "npm не найден: установите Node.js или соберите UI в Docker"; exit 1; }
	cd web/ui && npm install && npm run build

build-server: web-build
	go build -o bin/cawo-server ./cmd/cawo-server

build-controller:
	go build -o bin/cawo-controller ./cmd/cawo-controller

build-all: build build-server build-controller

# Только Go, без пересборки фронта (если web/dist уже актуален)
build-server-go:
	go build -o bin/cawo-server ./cmd/cawo-server

# Копировать SQL схему в чарт (после изменения migrations/003_postgres_schema.sql)
sync-chart-sql:
	cp migrations/003_postgres_schema.sql deploy/helm/cawo/files/003_postgres_schema.sql

# Проверка манифестов Helm без кластера (нужен helm)
helm-template:
	@command -v helm >/dev/null 2>&1 || { echo "helm не установлен"; exit 1; }
	helm template cawo ./deploy/helm/cawo -n cawo --debug > /dev/null
	helm template cawo ./deploy/helm/cawo -n cawo --set postgres.enabled=true --set server.enabled=true --debug > /dev/null
	@echo "helm template OK (default + postgres+server)"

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

db-up:
	docker compose up -d postgres
	@echo "PostgreSQL в Docker. С хоста: localhost + CAWO_DB_PORT из .env (по умолчанию в compose — 5432). Проверка: docker compose ps"

db-down:
	docker compose stop postgres

db-reset:
	@echo "Удаляю том с данными БД — следующий db-up создаст чистую БД и заново накатит схему."
	docker compose down -v

up:
	docker compose up -d --build
	@echo "CAWO stack запущен (postgres + server). API: http://localhost:$${CAWO_SERVER_PORT:-8080}, UI: /dashboard/"

up-k8s:
	docker compose --profile k8s up -d --build
	@echo "CAWO stack + controller запущен (нужен доступный kubeconfig в ~/.kube/config)"

down:
	docker compose down

logs:
	docker compose logs -f --tail=200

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
	@echo "  web-build            - Сборка React UI → web/dist (npm)"
	@echo "  build-server         - web-build + сборка сервера"
	@echo "  build-server-go      - только Go (без npm)"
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
	@echo "  helm-template        - Проверка рендера Helm-чарта (нужен helm)"
	@echo "  sync-chart-sql       - migrations/003 -> deploy/helm/cawo/files/ (для чарта)"
	@echo "  clean                - Удаление артефактов сборки"
	@echo "  clean-docker         - Очистка Docker контейнеров и сетей CAWO"
	@echo "  install              - Установка в GOPATH"
	@echo "  deps                 - Загрузка зависимостей"
	@echo "  fmt                  - Форматирование кода"
	@echo "  lint                 - Запуск линтера"
	@echo ""
	@echo "Docker:"
	@echo "  db-up                - PostgreSQL в Docker (compose), схема при первом запуске"
	@echo "  db-down              - Остановить контейнер БД"
	@echo "  db-reset             - compose down -v (сброс данных + схемы при следующем db-up)"
	@echo "  up                   - Полный локальный стек в контейнерах (postgres + server)"
	@echo "  up-k8s               - Стек + Kubernetes controller (profile k8s)"
	@echo "  down                 - Остановить и удалить compose-контейнеры"
	@echo "  logs                 - Поток логов compose"
	@echo "  docker-check         - Проверка установки Docker"
	@echo "  setup-docker         - Настройка прав Docker"
	@echo ""
	@echo "Пример использования:"
	@echo "  make docker-check setup-docker build-server run-executor"
	@echo ""

.PHONY: help
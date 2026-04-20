# go-cawo

Carbon-Aware Workload Orchestrator — API на Go, хранилище **только PostgreSQL**.

## Запуск в Docker Compose (одной командой)

Минимальный стек (PostgreSQL + API server + веб-панель):

```bash
docker compose up -d --build
# или
make up
```

Проверка:

```bash
docker compose ps
curl http://localhost:8080/api/v1/health
```

Панель (React SPA): `http://localhost:8080/web/app/` (редирект с `/dashboard`)

### Kubernetes controller в контейнере

Контроллер запускается отдельным compose-профилем `k8s` (нужен рабочий `~/.kube/config` на хосте):

```bash
docker compose --profile k8s up -d --build
# или
make up-k8s
```

## Веб-интерфейс (React + Vite)

Исходники: `web/ui/`. Сборка кладёт статику в `web/dist/` и вшивается в бинарник через `embed`.

```bash
cd web/ui
npm install
npm run dev
```

Dev-сервер Vite (`http://localhost:5173`) проксирует `/api` и `/metrics` на `http://127.0.0.1:8080` — сначала запустите `cawo-server`.

Продакшен-сборка:

```bash
make web-build
# или: cd web/ui && npm install && npm run build
```

## Сборка

```bash
make build-all
# или по отдельности:
make build-server    # npm-сборка UI + cawo-server
make build-server-go # только Go (нужен актуальный web/dist)
make build           # CLI cawo
```

## PostgreSQL в WSL (Ubuntu)

Сервис обычно ставится пакетом `postgresql`. Запуск и автозапуск:

```bash
sudo service postgresql start
# или
sudo systemctl start postgresql
```

Создать пользователя и БД (пример; подставь свои имена):

```bash
sudo -u postgres psql -c "CREATE USER cawo WITH PASSWORD 'твой_пароль';"
sudo -u postgres psql -c "CREATE DATABASE cawo OWNER cawo;"
```

Проверка подключения из WSL:

```bash
psql -h localhost -U cawo -d cawo
```

Схему таблиц при необходимости накатывай из `migrations/003_postgres_schema.sql` (на пустой БД в разработке).

## Запуск приложения

Скопируй `config.yaml.example` → `config.yaml` и/или используй `.env` (см. `.env.example`). Минимум для БД:

- `database.name` / `CAWO_DB_NAME`
- `database.user` / `CAWO_DB_USER`
- `CAWO_DB_PASSWORD` при необходимости

```bash
./bin/cawo-server --mock
```

Проверка API (нужны `curl` и `jq`):

```bash
./scripts/test-api.sh
```

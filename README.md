# go-cawo

Carbon-Aware Workload Orchestrator — API на Go, хранилище **только PostgreSQL**.

## Сборка

```bash
go build -o bin/cawo-server ./cmd/cawo-server
# опционально CLI
go build -o bin/cawo ./cmd/cawo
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
./scripts/test-iteration4.sh
```

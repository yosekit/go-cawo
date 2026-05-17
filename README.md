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

Панель (React SPA): `http://localhost:8080/dashboard/` (лендинг: `/`)

### Kubernetes (UI + controller) в Docker

На хосте `kubectl` ходит на API по `https://127.0.0.1:<port>`. **Внутри контейнера** `127.0.0.1` — это не ваш хост, поэтому без правки kubeconfig будет `connection refused` на `/api/v1/k8s/meta`.

1. Включите Kubernetes (Docker Desktop / kind / minikube) и проверьте: `kubectl get nodes`.
2. Сгенерируйте копию kubeconfig с `host.docker.internal` вместо `127.0.0.1` / `localhost`:

```bash
chmod +x scripts/kubeconfig-for-docker.sh
./scripts/kubeconfig-for-docker.sh
```

3. В `.env` задайте `CAWO_K8S_ENABLED=true` (и при необходимости `CAWO_K8S_NAMESPACE=cawo`).
4. Поднимите стек с профилем k8s:

```bash
docker compose --profile k8s up -d --build
# или
make up-k8s
```

Проверка: `curl -s http://localhost:8080/api/v1/k8s/meta` — `connected: true` (при задеплоенном CRD и namespace).

Скрипт выставляет для текущего кластера `insecure-skip-tls-verify: true` в `config.cawo-docker`.  
Если `kubectl`/YAML недостаточно (иногда `client-go` не применяет флаг), в `docker-compose` по умолчанию включено `CAWO_K8S_TLS_INSECURE=true` — сервер и контроллер тогда **явно** отключают проверку TLS для K8s API (только local dev, см. `pkg/k8sclient/tls.go`).

### Публичный demo (сервер, Helm, защита)

Краткий runbook: [deploy/DEMO.md](deploy/DEMO.md). Demo-авторизация (A+B): [deploy/DEMO-AUTH.md](deploy/DEMO-AUTH.md). Chart: `deploy/helm/cawo/` — API в кластере, опционально Ingress, внешняя БД, `CAWO_DEMO_API_KEY`, `server.kubernetes.*`, `controller.relaxNodeSelector`.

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

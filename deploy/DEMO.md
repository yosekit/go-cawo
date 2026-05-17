# Demo на реальном сервере (CAWO / go-cawo)

Краткий runbook: топология, Helm, защита, нагрузочные задачи, регионы в Kubernetes.

## 1. Топология

| Вариант | API | База | Примечание |
|--------|-----|------|------------|
| **A** | Pod в кластере, in-cluster kubeconfig | Postgres из chart или внешний Secret | Рекомендуется для demo: сервер получает `ServiceAccount` + RBAC на `CAWOJob` и `Pod` в namespace релиза. |
| **B** | VM / bare metal | Любой доступный PostgreSQL | Задайте `CAWO_KUBECONFIG` и `CAWO_K8S_ENABLED=true`. |

Внешняя БД без Postgres в chart: `server.enabled=true`, `postgres.enabled=false`, `server.externalDatabase.enabled=true` + `host` + `existingSecret` (ключи по умолчанию: `postgres-user`, `postgres-password`, `postgres-db`). Схему примените вручную (`deploy/helm/cawo/files/003_postgres_schema.sql` или миграции проекта).

## 2. Helm (пример single-node / kind)

```bash
helm upgrade --install cawo ./deploy/helm/cawo -n cawo --create-namespace \
  --set postgres.enabled=true \
  --set server.enabled=true \
  --set server.kubernetes.enabled=true \
  --set server.kubernetes.relaxNodeSelector=true \
  --set controller.relaxNodeSelector=true \
  --set carbon.mock=true
```

Проверки:

```bash
kubectl get crd cawojobs.cawo.io
kubectl -n cawo get deploy,pods
curl -sS "http://$(kubectl -n cawo get svc cawo-cawo-api -o jsonpath='{.spec.clusterIP}'):8080/api/v1/health"
```

Порт-форвард UI/API:

```bash
kubectl -n cawo port-forward svc/cawo-cawo-api 8080:8080
# панель: http://localhost:8080/dashboard/  (лендинг: /)
```

Имена сервисов зависят от имени релиза (`cawo` → `cawo-cawo-api` при `Chart.Name` cawo).

## 3. Ingress и TLS

В `values.yaml`: `server.ingress.enabled=true`, `server.ingress.host`, при TLS — `server.ingress.tls.enabled=true` и `server.ingress.tls.secretName` (например cert-manager). Рекомендуемые аннотации (nginx):

```yaml
server:
  ingress:
    annotations:
      nginx.ingress.kubernetes.io/proxy-body-size: "2m"
```

## 4. Защита demo

1. **Прокси** (nginx/Caddy): Basic Auth перед API.
2. **`CAWO_DEMO_API_KEY`** (env): для запросов к `/api/*` (кроме `GET /api/v1/docs`) и к `/metrics` нужен заголовок `X-Cawo-Demo-Key` или `Authorization: Bearer <ключ>`. В Helm: `server.demoApiKey.existingSecret` + ключ в Secret.
3. Сборка UI с тем же ключом для браузера: `VITE_DEMO_API_KEY=<ключ> npm run build` (или только Basic Auth на edge, без ключа в фронте).

## 5. Регионы и «несколько серверов»

- **Relax** (`CAWO_K8S_RELAX_NODE_SELECTOR=true` в server и `controller.relaxNodeSelector`): поды без `nodeSelector` по `cawo.io/region` — удобно для одной ноды; в UI всё равно виден **логический** регион планировщика (carbon).
- **Несколько worker-нод**: уберите relax, подпишите ноды: `kubectl label node <node> cawo.io/region=DE` (код зоны как у mock carbon / планировщика). См. `deploy/helm/cawo/templates/NOTES.txt`.

## 6. Нагрузочные mock-задачи

Через UI (Jobs → workload **CPU stress**) или вручную:

```bash
curl -sS -X POST "http://localhost:8080/api/v1/jobs" \
  -H "Content-Type: application/json" \
  -H "X-Cawo-Demo-Key: $KEY" \
  -d '{
    "name": "stress-demo",
    "type": "batch",
    "resources": { "cpu": 2, "ram_mb": 512, "disk_mb": 0 },
    "duration_minutes": 5,
    "container_image": "polinux/stress",
    "container_command": ["stress", "--cpu", "2", "--timeout", "300s"]
  }'
```

Перед демо прогрейте образ на нодах (`crictl pull` / заранее запустить sample pod). Ограничивайте CPU в `resources` и длительность, чтобы гости не перегрузили кластер.

## 7. Баннер в UI

Сборка с `VITE_DEMO_BANNER=true` показывает пояснение про demo и relax-режим.

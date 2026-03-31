#!/usr/bin/env bash
# Создаёт ConfigMap со схемой и (опционально) применяет Job миграции.
# Использование:
#   ./scripts/k8s-bootstrap-db.sh <namespace> [apply-job]
# Примеры:
#   ./scripts/k8s-bootstrap-db.sh cawo
#   ./scripts/k8s-bootstrap-db.sh cawo apply-job
#
# Перед этим: kubectl apply -n cawo -f deploy/kubernetes/postgres.yaml
# Повторный Job: kubectl -n cawo delete job cawo-db-migrate --ignore-not-found && ./scripts/k8s-bootstrap-db.sh cawo apply-job

set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
NS="${1:-cawo}"
ACTION="${2:-configmap-only}"
SQL="${ROOT}/migrations/003_postgres_schema.sql"

kubectl create configmap cawo-db-schema -n "$NS" \
  --from-file=003_postgres_schema.sql="$SQL" \
  --dry-run=client -o yaml | kubectl apply -f -

if [[ "$ACTION" == "apply-job" ]]; then
  kubectl apply -n "$NS" -f "${ROOT}/deploy/kubernetes/migration-job.yaml"
  echo "Отслеживание: kubectl logs -n $NS job/cawo-db-migrate -f"
fi

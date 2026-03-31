#!/usr/bin/env bash
# Установка/обновление чарта CAWO (CRD + контроллер).
# Использование:
#   ./scripts/helm-install-cawo.sh [namespace] [extra helm args...]
# Примеры:
#   ./scripts/helm-install-cawo.sh cawo
#   ./scripts/helm-install-cawo.sh cawo --set postgres.enabled=true
#   ./scripts/helm-install-cawo.sh cawo --set postgres.enabled=true --set server.enabled=true
#   ./scripts/helm-install-cawo.sh cawo --set controller.image.repository=ghcr.io/you/cawo-controller --set controller.image.tag=dev

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
NS="${1:-cawo}"
shift || true

exec helm upgrade --install cawo "${ROOT}/deploy/helm/cawo" \
  --namespace "$NS" \
  --create-namespace \
  "$@"

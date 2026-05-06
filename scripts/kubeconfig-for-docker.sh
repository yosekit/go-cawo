#!/usr/bin/env bash
# Генерирует ~/.kube/config.cawo-docker: API Kubernetes на хосте (127.0.0.1:PORT) заменяется
# на host.docker.internal:PORT, чтобы cawo-server / cawo-controller в Docker видели тот же кластер.
#
# Внутри контейнера 127.0.0.1 — это не хост, поэтому без этой копии будет connection refused.
#
# Использование:
#   ./scripts/kubeconfig-for-docker.sh
#   docker compose --profile k8s up -d
#
# После sed включаем insecure-skip-tls-verify для текущего кластера: сертификат API
# выдан на kubernetes/*.svc, а не на host.docker.internal (иначе x509).
#
# Только для локальной dev-копии $DST, не коммитьте её как боевой секрет.

set -euo pipefail
SRC="${KUBECONFIG:-$HOME/.kube/config}"
DST="${CAWO_KUBE_DOCKER_CONFIG:-$HOME/.kube/config.cawo-docker}"

if [[ ! -f "$SRC" ]]; then
  echo "Нет файла: $SRC" >&2
  exit 1
fi

# Заменяем типичные для Docker Desktop / local API адреса
sed -e 's#https://127.0.0.1:#https://host.docker.internal:#g' \
  -e 's#https://localhost:#https://host.docker.internal:#g' \
  "$SRC" > "$DST"

if command -v kubectl >/dev/null 2>&1; then
  cluster_name="$(KUBECONFIG="$DST" kubectl config view --minify -o jsonpath='{.contexts[0].context.cluster}' 2>/dev/null || true)"
  if [[ -n "${cluster_name}" ]]; then
    KUBECONFIG="$DST" kubectl config set-cluster "${cluster_name}" --insecure-skip-tls-verify=true >/dev/null
    echo "Для кластера «${cluster_name}» включён insecure-skip-tls-verify (норма для local + host.docker.internal)."
  else
    echo "Предупреждение: не удалось взять имя кластера из контекста; при x509 отредактируй $DST вручную." >&2
  fi
else
  echo "Предупреждение: kubectl не в PATH; при x509 добавь в cluster в $DST: insecure-skip-tls-verify: true" >&2
fi

echo "Записано: $DST"
echo "Проверь: grep -E 'server:.*host.docker.internal' $DST | head -3"

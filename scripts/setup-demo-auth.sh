#!/usr/bin/env bash
# Demo auth A+B: Kubernetes Secret (CAWO_DEMO_API_KEY) + nginx Basic Auth + proxy header.
#
# Использование (на сервере с nginx и kubectl/k3s):
#   sudo ./scripts/setup-demo-auth.sh
#   sudo ./scripts/setup-demo-auth.sh --user cawo --helm-upgrade
#
# Учётные данные: /root/cawo-demo-credentials.txt (chmod 600)

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
NS="${CAWO_NAMESPACE:-cawo}"
SECRET_NAME="${CAWO_DEMO_SECRET:-cawo-demo}"
HTPASSWD="/etc/nginx/.htpasswd-cawo"
NGINX_KEY_CONF="/etc/nginx/cawo-demo-api-key.conf"
CRED_FILE="/root/cawo-demo-credentials.txt"
BASIC_USER="cawo"
HELM_UPGRADE=false
TRAEFIK_IP=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --user) BASIC_USER="$2"; shift 2 ;;
    --helm-upgrade) HELM_UPGRADE=true; shift ;;
    --namespace) NS="$2"; shift 2 ;;
    -h|--help)
      echo "Usage: sudo $0 [--user NAME] [--helm-upgrade] [--namespace cawo]"
      exit 0
      ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

if [[ "$(id -u)" -ne 0 ]]; then
  echo "Запустите от root: sudo $0" >&2
  exit 1
fi

command -v openssl >/dev/null || { echo "openssl required" >&2; exit 1; }
command -v kubectl >/dev/null || { echo "kubectl required" >&2; exit 1; }

API_KEY="$(openssl rand -hex 24)"
BASIC_PASS="$(openssl rand -base64 18 | tr -d '/+=' | head -c 16)"

if ! command -v htpasswd >/dev/null; then
  apt-get update -qq && apt-get install -y -qq apache2-utils
fi

TRAEFIK_IP="$(kubectl -n kube-system get svc traefik -o jsonpath='{.spec.clusterIP}' 2>/dev/null || true)"
if [[ -z "$TRAEFIK_IP" ]]; then
  echo "Warning: Traefik ClusterIP не найден — обновите upstream в nginx вручную" >&2
  TRAEFIK_IP="10.43.13.191"
fi

echo "=== Kubernetes Secret: $SECRET_NAME (namespace $NS) ==="
kubectl create namespace "$NS" --dry-run=client -o yaml | kubectl apply -f -
kubectl -n "$NS" create secret generic "$SECRET_NAME" \
  --from-literal=demo-api-key="$API_KEY" \
  --dry-run=client -o yaml | kubectl apply -f -

if [[ "$HELM_UPGRADE" == true ]]; then
  echo "=== Helm upgrade (demo API key) ==="
  KUBECONFIG="${KUBECONFIG:-/etc/rancher/k3s/k3s.yaml}"
  helm upgrade --install cawo "$ROOT/deploy/helm/cawo" \
    --kubeconfig "$KUBECONFIG" \
    -n "$NS" \
    --reuse-values \
    -f "$ROOT/deploy/helm/cawo/values-demo-auth.yaml"
  kubectl -n "$NS" rollout restart deployment/cawo-cawo-api
  kubectl -n "$NS" rollout status deployment/cawo-cawo-api --timeout=120s
fi

echo "=== nginx Basic Auth + API key header ==="
htpasswd -cb "$HTPASSWD" "$BASIC_USER" "$BASIC_PASS"
chmod 640 "$HTPASSWD"
chown root:www-data "$HTPASSWD" 2>/dev/null || chmod 600 "$HTPASSWD"

cat >"$NGINX_KEY_CONF" <<EOF
# Сгенерировано setup-demo-auth.sh — не коммитить
set \$cawo_demo_api_key '$API_KEY';
EOF
chmod 640 "$NGINX_KEY_CONF"

SITE="/etc/nginx/sites-available/cawo.yosekit.ru"
if [[ -f "$SITE" ]]; then
  if ! grep -q 'auth_basic "CAWO Demo"' "$SITE"; then
    sed -i '/server_name cawo.yosekit.ru;/a\
\
    auth_basic "CAWO Demo";\
    auth_basic_user_file /etc/nginx/.htpasswd-cawo;\
    include /etc/nginx/cawo-demo-api-key.conf;' "$SITE"
  fi
  if ! grep -q 'X-Cawo-Demo-Key' "$SITE"; then
    sed -i '/proxy_set_header X-Forwarded-Proto/a\        proxy_set_header X-Cawo-Demo-Key $cawo_demo_api_key;' "$SITE"
  fi
  if grep -q 'upstream cawo_k8s_traefik' "$SITE" && grep -q "server 10.43" "$SITE"; then
    sed -i "s|server 10\\.43\\.[0-9]\\+\\.[0-9]\\+;|server ${TRAEFIK_IP};|" "$SITE"
  fi
  nginx -t
  systemctl reload nginx
else
  echo "Warning: $SITE не найден — скопируйте deploy/nginx/cawo.yosekit.ru.conf.example" >&2
fi

cat >"$CRED_FILE" <<EOF
# CAWO demo credentials — $(date -Iseconds)
# Не публикуйте. Передайте преподавателю по защищённому каналу.

URL:      https://cawo.yosekit.ru/
Панель:   https://cawo.yosekit.ru/dashboard/

--- Вход в браузере (nginx Basic Auth) ---
Логин:    $BASIC_USER
Пароль:   $BASIC_PASS

--- API (если вызываете curl без nginx, например port-forward) ---
Заголовок: X-Cawo-Demo-Key: $API_KEY
  или:     Authorization: Bearer $API_KEY

Kubernetes secret: $NS / $SECRET_NAME (key: demo-api-key)
EOF
chmod 600 "$CRED_FILE"

echo ""
echo "Готово. Учётные данные: $CRED_FILE"
echo "Передайте логин/пароль ($BASIC_USER) тем, кому нужен доступ к сайту."

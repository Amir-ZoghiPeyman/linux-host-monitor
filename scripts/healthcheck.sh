#!/usr/bin/env bash
set -euo pipefail

APP_SERVICE="linux-host-monitor"
PROXY_SERVICE="nginx"
HEALTH_URL="http://127.0.0.1/api/v1/health"

echo "==> Checking systemd service: ${APP_SERVICE}"
if systemctl is-active --quiet "${APP_SERVICE}"; then
  echo "OK: ${APP_SERVICE} is active"
else
  echo "FAIL: ${APP_SERVICE} is NOT active" >&2
  exit 1
fi

echo "==> Checking systemd service: ${PROXY_SERVICE}"
if systemctl is-active --quiet "${PROXY_SERVICE}"; then
  echo "OK: ${PROXY_SERVICE} is active"
else
  echo "FAIL: ${PROXY_SERVICE} is NOT active" >&2
  exit 1
fi

echo "==> Checking HTTP endpoint: ${HEALTH_URL}"
HTTP_CODE="$(curl -sS -o /dev/null -w '%{http_code}' --max-time 5 "${HEALTH_URL}")"
if [[ "${HTTP_CODE}" == "200" ]]; then
  echo "OK: ${HEALTH_URL} returned HTTP ${HTTP_CODE}"
else
  echo "FAIL: ${HEALTH_URL} returned HTTP ${HTTP_CODE}" >&2
  exit 1
fi

echo "==> All checks passed."

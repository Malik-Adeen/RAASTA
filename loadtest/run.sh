#!/usr/bin/env bash
# Usage: ./run.sh [smoke|demo|load|stress] [extra k6 args...]
#   BASE_URL (default http://localhost:8080), WS_URL, DURATION (demo profile) pass through.
# Starts InfluxDB + Grafana if needed, runs k6 in Docker, saves the summary in results/.
set -euo pipefail
cd "$(dirname "$0")"
PROFILE="${1:-smoke}"; shift || true
docker compose up -d influxdb grafana >/dev/null
for _ in $(seq 1 30); do curl -sf http://localhost:8086/ping >/dev/null && break; sleep 1; done
STAMP="$(date +%Y%m%d-%H%M%S)"
mkdir -p "$(dirname "$0")/results"
echo "k6 $PROFILE -> ${BASE_URL:-http://localhost:8080}   dashboard: http://localhost:3000"
docker compose run --rm -u "$(id -u):$(id -g)" \
  -e PROFILE="$PROFILE" \
  -e BASE_URL="${BASE_URL:-http://localhost:8080}" \
  ${WS_URL:+-e WS_URL="$WS_URL"} \
  ${DURATION:+-e DURATION="$DURATION"} \
  -e K6_WEB_DASHBOARD=false \
  k6 run --summary-export "results/summary-$PROFILE-$STAMP.json" "$@" main.js

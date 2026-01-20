#!/usr/bin/env bash
set -eu

BASE_URL=${BASE_URL:-http://localhost:8000}

if ! curl -sf "${BASE_URL}/health" >/dev/null; then
  echo "Health check failed at ${BASE_URL}"
  exit 1
fi

echo "Status before:"
curl -s "${BASE_URL}/status"

for i in {1..20}; do
  ts=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
  curl -s -X POST "${BASE_URL}/telemetry" \
    -H "Content-Type: application/json" \
    -d "{\"well_id\":\"well-1\",\"sensor\":\"pressure\",\"value\":${i},\"ts\":\"${ts}\"}" \
    >/dev/null
  sleep 0.05
 done

sleep 1

echo "Status after:"
curl -s "${BASE_URL}/status"
echo


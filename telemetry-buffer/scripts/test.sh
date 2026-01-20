#!/usr/bin/env sh
set -eu

BASE_URL=${BASE_URL:-http://localhost:8080}

if ! curl -sf "${BASE_URL}/health" >/dev/null; then
  echo "Health check failed at ${BASE_URL}"
  exit 1
fi

echo "Status before:"
curl -s "${BASE_URL}/status"

i=1
while [ "$i" -le 20 ]; do
  ts=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
  curl -s -w "ingest-${i} status=%{http_code}\n" -o /dev/null -X POST "${BASE_URL}/telemetry" \
    -H "Content-Type: application/json" \
    -d "{\"well_id\":\"well-1\",\"sensor\":\"pressure\",\"value\":${i},\"ts\":\"${ts}\"}" \
    || true
  i=$((i + 1))
  sleep 0.05
done

j=1
while [ "$j" -le 10 ]; do
  sleep 0.5
  status=$(curl -s "${BASE_URL}/status")
  echo "Status check: ${status}"
  j=$((j + 1))
done

echo "Status after:"
curl -s "${BASE_URL}/status"
echo

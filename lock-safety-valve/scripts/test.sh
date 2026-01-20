#!/usr/bin/env bash
set -eu

run_demo() {
  local base_url="$1"
  local label="$2"
  local well_id="well-1"
  local url="${base_url}/valves/${well_id}/close"

  echo "== ${label} =="
  echo "Health check: ${base_url}/health"
  curl -sf "${base_url}/health" >/dev/null

  echo "Sending 2 concurrent close requests to ${url}"
  {
    curl -s -w "request-1 status=%{http_code}\n" -o /dev/null -X POST "${url}" &
    curl -s -w "request-2 status=%{http_code}\n" -o /dev/null -X POST "${url}" &
    wait
  }
  echo "Expected: one 200 and one 409 when the lock is working."
  echo
}

# run_demo "http://localhost:8000" "Python (FastAPI)"
run_demo "http://localhost:8080" "Go"

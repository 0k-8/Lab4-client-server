#!/usr/bin/env bash
# Lab 4 - Device Registry API smoke test. Run the server before executing.
BASE_URL="${BASE_URL:-http://localhost:8080}"
PAYLOAD="$(cd "$(dirname "$0")" && pwd)/create-device.json"

echo "=== 1. POST /api/v1/devices (expect 201) ==="
curl -sS -i -X POST "$BASE_URL/api/v1/devices" -H "Content-Type: application/json" --data "@$PAYLOAD"

echo "=== 2. GET /api/v1/devices (expect 200) ==="
curl -sS -i "$BASE_URL/api/v1/devices"

echo "=== 3. GET /api/v1/devices/dev-001 (expect 200) ==="
curl -sS -i "$BASE_URL/api/v1/devices/dev-001"

echo "=== 4. GET /api/v1/devices/does-not-exist (expect 404) ==="
curl -sS -i "$BASE_URL/api/v1/devices/does-not-exist"

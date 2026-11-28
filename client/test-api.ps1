# Lab 4 - Device Registry API smoke test (PowerShell + curl.exe)
# Run the server first: cd server; go run .
# Optional: $env:BASE_URL = "http://localhost:9090"

$base = if ($env:BASE_URL) { $env:BASE_URL } else { "http://localhost:8080" }
$clientDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$payload = Join-Path $clientDir "create-device.json"

Write-Host "`n=== 1. POST /api/v1/devices (expect 201) ==="
curl.exe -sS -i -X POST "$base/api/v1/devices" -H "Content-Type: application/json" --data "@$payload"

Write-Host "`n=== 2. GET /api/v1/devices (expect 200) ==="
curl.exe -sS -i "$base/api/v1/devices"

Write-Host "`n=== 3. GET /api/v1/devices/dev-001 (expect 200) ==="
curl.exe -sS -i "$base/api/v1/devices/dev-001"

Write-Host "`n=== 4. GET /api/v1/devices/does-not-exist (expect 404) ==="
curl.exe -sS -i "$base/api/v1/devices/does-not-exist"

# Lab 4 — Chi Device Registry (Level 1 / Рівень 1 — Базовий)

## Scope

Basic level only: in-memory device registry with `GET`, `POST`, and `GET /{id}`.
No PUT/DELETE, filtering, CORS, recovery middleware, or structured error format (those are levels 2–3).

## Files

```
lab4/
  README.md                       (original task text — unchanged)
  IMPLEMENTATION.md               (this file)
  server/
    go.mod                        module device-registry
    main.go                       Chi router + HTTP server (:8080, PORT override)
    internal/domain/device.go     Device struct with JSON tags
    internal/repository/memory.go DeviceRepository + MemoryDeviceRepository (sync.RWMutex)
    internal/handler/devices.go   List / Create / GetByID handlers
  client/
    test-api.ps1                  PowerShell + curl.exe smoke test
    test-api.sh                   bash equivalent
    requests.http                 REST Client collection
    create-device.json            sample POST body
  web/
    index.html                    tiny fetch-based test page
```

## Run locally (Windows PowerShell)

Go 1.27.1's `link.exe`/`asm.exe` are blocked by Windows Application Control on this
machine, so use the working Go 1.24.6 toolchain:

```powershell
$env:GOTOOLCHAIN = 'go1.24.6'
cd C:\Users\denys\Downloads\lab4\server
go mod tidy
go build ./...
go run .                    # listens on :8080; override with $env:PORT
```

Optional override: `$env:PORT = '9090'`.

Client side (server must be running):

```powershell
& C:\Users\denys\Downloads\lab4\client\test-api.ps1
```

Open `web/index.html` in a browser for the fetch-based demo page.

## Behaviour

- `GET /api/v1/devices` → `200 OK`, JSON array (empty array when no devices).
- `POST /api/v1/devices` → validates `name`, `ip_address`, `type` (400 on missing/invalid JSON),
  generates a unique ID (`dev-001`, `dev-002`, ... via `atomic.Uint64`), defaults `status` to
  `offline`, sets `updated_at = time.Now().UTC()`, returns `201 Created` with the new device.
- `GET /api/v1/devices/{id}` → `200 OK` with the device, or `404 Not Found` JSON if absent.
- Repository uses `sync.RWMutex`: `RLock` for `GetAll`/`GetByID`, `Lock` for `Create`.
  All responses are JSON with `Content-Type: application/json`.

## Verification (actually executed)

```
$env:GOTOOLCHAIN='go1.24.6'; go mod tidy   -> exit 0
$env:GOTOOLCHAIN='go1.24.6'; go build ./... -> exit 0, no output
gofmt -l .                                  -> (no files listed)
```

Server was started with `go run .` (log: `2026/11/28 23:13:49 Device Registry API listening on :8080`)
and stopped after testing (port 8080 free again).

Actual `curl.exe` outputs from `client\test-api.ps1`:

```text
=== 1. POST /api/v1/devices (expect 201) ===
HTTP/1.1 201 Created
Content-Type: application/json
Date: Sat, 28 Nov 2026 21:13:50 GMT
Content-Length: 152

{"id":"dev-001","name":"Main Thermal Sensor","ip_address":"192.168.1.50","type":"sensor","status":"online","updated_at":"2026-11-28T21:13:50.0690232Z"}

=== 2. GET /api/v1/devices (expect 200) ===
HTTP/1.1 200 OK
Content-Type: application/json
Date: Sat, 28 Nov 2026 21:13:50 GMT
Content-Length: 154

[{"id":"dev-001","name":"Main Thermal Sensor","ip_address":"192.168.1.50","type":"sensor","status":"online","updated_at":"2026-11-28T21:13:50.0690232Z"}]

=== 3. GET /api/v1/devices/dev-001 (expect 200) ===
HTTP/1.1 200 OK
Content-Type: application/json
Date: Sat, 28 Nov 2026 21:13:50 GMT
Content-Length: 152

{"id":"dev-001","name":"Main Thermal Sensor","ip_address":"192.168.1.50","type":"sensor","status":"online","updated_at":"2026-11-28T21:13:50.0690232Z"}

=== 4. GET /api/v1/devices/does-not-exist (expect 404) ===
HTTP/1.1 404 Not Found
Content-Type: application/json
Date: Sat, 28 Nov 2026 21:13:50 GMT
Content-Length: 48

{"error":"device \"does-not-exist\" not found"}
```

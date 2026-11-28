# Звіт: Практична робота № 4

**Предмет:** Розробка застосуквань клієнт-серверної архітектури  
**Тема:** Побудова REST API з використанням маршрутизатора Chi  
**Репозиторій:** `Lab4-client-server`  
**Виконано:** Рівень 1 (базовий). Рівні 2–3 не виконувалися.

## 1. Що зроблено

Реалізовано REST API для реєстру пристроїв на Go з шаруватою структурою
(`domain` → `repository` → `handler`) і потокобезпечним in-memory сховищем
на `sync.RWMutex`. Демо-сторінка з `web/` роздається тим самим сервером
за адресою `/web/`, тому запити до API працюють same-origin (без CORS-проксі).

| Маршрут | Опис |
|---|---|
| `POST /api/v1/devices` | Створення пристрою |
| `GET /api/v1/devices` | Список пристроїв |
| `GET /api/v1/devices/{id}` | Отримання пристрою за ID |
| `GET /web/` | Демо-сторінка (кнопки + вивід відповідей) |

## 2. Структура

```text
lab4/
├── server/           # Go-модуль device-registry
│   ├── main.go       # chi-роутер, маршрути /api/v1/devices і /web/*
│   └── internal/
│       ├── domain/device.go
│       ├── handler/devices.go
│       └── repository/memory.go
├── client/           # requests.http, JSON-приклад, test-api.ps1 / .sh
└── web/index.html    # демо-сторінка
```

## 3. Запуск

```powershell
cd server
$env:GOTOOLCHAIN = 'go1.24.6'
go run .
```

Демо: <http://localhost:8080/web/>. Порт змінюється через `PORT`.

## 4. Перевірка (фактичні результати)

- `gofmt -l .` — чисто; `go build ./...` — exit 0.
- `POST /api/v1/devices` → **201**, `GET /api/v1/devices` → **200**,
  `GET /api/v1/devices/dev-001` → **200**, неіснуючий ID → **404**.
- `GET /web/` → **200**; `GET /api/v1/devices` → **200** після додання статичної роздачі.

## 5. Примітки

Go 1.27.1 у цьому середовищі блокується Windows Application Control
(`link.exe`/`asm.exe`), тому збірки виконувалися з `GOTOOLCHAIN=go1.24.6`.

Повний текст завдання (усі рівні) збережено в [ASSIGNMENT.md](ASSIGNMENT.md).
Детальніші нотатки — у [IMPLEMENTATION.md](IMPLEMENTATION.md).

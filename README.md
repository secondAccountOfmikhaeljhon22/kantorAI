# kantorAI

Template REST API berbasis Go dengan pendekatan **Clean Architecture**. Hanya pakai standard library (tanpa dependency eksternal).

## Struktur folder

```
kantorAI/
├── cmd/api/main.go                  # entry point + composition root (merakit semua lapisan)
├── internal/
│   ├── config/                      # konfigurasi dari environment variable
│   ├── domain/                      # entity + interface (kontrak) — inti, tidak bergantung ke mana pun
│   ├── repository/                  # implementasi akses data / dependency eksternal
│   ├── service/                     # logika bisnis (use case)
│   └── delivery/http/
│       ├── handler/                 # controller REST
│       ├── middleware/              # logger, recoverer
│       └── router/                  # daftar route
└── pkg/response/                    # helper format respons JSON standar
```

### Arah dependency

```
handler ──▶ domain.HealthService ◀── service ──▶ domain.HealthRepository ◀── repository
```

Semua lapisan bergantung pada **interface di `domain`**, bukan pada implementasi lapisan lain. Implementasi dirakit di `cmd/api/main.go`, jadi setiap lapisan bisa diganti atau di-mock saat test.

## Menjalankan

```bash
go run ./cmd/api
curl http://localhost:8080/api/v1/health
```

Contoh respons:

```json
{
  "success": true,
  "message": "service healthy",
  "data": {
    "status": "up",
    "app": "kantorAI",
    "version": "0.1.0",
    "uptime": "12s",
    "timestamp": "2026-12-10T01:00:00Z",
    "components": []
  }
}
```

Respons `200` jika semua komponen `up`, `503` jika ada yang `down`.

## Konfigurasi (env)

| Variabel | Default |
|---|---|
| `APP_NAME` | `kantorAI` |
| `APP_VERSION` | `0.1.0` |
| `APP_ENV` | `development` |
| `HTTP_PORT` | `8080` |
| `HEALTH_CHECK_TIMEOUT` | `3s` |
| `SHUTDOWN_TIMEOUT` | `10s` |

## Menambah komponen yang dicek health

Apa pun yang punya method `PingContext(ctx) error` (misalnya `*sql.DB`) bisa didaftarkan di `cmd/api/main.go`:

```go
healthRepo := repository.NewHealthRepository(map[string]repository.Pinger{
    "database": db,
})
```

## Menambah fitur baru (pola yang sama)

1. `internal/domain/<fitur>.go`: entity + interface `Repository` & `Service`
2. `internal/repository/<fitur>_repository.go`: implementasi repository
3. `internal/service/<fitur>_service.go`: implementasi service
4. `internal/delivery/http/handler/<fitur>_handler.go`: controller
5. Daftarkan route di `internal/delivery/http/router/router.go` dan rakit di `cmd/api/main.go`

## Test

```bash
go test ./...
```

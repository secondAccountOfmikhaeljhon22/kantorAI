# kantorAI

Template REST API berbasis Go dengan pendekatan **Clean Architecture** dan PostgreSQL.

- **Query based**: semua query ditulis manual (SQL) di lapisan repository memakai `database/sql` + driver `pgx`. Repository adalah satu-satunya pengendali akses data.
- **GORM hanya untuk migrasi** (`AutoMigrate`), tidak dipakai untuk query aplikasi.

## Struktur folder

```
kantorAI/
├── cmd/
│   ├── api/main.go                  # entry point API + composition root (merakit semua lapisan)
│   └── migrate/main.go              # command migrasi skema (GORM)
├── internal/
│   ├── config/                      # konfigurasi dari environment variable (termasuk DB)
│   ├── domain/                      # entity + interface (kontrak), inti yang tidak bergantung ke lapisan lain
│   ├── repository/                  # query SQL ke database (pengendali data) + helper transaksi
│   ├── service/                     # logika bisnis (use case)
│   ├── migration/                   # model skema + runner migrasi GORM
│   ├── infrastructure/database/     # koneksi pool PostgreSQL (database/sql + pgx)
│   └── delivery/http/
│       ├── handler/                 # controller REST
│       ├── middleware/              # logger, recoverer
│       └── router/                  # daftar route
├── pkg/response/                    # helper format respons JSON standar
├── docker-compose.yml               # PostgreSQL untuk development
└── .env.example
```

### Arah dependency

```
handler ──▶ domain.XxxService ◀── service ──▶ domain.XxxRepository ◀── repository ──▶ *sql.DB
                                     └──────▶ domain.Transactor ◀──── repository.TxManager
```

Semua lapisan bergantung pada **interface di `domain`**, bukan pada implementasi lapisan lain. Implementasi dirakit di `cmd/api/main.go`, jadi setiap lapisan bisa diganti atau di-mock saat test.

## Setup pertama kali

```bash
go mod tidy                 # unduh pgx, gorm, gorm postgres driver
cp .env.example .env        # sesuaikan bila perlu
docker compose up -d        # jalankan PostgreSQL (atau pakai PostgreSQL lokal)
```

Aplikasi membaca konfigurasi dari environment variable. Untuk memuat `.env` di shell:

```bash
set -a; source .env; set +a
```

## Menjalankan

```bash
go run ./cmd/migrate        # migrasi skema (GORM AutoMigrate)
go run ./cmd/api            # jalankan API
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
    "components": [{ "name": "database", "status": "up" }]
  }
}
```

Respons `200` jika semua komponen `up`, `503` jika ada yang `down` (misalnya database mati).

## Konfigurasi (env)

| Variabel | Default |
|---|---|
| `APP_NAME` | `kantorAI` |
| `APP_VERSION` | `0.1.0` |
| `APP_ENV` | `development` |
| `HTTP_PORT` | `8080` |
| `HEALTH_CHECK_TIMEOUT` | `3s` |
| `SHUTDOWN_TIMEOUT` | `10s` |
| `DB_HOST` | `localhost` |
| `DB_PORT` | `5432` |
| `DB_USER` | `postgres` |
| `DB_PASSWORD` | `postgres` |
| `DB_NAME` | `kantorai` |
| `DB_SSLMODE` | `disable` |
| `DB_TIMEZONE` | `Asia/Jakarta` |
| `DB_MAX_OPEN_CONNS` | `25` |
| `DB_MAX_IDLE_CONNS` | `10` |
| `DB_CONN_MAX_LIFETIME` | `30m` |
| `DB_CONN_MAX_IDLE_TIME` | `5m` |
| `DB_CONNECT_TIMEOUT` | `5s` |
| `DB_AUTO_MIGRATE` | `false` (jika `true`, migrasi jalan saat API start) |

## Migrasi (GORM)

1. Buat struct skema di `internal/migration/models.go` (contoh ada di komentar file itu).
2. Daftarkan di `Models()`, urut dari tabel induk ke tabel anak.
3. Jalankan `go run ./cmd/migrate`.

Struct migrasi hanya untuk definisi tabel, **bukan** entity domain. Entity tetap di `internal/domain`.

## Menulis repository (query based)

```go
type userRepository struct{ db *sql.DB }

func NewUserRepository(db *sql.DB) domain.UserRepository { return &userRepository{db: db} }

func (r *userRepository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
    var u domain.User
    err := repository.Conn(ctx, r.db).QueryRowContext(ctx,
        `SELECT id, name, email FROM users WHERE id = $1`, id,
    ).Scan(&u.ID, &u.Name, &u.Email)
    if errors.Is(err, sql.ErrNoRows) {
        return nil, domain.ErrNotFound
    }
    return &u, err
}
```

`repository.Conn(ctx, r.db)` otomatis memakai transaksi bila service sedang di dalam `WithTx`.

### Transaksi dari service

```go
err := s.tx.WithTx(ctx, func(ctx context.Context) error {
    if err := s.userRepo.Create(ctx, u); err != nil {
        return err // rollback
    }
    return s.profileRepo.Create(ctx, p) // commit jika nil
})
```

Rakit di `main.go`: `txManager := repository.NewTxManager(db)` lalu berikan ke service sebagai `domain.Transactor`.

## Menambah fitur baru (pola yang sama)

1. `internal/domain/<fitur>.go`: entity + interface `Repository` & `Service`
2. `internal/migration/models.go`: skema tabel, lalu `go run ./cmd/migrate`
3. `internal/repository/<fitur>_repository.go`: query SQL
4. `internal/service/<fitur>_service.go`: logika bisnis
5. `internal/delivery/http/handler/<fitur>_handler.go`: controller
6. Daftarkan route di `internal/delivery/http/router/router.go` dan rakit di `cmd/api/main.go`

## Test

```bash
go test ./...
```

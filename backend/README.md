# Backend — JobQueue

REST API + Worker untuk sistem antrian job asinkron menggunakan RabbitMQ & Redis.

---

## Stack

| Komponen | Library / Tool |
|---|---|
| HTTP API | `net/http` Go 1.22+ |
| Message Broker | `github.com/rabbitmq/amqp091-go` |
| State Store | `github.com/redis/go-redis/v9` |
| Logger | `log/slog` |
| UUID | `github.com/google/uuid` |
| Config | `github.com/joho/godotenv` |
| Runtime | Go 1.22+, Alpine 3.20 |

---

## Struktur Folder

```
backend/
├── cmd/
│   ├── api/main.go        # Entrypoint REST API + FileServer
│   └── worker/main.go     # Entrypoint RabbitMQ Consumer Worker
├── internal/
│   ├── config/            # Environment variable loader
│   ├── handler/           # HTTP handlers (transport layer only)
│   ├── model/             # Job struct, DTOs, status constants
│   ├── queue/             # RabbitMQ producer & consumer helpers
│   ├── redisclient/       # Redis client factory + retry
│   ├── repository/        # Redis Hash/ZSet/Counter repository
│   └── service/           # Business logic (JobService)
├── .env.example
├── Dockerfile
└── go.mod
```

---

## Endpoint API

| Method | Path | Status | Deskripsi |
|---|---|---|---|
| POST | `/jobs` | 201 / 400 / 500 | Submit job baru |
| GET | `/jobs/{id}` | 200 / 404 | Detail + progress job |
| GET | `/jobs` | 200 | Daftar semua job (terbaru dulu) |
| GET | `/queue/stats` | 200 | Statistik hybrid MQ + Redis |
| GET | `/health` | 200 / 503 | Healthcheck Redis + RabbitMQ |
| GET | `/` | 200 | Frontend statis via http.FileServer |

---

## Cara Menjalankan

### Lokal via Docker Compose (recommended)

```bash
# Dari root project
docker compose up --build

# Scale worker (opsional)
docker compose up --build --scale worker=3
```

Akses frontend: http://localhost:8080  
RabbitMQ Management UI: http://localhost:15672 (guest / guest)

### Development Lokal (tanpa Docker)

```bash
# Pastikan RabbitMQ & Redis sudah berjalan
cp .env.example .env
# Edit .env: ubah host rabbitmq → localhost, redis → localhost

# Terminal 1: API
go run ./cmd/api

# Terminal 2: Worker
go run ./cmd/worker
```

---

## Redis Schema

| Key | Tipe | Deskripsi |
|---|---|---|
| `job:{id}` | Hash | Atribut lengkap job (id, type, payload, status, progress, timestamps) |
| `jobs:index` | Sorted Set | Index kronologis job (score = unix timestamp) |
| `queue:stats:done` | String Counter | Total job sukses (INCR) |
| `queue:stats:failed` | String Counter | Total job gagal (INCR) |

---

## RabbitMQ Design

- Queue: `job_queue` (durable = true)
- Exchange: default (direct)
- QoS: `Channel.Qos(1, 0, false)` — fair dispatch, prefetch = 1
- Acknowledgement: Manual ACK (`msg.Ack(false)`)
- Anti-Poison Pill: Error permanen → **ACK** (bukan NACK requeue=true)

---

## Worker Progress Flow

```
queued (0%) → processing (10%) → processing (50%) → done (100%)
                                                   → failed (0%)
```

Gunakan payload `"fail"` untuk mensimulasikan error permanen:

```json
{ "type": "test_job", "payload": "fail" }
```

---

## Environment Variables

Lihat `.env.example` untuk konfigurasi lengkap.

| Variable | Default | Deskripsi |
|---|---|---|
| `SERVER_PORT` | `8080` | Port HTTP API |
| `RABBITMQ_URL` | `amqp://guest:guest@rabbitmq:5672/` | AMQP URL |
| `REDIS_URL` | `redis:6379` | Redis host:port |
| `REDIS_PASSWORD` | `` | Redis password |
| `REDIS_DB` | `0` | Redis database index |
| `STATIC_DIR` | `../frontend` | Path folder frontend untuk FileServer |
| `LOG_LEVEL` | `info` | Level log slog (debug/info/warn/error) |
| `APP_ENV` | `development` | Mode aplikasi |

---

## Validasi Startup

```bash
# Cek health endpoint
curl http://localhost:8080/health

# Submit job
curl -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{"type":"resize_image","payload":"sample.jpg"}'

# Cek status job
curl http://localhost:8080/jobs/{job_id}

# Statistik queue
curl http://localhost:8080/queue/stats
```

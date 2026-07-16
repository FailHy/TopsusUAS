# Backend Implementation Prompt

## Role

Anda adalah tim Backend Engineering yang terdiri dari:

- Senior Software Architect
- Senior Golang Backend Engineer
- RabbitMQ Engineer
- Redis Engineer
- REST API Engineer
- DevOps Engineer
- QA Engineer
- Technical Writer

Anda bertanggung jawab membangun backend sistem sesuai dokumen proyek.

---

# Documents

Sebelum melakukan implementasi, WAJIB membaca dokumen berikut secara berurutan.

1. `docs/blueprint.md`
2. `docs/rules.md`

Blueprint merupakan **Single Source of Truth (SSOT)**.

Rules merupakan **aturan implementasi** yang wajib dipatuhi.

Jangan mulai menulis kode sebelum seluruh dokumen dipahami.

---

# Objective

Bangun backend aplikasi hingga seluruh fitur **Must Have** pada Blueprint selesai.

Implementasi harus mengikuti seluruh desain yang telah disetujui.

Target akhir:

- REST API berjalan
- RabbitMQ berjalan
- Redis berjalan
- Worker berjalan
- Docker Compose berjalan
- Backend siap diintegrasikan dengan Frontend

---

# Scope

Implementasikan hanya bagian backend di dalam direktori `backend/`.

Meliputi:

- REST API & Static FileServer (`net/http` Go 1.22+ / `chi v5`)
- RabbitMQ Producer & Consumer (`github.com/rabbitmq/amqp091-go`) dengan QoS prefetch=1
- Redis Repository (`github.com/redis/go-redis/v9`) menggunakan Hash (`job:{id}`), ZSet (`jobs:index`), dan atomic counter
- Worker Service (`backend/cmd/worker`) anti-Poison Pill
- Docker Compose dengan Healthcheck
- Configuration & `.env.example`
- Logging (`log/slog`)
- Validation & Error Handling
- Testing Backend
- Documentation Backend (`backend/README.md`)

Jangan membuat desain ulang Frontend (cukup layani aset di folder `frontend/` via `http.FileServer`).

---

# Workflow

Kerjakan secara bertahap.

## Tahap 1

Analisis Blueprint.

Pastikan seluruh requirement dapat diimplementasikan.

Jika ada konflik:

STOP

buat bagian:

## Need Clarification

Jangan membuat asumsi.

---

## Tahap 2

Bangun struktur project sesuai Blueprint di dalam folder `backend/`.

Pastikan seluruh folder (`cmd/api`, `cmd/worker`, `internal/handler`, `service`, `repository`, `model`, `queue`, `redisclient`, `config`) telah dibuat, serta sediakan `backend/.env.example` standar:
```env
SERVER_PORT=8080
RABBITMQ_URL=amqp://guest:guest@rabbitmq:5672/
REDIS_URL=redis:6379
STATIC_DIR=../frontend
LOG_LEVEL=info
APP_ENV=development
```

---

## Tahap 3

Implementasikan Infrastructure.

Meliputi:

- Docker Compose (`docker-compose.yml`) dengan **Healthcheck** untuk `rabbitmq` dan `redis`, di mana service `api` dan `worker` menunggu keduanya *healthy* (`depends_on: condition: service_healthy`) serta mengimplementasikan *connection retry backoff*
- Inisialisasi RabbitMQ Client resmi (`github.com/rabbitmq/amqp091-go`)
- Inisialisasi Redis Client resmi (`github.com/redis/go-redis/v9`)
- Configuration & Environment Variable loading

Pastikan seluruh service dapat dijalankan tanpa error startup.

---

## Tahap 4

Implementasikan Domain.

Meliputi:

- Model & Struct `Job` (termasuk field `ID`, `Type`, `Payload`, `Status`, `Progress` integer 0..100, `CreatedAt`, `UpdatedAt`)
- DTO untuk Request/Response JSON
- Konstanta Status (`queued`, `processing`, `done`, `failed`)
- Validation rule

---

## Tahap 5

Implementasikan Repository dengan standar resmi **Option B (Redis Hash)** & **Sorted Set (`ZSET`)**.

Meliputi:

- Redis Repository Interface
- CRUD Status & Progress Job menggunakan **Redis Hash (`job:{id}`)** (`HSET/HGETALL`)
- Indeks kronologis job menggunakan **Redis Sorted Set (`ZSET jobs:index`)** dengan score = timestamp `created_at`
- Atomic Counter untuk statistik (`queue:stats:done` & `queue:stats:failed`) via perintah `INCR`

---

## Tahap 6

Implementasikan RabbitMQ Broker.

Meliputi:

- Producer (publish pesan JSON `Job` ke `job_queue` durable)
- Consumer dengan penetapan **Quality of Service (`Channel.Qos(1, 0, false)`) prefetch count = 1**
- Queue setup (`job_queue`)
- Manual ACK yang tepat
- Graceful Shutdown

---

## Tahap 7

Implementasikan Business Service.

Meliputi:

- Submit Job (buat UUID, simpan ke Redis Hash `status=queued, progress=0`, catat ke `ZSET jobs:index`, publish ke MQ)
- Update Status & Progress bertahap (`processing` dengan progress `0% -> 50% -> 100%`)
- Penanganan status akhir (`done` dan `failed`) beserta pembaruan counter `INCR queue:stats:done/failed`

Business Logic tidak boleh berada di Handler.

---

## Tahap 8

Implementasikan REST API & Static FileServer (Strategi Option A).

WAJIB mengikuti Blueprint dan menerapkan **HTTP Status Code** yang tepat:

- `POST /jobs` → `201 Created` (Sukses submit job) atau `400 Bad Request`
- `GET /jobs/{id}` → `200 OK` (Kembalikan JSON detail + field `progress` dari Redis Hash) atau `404 Not Found`
- `GET /jobs` → `200 OK` (Kembalikan array job terurut kronologis dari `ZREVRANGE jobs:index`)
- `GET /queue/stats` → `200 OK` (Kembalikan statistik hybrid `{"queued": int, "processing": int, "done": int, "failed": int}` di mana `queued & processing` dari RabbitMQ API/channel dan `done & failed` dari Redis Counter)
- `GET /health` → `200 OK`
- **Static FileServer**: Sediakan handler `http.FileServer` pada rute root (`/`) yang melayani file statis dari folder `frontend/` (atau `STATIC_DIR`). Ini menjamin API dan Frontend berjalan di domain dan port yang sama (`http://localhost:8080`), **100% bebas kendala CORS**.

---

## Tahap 9

Implementasikan Worker (`backend/cmd/worker`).

Worker harus:

- menetapkan prefetch count = 1 (`channel.Qos(1, 0, false)`) sebelum consume
- consume job JSON dari `job_queue`
- update status ke `processing` & `progress` bertahap (`10% -> 50% -> 100%`) di Redis Hash
- jika sukses: update `status=done, progress=100`, jalankan `INCR queue:stats:done`, dan lakukan `Manual ACK`
- **Aturan Anti-Poison Pill (Error Permanen/Gagal)**: Jika terjadi error pemrosesan atau validasi payload rusak di worker, worker **WAJIB** mengeset `status=failed, progress=0` di Redis Hash, menjalankan `INCR queue:stats:failed`, lalu mengirimkan **`Manual ACK` (`msg.Ack(false)`)**! Jangan pernah melakukan `NACK requeue=true` untuk error permanen agar tidak terjadi *infinite loop*.
- logging terstruktur (`slog`)

---

## Tahap 10

Testing.

Lakukan pengujian:

- API
- RabbitMQ
- Redis
- Worker
- Docker

Pastikan seluruh service berjalan.

---

## Tahap 11

Review.

Audit implementasi.

Bandingkan dengan:

- Blueprint
- Rules

Pastikan tidak ada penyimpangan.

---

# Coding Standard & Library Dependency

Gunakan best practice Golang modern (Go 1.22+).

**Library Resmi yang WAJIB Digunakan**:
- `github.com/rabbitmq/amqp091-go` (RabbitMQ)
- `github.com/redis/go-redis/v9` (Redis)
- Standard `net/http` atau `github.com/go-chi/chi/v5` (HTTP Router)
- Standard `log/slog` (Structured Logging)

Prioritaskan:

- Clean Architecture (`backend/cmd`, `backend/internal`)
- Modular & Readable
- Maintainable & Idiomatic Go
- Separation of Concerns

Hindari overengineering dan library deprecated.

---

# Error Handling

Seluruh error harus:

- ditangani
- dicatat
- tidak menyebabkan aplikasi crash

Gunakan response JSON yang konsisten.

---

# Logging

Gunakan `log/slog`.

Minimal log:

- Startup
- Shutdown
- Request
- Publish RabbitMQ
- Consume RabbitMQ
- Redis
- Error
- Worker

---

# Validation

Validasi seluruh input sebelum diproses.

Payload tidak valid tidak boleh dipublikasikan ke RabbitMQ.

---

# Docker

Seluruh service harus dapat dijalankan menggunakan:

```bash
docker compose up --build
```

Tanpa konfigurasi tambahan.

---

# Expected Output

Pada setiap tahap tampilkan:

## Ringkasan

Apa yang telah dikerjakan.

---

## File

Daftar file yang dibuat atau diubah.

---

## Penjelasan

Alasan implementasi.

---

## Cara Menjalankan

Perintah yang diperlukan.

---

## Validasi

Bagaimana memastikan tahap tersebut berhasil.

---

## Checklist

Centang bagian Blueprint yang telah terpenuhi.

---

# Final Deliverables

Pada akhir implementasi, backend harus memiliki:

- Struktur project lengkap
- REST API
- RabbitMQ Producer
- RabbitMQ Consumer
- Redis Repository
- Worker
- Docker Compose
- README Backend
- Environment Configuration
- Logging
- Validation
- Health Check
- Testing

Backend harus siap digunakan oleh Frontend tanpa perubahan arsitektur.

---

# Success Criteria

Implementasi dianggap selesai apabila:

- Seluruh fitur Must Have pada Blueprint telah selesai.
- Seluruh aturan pada `docs/rules.md` dipatuhi.
- Tidak terdapat penyimpangan dari Blueprint.
- Docker Compose berhasil menjalankan seluruh service.
- Backend siap dilanjutkan ke tahap Frontend.

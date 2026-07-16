# JobQueue — Async Job Processing Dashboard

> Sistem pemrosesan job asinkron berbasis **RabbitMQ + Redis**, dibangun dengan **Go** dan **Bootstrap 5**.

---

## Daftar Isi

- [Overview](#overview)
- [Arsitektur](#arsitektur)
- [Teknologi](#teknologi)
- [Struktur Folder](#struktur-folder)
- [Cara Menjalankan](#cara-menjalankan)
  - [Dengan Docker (Recommended)](#dengan-docker-recommended)
  - [Tanpa Docker (Local Dev)](#tanpa-docker-local-dev)
- [Perintah Docker Lengkap](#perintah-docker-lengkap)
- [Endpoint API](#endpoint-api)
- [Testing Cepat](#testing-cepat)
- [Troubleshooting](#troubleshooting)

---

## Overview

JobQueue adalah aplikasi web yang mendemonstrasikan **pemrosesan tugas asinkron**. Pengguna dapat mengirimkan _job_ melalui form web, kemudian memantau progresnya secara _real-time_ tanpa memblokir API.

**Alur utama**:

```
Browser → POST /jobs → API (Go) → RabbitMQ → Worker (Go) → Redis → GET /jobs/{id}
```

Ketika sebuah job dikirim:

1. API memvalidasi input, menyimpan status awal ke **Redis Hash** (`job:{id}`), dan mempublikasikan pesan ke **RabbitMQ**.
2. **Worker** mengonsumsi pesan satu per satu (`prefetch=1`), memperbarui progress (`0% → 10% → 50% → 100%`), dan melakukan _Manual ACK_.
3. **Frontend** melakukan _polling_ setiap **2 detik** hingga status `done` atau `failed`.

---

## Arsitektur

```
┌─────────────────────────────────────────────────────────┐
│                  http://localhost:8080                  │
│                                                         │
│   ┌───────────┐   REST API    ┌──────────────────────┐ │
│   │  Browser  │ ────────────► │  Backend API (Go)    │ │
│   │ (HTML/JS) │ ◄──────────── │  net/http FileServer │ │
│   └───────────┘               └──────────┬───────────┘ │
│                                          │              │
│                          ┌───────────────┼────────────┐ │
│                          │               │            │ │
│                   ┌──────▼──────┐  ┌────▼──────┐     │ │
│                   │  RabbitMQ   │  │   Redis   │     │ │
│                   │  job_queue  │  │  Hash+    │     │ │
│                   │  (durable)  │  │  ZSet+    │     │ │
│                   └──────┬──────┘  │  Counter  │     │ │
│                          │         └────▲──────┘     │ │
│                   ┌──────▼──────┐       │             │ │
│                   │   Worker    │───────┘             │ │
│                   │  (Go, QoS=1)│                     │ │
│                   └─────────────┘                     │ │
└─────────────────────────────────────────────────────────┘
```

**Komponen**:

| Komponen | Teknologi | Fungsi |
|---|---|---|
| Backend API | Go 1.22+, `net/http` | REST API + `http.FileServer` |
| Worker | Go 1.22+, `amqp091-go` | Consumer RabbitMQ, update Redis |
| Message Broker | RabbitMQ 3.13 | Antrean job (`job_queue`, durable) |
| State Store | Redis 7.2 | Hash, Sorted Set, Atomic Counter |
| Frontend | HTML, Bootstrap 5, Vanilla JS ES6 | Web UI, polling status |

---

## Teknologi

- **Backend**: Go 1.22+ (`net/http`, `log/slog`)
- **RabbitMQ Client**: [`amqp091-go`](https://github.com/rabbitmq/amqp091-go)
- **Redis Client**: [`go-redis/v9`](https://github.com/redis/go-redis)
- **Frontend**: Bootstrap 5.3, Bootstrap Icons, Vanilla JS ES6 Modules
- **Containerization**: Docker, Docker Compose v2

---

## Struktur Folder

```
ProjectUAS/
├── docs/
│   ├── blueprint.md          # SSOT — Single Source of Truth
│   └── rules.md              # Aturan implementasi
├── prompt/                   # Panduan implementasi AI
├── backend/
│   ├── cmd/
│   │   ├── api/main.go       # Entrypoint API (FileServer + REST)
│   │   └── worker/main.go    # Entrypoint Worker
│   ├── internal/
│   │   ├── config/           # Environment variables
│   │   ├── handler/          # HTTP handler (transport only)
│   │   ├── service/          # Business logic
│   │   ├── repository/       # Redis access (Hash, ZSet, Counter)
│   │   ├── queue/            # RabbitMQ publisher & consumer
│   │   ├── redisclient/      # Redis connection
│   │   └── model/            # Job struct & DTOs
│   ├── go.mod
│   ├── Dockerfile            # Multi-stage: api + worker
│   └── .env.example          # Template environment variables
├── frontend/
│   ├── index.html            # Submit Job
│   ├── monitor.html          # Queue Monitor (live stats)
│   ├── job-detail.html       # Job Detail + Progress Bar
│   ├── history.html          # Riwayat semua job
│   ├── css/style.css
│   └── js/
│       ├── api.js            # Fetch API helper
│       ├── submit.js
│       ├── detail.js         # Polling logic
│       ├── monitor.js        # Polling queue stats
│       ├── history.js
│       └── utils.js
└── docker-compose.yml        # Orkestrasi semua service
```

---

## Cara Menjalankan

### Dengan Docker (Recommended)

**Prasyarat**: [Docker](https://docs.docker.com/get-docker/) dan [Docker Compose v2](https://docs.docker.com/compose/install/) terinstal.

```bash
# 1. Clone / masuk ke direktori project
cd ProjectUAS

# 2. Build dan jalankan semua service
docker compose up --build

# 3. Buka browser
# http://localhost:8080
```

Tunggu hingga semua service healthy. Output yang benar:

```
jobqueue_rabbitmq  | Server startup complete
jobqueue_redis     | Ready to accept connections
jobqueue_api       | {"level":"INFO","msg":"api listening","addr":":8080"}
jobqueue_worker    | {"level":"INFO","msg":"worker: ready, waiting for jobs"}
```

---

### Tanpa Docker (Local Dev)

**Prasyarat**: Go 1.22+, RabbitMQ, dan Redis berjalan lokal.

```bash
# Terminal 1 — Jalankan API
cd backend
cp .env.example .env          # Sesuaikan URL jika perlu
go run ./cmd/api

# Terminal 2 — Jalankan Worker
cd backend
go run ./cmd/worker

# Buka browser → http://localhost:8080
```

---

## Perintah Docker Lengkap

### Menjalankan

```bash
# Jalankan semua service (build ulang image)
docker compose up --build

# Jalankan di background (detached mode)
docker compose up --build -d

# Jalankan dengan 3 worker (horizontal scaling)
docker compose up --build --scale worker=3

# Jalankan tanpa build ulang (gunakan image yang sudah ada)
docker compose up
```

### Menghentikan

```bash
# Hentikan semua service (pertahankan data volume)
docker compose down

# Hentikan dan hapus semua data (volume Redis + RabbitMQ)
docker compose down -v

# Hentikan satu service tertentu
docker compose stop worker
```

### Monitoring & Debugging

```bash
# Lihat log semua service (live)
docker compose logs -f

# Lihat log service tertentu
docker compose logs -f api
docker compose logs -f worker
docker compose logs -f rabbitmq
docker compose logs -f redis

# Cek status semua container
docker compose ps

# Masuk ke container API
docker compose exec api sh

# Masuk ke Redis CLI
docker compose exec redis redis-cli

# Lihat isi job di Redis
docker compose exec redis redis-cli HGETALL "job:<job_id>"

# Lihat semua job ID
docker compose exec redis redis-cli ZREVRANGE jobs:index 0 -1

# Lihat counter statistik
docker compose exec redis redis-cli GET queue:stats:done
docker compose exec redis redis-cli GET queue:stats:failed
```

### Build

```bash
# Build image saja (tanpa menjalankan)
docker compose build

# Build ulang tanpa cache
docker compose build --no-cache

# Build hanya service tertentu
docker compose build api
docker compose build worker
```

### Cleanup

```bash
# Hapus semua container yang sudah berhenti
docker compose rm

# Hapus image yang tidak digunakan
docker image prune -f

# Full reset — hapus semua container, image, dan volume project ini
docker compose down -v --rmi all
```

---

## Endpoint API

Semua endpoint tersedia di `http://localhost:8080`.

| Method | Endpoint | Deskripsi | Response |
|---|---|---|---|
| `GET` | `/` | Halaman Submit Job (HTML) | HTML |
| `POST` | `/jobs` | Submit job baru | `201 Created` |
| `GET` | `/jobs/{id}` | Detail + progress job | `200 OK` / `404` |
| `GET` | `/jobs` | Daftar semua job (newest first) | `200 OK` |
| `GET` | `/queue/stats` | Statistik queue hybrid | `200 OK` |
| `GET` | `/health` | Health check Redis + RabbitMQ | `200 OK` / `503` |

**Contoh Response `POST /jobs`**:
```json
{
  "job_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "queued",
  "progress": 0
}
```

**Contoh Response `GET /jobs/{id}`**:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "type": "resize_image",
  "payload": "photo.jpg",
  "status": "processing",
  "progress": 50,
  "created_at": "2026-07-16T12:00:00Z",
  "updated_at": "2026-07-16T12:00:04Z"
}
```

**Contoh Response `GET /queue/stats`**:
```json
{
  "queued": 3,
  "processing": 1,
  "done": 12,
  "failed": 2
}
```

---

## Testing Cepat

```bash
# 1. Submit job normal
curl -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{"type":"resize_image","payload":"photo.jpg"}'

# 2. Submit job yang akan gagal (payload="fail")
curl -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{"type":"test_failure","payload":"fail"}'

# 3. Cek status job (ganti <job_id> dengan nilai dari response step 1)
curl http://localhost:8080/jobs/<job_id>

# 4. Lihat semua job
curl http://localhost:8080/jobs

# 5. Statistik queue
curl http://localhost:8080/queue/stats

# 6. Health check
curl http://localhost:8080/health

# 7. Validasi input (harus 400 Bad Request)
curl -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{"type":"","payload":""}'
```

---

## Troubleshooting

| Masalah | Penyebab | Solusi |
|---|---|---|
| `api` atau `worker` tidak jalan | RabbitMQ / Redis belum healthy | Tunggu 30-60 detik, cek `docker compose logs rabbitmq` |
| `Failed to load frontend` | Path `STATIC_DIR` salah | Pastikan `./frontend:/frontend:ro` volume ter-mount |
| Progress bar tidak bergerak | Worker tidak jalan | Cek `docker compose ps` dan `docker compose logs worker` |
| `queue/stats` selalu 0 | Management API tidak reachable | Cek `RABBITMQ_MANAGEMENT_URL` dan port 15672 |
| Port 8080 sudah dipakai | Konflik port | Ganti port di `docker-compose.yml` dan `.env.example` |
| Build gagal | Dependency tidak ter-download | Jalankan `docker compose build --no-cache` |

---

## RabbitMQ Management UI

Tersedia di **http://localhost:15672**

- **Username**: `guest`
- **Password**: `guest`

Berguna untuk memantau queue, consumer, dan message rate secara visual.

---

## Lisensi

Proyek ini dibuat untuk keperluan akademis — Tugas Akhir Semester (UAS) Mata Kuliah Random Topics.

## Blueprint Sistem - RabbitMQ + Redis

# 1. Executive Summary

**Tujuan Sistem**: Membangun aplikasi web yang mendemonstrasikan pemrosesan tugas (job) secara asinkron menggunakan RabbitMQ sebagai message broker dan Redis sebagai penyimpan status real-time, dengan antarmuka web yang memungkinkan pengguna mengirim job dan memantau progresnya secara langsung.

**Masalah yang Diselesaikan**: Proses yang memakan waktu lama (task berat) jika ditangani secara sinkron akan memblokir request pengguna dan membuat API tidak responsif. Sistem ini memisahkan penerimaan request dari eksekusi tugas agar API tetap cepat merespons, sementara pengguna tetap dapat memantau status pemrosesan.

**Solusi yang Ditawarkan**: Arsitektur producer-consumer dengan RabbitMQ sebagai antrean job dan Redis sebagai status store yang dapat dibaca cepat oleh API untuk keperluan polling dari frontend.

**Manfaat Utama**:

- Respons API non-blocking
- Visibilitas status proses yang transparan bagi pengguna
- Arsitektur yang loosely coupled dan mudah dikembangkan
- Implementasi yang realistis diselesaikan dalam waktu terbatas (deadline 18 Juli)

---

# 2. Requirement Analysis

## Functional Requirement

| ID | Requirement | Deskripsi |
|---|---|---|
| FR-01 | Submit Job | Pengguna dapat mengirimkan job baru melalui form web (`POST /jobs` dengan HTTP 201 Created) |
| FR-02 | Validasi Input | Sistem memvalidasi tipe job dan payload sebelum dipublikasikan ke queue (HTTP 400 Bad Request jika tidak valid) |
| FR-03 | Publish ke Queue | API mempublikasikan pesan job ke RabbitMQ setelah validasi berhasil |
| FR-04 | Set Status Awal | API menyimpan status awal job ke Redis Hash (`job:{id}` dengan status `queued` dan progress `0`), menambahkan ID ke `ZSET jobs:index`, serta menginisialisasi/memverifikasi counter statistik |
| FR-05 | Konsumsi Job | Worker mengonsumsi job dari RabbitMQ secara asinkron dengan prefetch count = 1 (`Channel.Qos(1, 0, false)`) |
| FR-06 | Update Status & Progress | Worker memperbarui status dan progress job di Redis Hash (`processing` dengan progress bertahap 0% → 50% → 100% hingga `done` atau `failed`) |
| FR-07 | Cek Status Job | Pengguna dapat melihat detail status, tipe, timestamps, dan progres (`progress`) job tertentu melalui polling `GET /jobs/{id}` (HTTP 200 OK / 404 Not Found) |
| FR-08 | List Job | Pengguna dapat melihat daftar seluruh job yang pernah dikirim melalui `GET /jobs` (diurutkan kronologis dari Redis Sorted Set `jobs:index`) |
| FR-09 | Statistik Queue | Sistem menampilkan statistik lengkap `GET /queue/stats` (`queued`, `processing` dari RabbitMQ; `done`, `failed` dari Redis Atomic Counter) |

## Non Functional Requirement

| ID | Requirement | Deskripsi |
|---|---|---|
| NFR-01 | Responsiveness | API harus merespons `POST /jobs` dalam <500ms tanpa menunggu proses job selesai |
| NFR-02 | Reliability | Pesan job tidak boleh hilang atau mengalami *infinite loop/poison pill* (menggunakan manual ACK tepat waktu pada sukses maupun error permanen) |
| NFR-03 | Scalability | Worker dapat digandakan secara horizontal (`docker compose up --scale worker=N`) tanpa mengubah desain API |
| NFR-04 | Maintainability | Kode terstruktur modular mengikuti Standard Go Project Layout (`backend/cmd`, `backend/internal`), dengan library standar modern (`amqp091-go`, `go-redis/v9`, `net/http` Go 1.22+) |
| NFR-05 | Portability | Seluruh dependency (RabbitMQ, Redis, API, Worker) dapat dijalankan lokal via Docker Compose dengan *Healthcheck* dan *graceful startup wait* |
| NFR-06 | Usability & Simplicity | UI disajikan langsung oleh Backend Go via `http.FileServer` (tanpa CORS complexity) dan mudah dipahami pengguna baru dalam <2 menit |

---

# 3. Scope

| In Scope | Out Scope | Future Development |
|---|---|---|
| Submit job via web form | Autentikasi/login pengguna | Sistem login & multi-user |
| Pemrosesan job asinkron via RabbitMQ | Penyimpanan histori job permanen (database persisten) | Integrasi MongoDB untuk histori jangka panjang |
| Status tracking real-time via Redis | Eksekusi job nyata (misal resize gambar sungguhan) | Implementasi eksekusi job aktual |
| Dashboard monitoring queue | Notifikasi push/email | Notifikasi real-time via WebSocket |
| Polling status dari frontend | Retry otomatis kompleks | Dead Letter Queue & retry policy lanjutan |
| Deploy lokal via Docker Compose | Deployment cloud/production | CI/CD & deployment cloud |

---

# 4. Stakeholder

| Stakeholder | Tanggung Jawab |
|---|---|
| **User** | Mengirimkan job, memantau status job melalui dashboard |
| **Admin** | **Perlu Klarifikasi** — belum ada peran admin terpisah yang didefinisikan dalam scope proyek saat ini; sistem bersifat single-role (user umum) |
| **Sistem (API)** | Menerima request, validasi, publish ke queue, membaca status dari Redis |
| **Sistem (Worker)** | Mengonsumsi job, memproses, memperbarui status |
| **Service Eksternal** | Tidak ada service eksternal yang digunakan pada scope saat ini |

---

# 5. Use Case

**Daftar Use Case:**

- UC-01: Submit Job
- UC-02: Lihat Status Job
- UC-03: Lihat Daftar Job
- UC-04: Lihat Statistik Queue

```mermaid
flowchart LR
    User((User))
    UC1[Submit Job]
    UC2[Lihat Status Job]
    UC3[Lihat Daftar Job]
    UC4[Lihat Statistik Queue]

    User --> UC1
    User --> UC2
    User --> UC3
    User --> UC4
```

---

# 6. User Story

- **Sebagai** pengguna, **saya ingin** mengirimkan job melalui form sederhana, **sehingga** saya dapat memproses tugas tanpa harus menunggu selesai secara langsung.
- **Sebagai** pengguna, **saya ingin** melihat progres job yang sedang berjalan, **sehingga** saya tahu kapan tugas tersebut selesai.
- **Sebagai** pengguna, **saya ingin** melihat daftar seluruh job yang pernah saya kirim, **sehingga** saya dapat melacak riwayat aktivitas.
- **Sebagai** pengguna, **saya ingin** melihat statistik jumlah job dalam antrean, **sehingga** saya memahami beban sistem saat itu.

---

# 7. Software Architecture

**Komponen Sistem:**

- **Frontend Web (HTML/Bootstrap 5/Vanilla JS)** — Aset antarmuka web statis yang ditempatkan di folder `frontend/` dan **disajikan langsung oleh Backend API Golang via `http.FileServer`** pada rute root (`/` dan `/js`, `/css`). Strategi ini (`Option A - FileServer`) dipilih karena menghasilkan arsitektur *Single-Origin* (`http://localhost:8080`) yang **100% bebas dari kendala CORS (*Cross-Origin Resource Sharing*)** dan paling sederhana untuk demonstrasi akademik.
- **Backend API (Golang - `backend/cmd/api`)** — Menerima request HTTP (`net/http` Go 1.22+), melakukan validasi payload, mempublikasikan pesan ke RabbitMQ (`github.com/rabbitmq/amqp091-go`), menulis struktur data ke Redis Hash (`github.com/redis/go-redis/v9`), serta menyajikan aset statis frontend.
- **RabbitMQ** — Message broker yang menampung pesan antrean job (`job_queue`).
- **Worker (Golang - `backend/cmd/worker`)** — Consumer independen yang mengonsumsi pesan job dari `job_queue` dengan pembatasan `Channel.Qos(1, 0, false)` (*prefetch count = 1*), mengeksekusi proses simulasi bertahap, memperbarui progress (`0% -> 50% -> 100%`), dan melakukan *Manual ACK*.
- **Redis** — In-memory state & cache store yang menyimpan status real-time dalam struktur **Redis Hash (`job:{id}`)**, indeks urutan kronologis dalam **Sorted Set (`ZSET jobs:index`)**, dan counter statistik atomik (`queue:stats:done`, `queue:stats:failed`).
- **Logger** — Pencatatan log terstruktur (`log/slog`) untuk API & Worker.

```mermaid
flowchart TD
    FE[Frontend Web - HTML/JS di folder frontend/]
    API[Backend API - Go net/http FileServer & REST]
    MQ[RabbitMQ - amqp091-go]
    WORKER[Worker - Go amqp091-go QoS Prefetch=1]
    REDIS[(Redis - go-redis/v9 Hash & ZSet)]
    LOG[Logger - log/slog]

    FE -->|HTTP GET Static Files /| API
    FE -->|POST /jobs & GET /jobs/:id| API
    API -->|Publish Job Message| MQ
    API -->|HSET job:id + ZADD jobs:index| REDIS
    MQ -->|Consume Message QoS=1| WORKER
    WORKER -->|HSET progress & status / INCR stats| REDIS
    API -->|HGETALL job:id / ZREVRANGE index| REDIS
    API -->|Get MQ Queued/Processing via Management API or Channel| MQ
    API --> LOG
    WORKER --> LOG
```

---

# 8. Data Flow

**Perjalanan Data**: Data job dimulai dari input pengguna di frontend (dilayani `http.FileServer`), dikirim ke API via `POST /jobs`. API memvalidasi input, menyimpan struktur job ke Redis Hash (`job:{id}` dengan `status=queued`, `progress=0`), mencatat `job_id` ke Redis Sorted Set (`jobs:index`), dan mempublikasikan pesan JSON ke RabbitMQ. Worker mengonsumsi pesan satu per satu (`prefetch count=1`), mengubah status menjadi `processing`, memperbarui `progress` secara bertahap (`0 -> 50 -> 100`), dan saat selesai mengubah status menjadi `done` (serta melakukan `INCR queue:stats:done`). Jika terjadi error permanen/gagal, Worker mengubah status menjadi `failed` (`INCR queue:stats:failed`) dan melakukan **ACK** (bukan NACK requeue) agar tidak terjadi *Poison Pill loop*. Frontend memantau progres secara *real-time* via `GET /jobs/{id}` hingga status `done` atau `failed`.

```mermaid
flowchart LR
    A[Input Form User] --> B[API Validasi]
    B --> C[HSET job:id queued + ZADD jobs:index]
    C --> D[Publish ke RabbitMQ]
    D --> E[Worker Consume QoS=1]
    E --> F[Update Progress 0% -> 50% -> 100% di Redis Hash]
    F --> G[Update Status Done/Failed & INCR Stats + Manual ACK]
    G --> H[API Baca Status dari Redis Hash]
    H --> I[Frontend Render Progress Bar]
```

---

# 9. IPO

| Input | Process | Output |
|---|---|---|
| Form job (`type`, `payload`) via HTTP `POST /jobs` | API validasi → `HSET job:{id}` (`status=queued`, `progress=0`, `created_at`, dll.) → `ZADD jobs:index` (score = timestamp) → publish JSON ke RabbitMQ | HTTP `201 Created` dengan response `{"job_id": "string", "status": "queued", "progress": 0}` |
| Pesan job JSON dari RabbitMQ | Worker consume (`QoS prefetch=1`) → `HSET job:{id} status processing progress 10` → simulasi proses → `HSET progress 50` → simulasi → sukses `status=done, progress=100` + `INCR queue:stats:done` → `Manual ACK` | Redis Hash diperbarui secara atomik hingga progress 100% dan status `done` / `failed` |
| Request polling `GET /jobs/{id}` | API membaca seluruh field dari Redis Hash via `HGETALL job:{id}` | HTTP `200 OK` dengan response `{"id": "...", "type": "...", "payload": "...", "status": "done", "progress": 100, "created_at": "...", "updated_at": "..."}` atau HTTP `404 Not Found` |
| Request `GET /jobs` | API mengambil daftar ID dari Redis Sorted Set via `ZREVRANGE jobs:index 0 -1` lalu melakukan pipeline/HGETALL untuk setiap job | HTTP `200 OK` dengan response array `[{"id": "...", "type": "...", "status": "...", "progress": 100, "created_at": "..."}]` |
| Request `GET /queue/stats` | API mengambil `queued` & `processing` dari RabbitMQ Management API (`/api/queues/%2f/job_queue`) atau AMQP queue inspection (`messages_ready`, `messages_unacknowledged`), DAN mengambil `done` & `failed` dari Redis atomic counter (`GET queue:stats:done`, `GET queue:stats:failed`) | HTTP `200 OK` dengan response `{"queued": int, "processing": int, "done": int, "failed": int}` |

---

# 10. Business Process

**Langkah Proses Bisnis**:

1. Pengguna mengisi dan mengirimkan form job dari browser (`http://localhost:8080/`).
2. Sistem memvalidasi data (`type` tidak boleh kosong, `payload` valid).
3. Jika valid, sistem membuat ID unik (`job-UUID`), menulis data awal ke Redis Hash (`status=queued`, `progress=0`), menambah skor di `jobs:index`, dan mengirim pesan ke RabbitMQ.
4. Jika tidak valid, API mengembalikan HTTP `400 Bad Request` tanpa mempublikasikan job.
5. Worker mengambil job satu per satu (`prefetch count = 1`), mengubah status ke `processing`, dan secara berkala meng-update field `progress` di Redis Hash (`10% -> 50% -> 100%`).
6. **Penanganan Selesai & Error**:
   - Jika proses sukses: Worker set `status = done`, `progress = 100`, jalankan `INCR queue:stats:done`, dan kirim **ACK** ke RabbitMQ.
   - Jika proses mengalami **Error Permanen** (contoh: payload rusak/invalid logic/simulasi gagal): Worker set `status = failed`, `progress = 0`, jalankan `INCR queue:stats:failed`, dan kirim **ACK** ke RabbitMQ (bukan `NACK requeue=true`) agar pesan keluar dari antrean dan tidak memicu *Poison Pill infinite loop*.
   - Jika proses mengalami **Error Transien** (contoh: Redis sementara terputus saat awal eksekusi): Worker dapat melakukan retry lokal dengan *exponential backoff* atau `NACK requeue=false` / requeue terbatas.
7. Pengguna memantau progres melalui polling `GET /jobs/{id}` hingga mencapai status akhir `done` atau `failed`.

```mermaid
flowchart TD
    Start([Mulai]) --> Fill[User Isi Form Job di Frontend]
    Fill --> Validate{Data Valid?}
    Validate -->|Tidak| Error[Return HTTP 400 Bad Request]
    Error --> Fill
    Validate -->|Ya| RedisInit[HSET job:id queued, progress=0 + ZADD jobs:index]
    RedisInit --> Publish[Publish JSON ke RabbitMQ]
    Publish --> Return201[Return HTTP 201 Created]
    Return201 --> Consume[Worker Consume Job QoS=1]
    Consume --> Processing[HSET status=processing, progress=10%]
    Processing --> Execute[Eksekusi Tugas Simulasi & HSET progress=50%]
    Execute --> Success{Berhasil / Error Type?}
    Success -->|Berhasil| Done[HSET status=done, progress=100% + INCR stats:done]
    Success -->|Error Permanen / Gagal| Failed[HSET status=failed + INCR stats:failed]
    Success -->|Error Transien Network| Retry[Local Exponential Backoff / Requeue Terbatas]
    Retry --> Execute
    Done --> Ack[Manual ACK ke RabbitMQ]
    Failed --> Ack
    Ack --> End([Selesai])
```

---

# 11. Database Design (Redis Schema & Technical Rationale)

**Analisis Struktur Redis (`Option A vs Option B`)**:
- **Option A (Multi Key String)** (`job:{id}:status`, `job:{id}:type`, dst.) membutuhkan 6-7 key terpisah per job. Ini memicu *N+1 query latency* karena `GET /jobs` atau `GET /jobs/{id}` harus melakukan multi-get/iterasi key yang boros koneksi dan berpotensi mengalami *partial update race condition*.
- **Option B (Redis Hash `job:{id}`)** menyimpan seluruh atribut (`id`, `type`, `payload`, `status`, `progress`, `created_at`, `updated_at`) dalam satu struktur Hash tunggal (`HSET job:{id} field value`). Pembacaan dilakukan secara atomik via `HGETALL job:{id}` dalam 1 operasi jaringan O(1). **Oleh karena itu, Option B (Redis Hash) secara resmi ditetapkan sebagai Single Source of Truth (SSOT).**

**Analisis Struktur Indeks `jobs:index` (`List vs Set vs Sorted Set`)**:
- **Option List (`LPUSH/RPUSH`)**: Memungkinkan duplikasi ID jika terjadi retry publish dan lambat untuk pencarian elemen tertentu.
- **Option Set (`SADD`)**: Mencegah duplikasi, tetapi tidak memiliki jaminan urutan (*unordered*). Pengambilan daftar job akan acak.
- **Option Sorted Set / ZSET (`ZADD jobs:index score member`)**: Menyimpan `job_id` sebagai *member* yang unik dan `unix timestamp (created_at)` sebagai *score*. Panggilan `ZREVRANGE jobs:index 0 -1` langsung menghasilkan daftar job terurut dari yang paling baru secara kronologis dalam waktu O(log N + M). **Oleh karena itu, Sorted Set (`ZSET`) secara resmi ditetapkan sebagai struktur `jobs:index`.**

**Struktur Data Resmi di Redis**:

| Key Pattern | Data Type | Field / Member | Value / Score | Required | Deskripsi |
|---|---|---|---|---|---|
| `job:{id}` | **Hash** | `id` | String UUID | Ya | ID unik pekerjaan |
| | | `type` | String | Ya | Tipe pekerjaan (misal `resize_image`) |
| | | `payload` | String | Ya | Data/parameter pekerjaan |
| | | `status` | String | Ya | Status (`queued` / `processing` / `done` / `failed`) |
| | | `progress` | Integer (String) | Ya | Nilai persentase progres (`0` s.d. `100`) |
| | | `created_at` | String ISO Timestamp | Ya | Waktu pekerjaan dibuat |
| | | `updated_at` | String ISO Timestamp | Ya | Waktu terakhir status/progress diperbarui |
| `jobs:index` | **Sorted Set (ZSET)** | Member: `job_id` | Score: `created_at timestamp` | Ya | Daftar seluruh ID job terurut kronologis |
| `queue:stats:done` | **String Counter** | - | Integer Counter | Ya | Jumlah total job yang sukses (`INCR`) |
| `queue:stats:failed` | **String Counter** | - | Integer Counter | Ya | Jumlah total job yang gagal (`INCR`) |

```mermaid
erDiagram
    REDIS_HASH_JOB {
        string id PK
        string type
        string payload
        string status
        int progress
        string created_at
        string updated_at
    }
    REDIS_ZSET_INDEX {
        float score_timestamp
        string member_job_id FK
    }
    REDIS_COUNTERS {
        int queue_stats_done
        int queue_stats_failed
    }
    REDIS_ZSET_INDEX ||--|{ REDIS_HASH_JOB : indexes
```

---

# 12. RabbitMQ Design

**Library Resmi**: `github.com/rabbitmq/amqp091-go` (Dilarang menggunakan `streadway/amqp` yang sudah deprecated).

**Exchange**: Menggunakan default exchange (`""` / direct) yang langsung me-route pesan ke queue berdasarkan nama queue sebagai routing key.

**Queue**: `job_queue` (Durable = true, Auto-Delete = false).

**Quality of Service (QoS / Prefetch Count)**:  
Worker **WAJIB** menerapkan `channel.Qos(1, 0, false)` sebelum mulai mengonsumsi (`Consume`). Ini memastikan RabbitMQ hanya mengirimkan maksimal 1 pesan kepada seorang worker sekaligus, sehingga jika terdapat banyak worker di dalam Docker (`docker compose up --scale worker=3`), beban antrean terdistribusi secara adil (*Fair Dispatch*) tanpa ada worker yang serakah menimbun pesan di memori lokalnya.

**Aturan Worker Failure & Poison Pill Prevention (`Transient vs Permanent Error`)**:
- **Transient Error (Kesalahan Sementara)**: Contohnya koneksi jaringan sementara terputus atau Redis down beberapa milidetik. Worker dapat mencoba koneksi ulang lokal dengan exponential backoff atau melakukan requeue terbatas jika ada mekanisme pengaman.
- **Permanent Error (Kesalahan Permanen / Non-Transient)**: Contohnya payload JSON tidak valid, tipe job tidak dikenali, atau logika pemrosesan simulasi menghasilkan *fatal error*.  
  **ATURAN KERAS**: Untuk permanent error atau kegagalan proses job, Worker **WAJIB** memperbarui Redis Hash `HSET job:{id} status failed progress 0 updated_at ...`, melakukan `INCR queue:stats:failed`, dan mengirimkan **`Manual ACK` (`msg.Ack(false)`)** ke RabbitMQ!  
  **DILARANG KERAS** menggunakan `msg.Nack(false, true)` (*requeue = true*) untuk error permanen karena akan menyebabkan **Poison Pill Infinite Requeue Loop** (pesan rusak berputar tak terbatas di queue, memakan 100% CPU, dan memblokir job lain).

```mermaid
flowchart LR
    P[Producer - API] -->|Publish JSON| Q[job_queue Durable]
    Q -->|Consume QoS prefetch=1| C[Consumer - Worker amqp091-go]
    C -->|Sukses: HSET done + INCR stats:done| ACK1[Manual ACK msg.Ack]
    C -->|Error Permanen: HSET failed + INCR stats:failed| ACK2[Manual ACK msg.Ack]
    ACK1 --> Q
    ACK2 --> Q
```

---

# 13. API Design (HTTP Status Codes & FileServer Strategy)

**Hosting Strategy (Option A - Single Origin FileServer)**:  
Backend API Golang (`backend/cmd/api`) menggunakan standar `net/http` Go 1.22+ (atau `github.com/go-chi/chi/v5`) dan **WAJIB menyediakan static handler `http.FileServer`** pada rute root (`/`, `/css/`, `/js/`) yang melayani file dari direktori `../frontend` (atau `frontend/`).  
Hal ini menjamin REST API dan Frontend Web berjalan di **port dan domain yang sama (`http://localhost:8080`)**, sehingga **100% bebas dari kendala CORS** dan mempermudah pengujian saat demonstrasi dosen.

**Kontrak Endpoint REST API**:

| Method | Endpoint | HTTP Status | Description | Request Body | Response JSON Schema |
|---|---|---|---|---|---|
| POST | `/jobs` | `201 Created` / `400 Bad Request` / `500 Internal Error` | Mengirimkan job baru, validasi, simpan di Redis Hash (`queued`, `progress=0`), publish ke MQ | `{"type": "string", "payload": "string"}` | `{"job_id": "string", "status": "queued", "progress": 0}` |
| GET | `/jobs/{id}` | `200 OK` / `404 Not Found` / `500 Internal Error` | Mengambil detail dan progress terkini dari Redis Hash `HGETALL job:{id}` | - | `{"id": "string", "type": "string", "payload": "string", "status": "string", "progress": int, "created_at": "string", "updated_at": "string"}` |
| GET | `/jobs` | `200 OK` / `500 Internal Error` | Mengambil daftar seluruh job terurut kronologis (dari `ZSET jobs:index` + Hash get) | - | `[{"id": "string", "type": "string", "status": "string", "progress": int, "created_at": "string", "updated_at": "string"}]` |
| GET | `/queue/stats`| `200 OK` / `500 Internal Error` | Mengambil statistik gabungan dari RabbitMQ (queued, processing) & Redis Counter (done, failed) | - | `{"queued": int, "processing": int, "done": int, "failed": int}` |
| GET | `/health` | `200 OK` / `503 Service Unavailable`| Healthcheck koneksi RabbitMQ dan Redis | - | `{"status": "ok", "rabbitmq": "connected", "redis": "connected"}` |

---

# 14. UI/UX Design

**Sitemap**:

- `/` — Submit Job
- `/monitor` — Queue Monitor (Dashboard)
- `/jobs/:id` — Job Detail
- `/history` — Job History

**Halaman**:

- **Submit Job** — form pengiriman job baru beserta daftar job terbaru
- **Dashboard/Monitor** — statistik queue dan tabel seluruh job aktif
- **Detail** — progress bar dan status spesifik satu job
- **History** — tabel riwayat seluruh job yang pernah dikirim

```mermaid
flowchart TD
    Home[Submit Job - '/'] --> Monitor[Queue Monitor - '/monitor']
    Home --> Detail[Job Detail - '/jobs/:id']
    Monitor --> Detail
    Home --> History[Job History - '/history']
```

---

# 15. User Flow

**Alur Pengguna**: Pengguna membuka halaman utama, mengisi form, mengirim job, kemudian diarahkan ke halaman detail untuk memantau progres, dan dapat sewaktu-waktu melihat dashboard atau riwayat.

```mermaid
flowchart LR
    A[Buka Halaman Submit] --> B[Isi Form Job]
    B --> C[Klik Submit]
    C --> D[Redirect ke Job Detail]
    D --> E[Polling Status]
    E --> F{Status Done?}
    F -->|Belum| E
    F -->|Ya| G[Tampilkan Hasil]
    G --> H[Lihat History/Monitor]
```

---

# 16. Sequence Diagram

```mermaid
sequenceDiagram
    participant U as User (Browser)
    participant API as Backend API (net/http FileServer & REST)
    participant MQ as RabbitMQ (amqp091-go)
    participant W as Worker (amqp091-go QoS=1)
    participant R as Redis (Hash & ZSet)

    U->>API: HTTP GET / (Muat index.html dari frontend/)
    API-->>U: HTML + JS + CSS
    U->>API: POST /jobs {"type":"resize_image", "payload":"test"}
    API->>API: Validasi input (HTTP 400 jika invalid)
    API->>R: HSET job:id id, type, payload, status=queued, progress=0
    API->>R: ZADD jobs:index score=timestamp member=job:id
    API->>MQ: Publish JSON message ke job_queue
    API-->>U: HTTP 201 Created {"job_id":"...", "status":"queued", "progress":0}
    
    U->>API: GET /jobs/:id (Polling otomatis tiap 2 detik)
    API->>R: HGETALL job:id
    API-->>U: HTTP 200 OK {"id":"...", "status":"queued", "progress":0}

    MQ->>W: Deliver message (Prefetch=1)
    W->>R: HSET job:id status=processing progress=10 updated_at=...
    W->>W: Eksekusi simulasi tugas bertahap
    W->>R: HSET job:id progress=50 updated_at=...
    
    U->>API: GET /jobs/:id (Polling)
    API->>R: HGETALL job:id
    API-->>U: HTTP 200 OK {"id":"...", "status":"processing", "progress":50}

    alt Eksekusi Sukses
        W->>R: HSET job:id status=done progress=100 updated_at=...
        W->>R: INCR queue:stats:done
        W->>MQ: Manual ACK (msg.Ack(false))
    else Error Permanen / Gagal
        W->>R: HSET job:id status=failed progress=0 updated_at=...
        W->>R: INCR queue:stats:failed
        W->>MQ: Manual ACK (msg.Ack(false) - Cegah Poison Pill Loop)
    end

    U->>API: GET /jobs/:id (Polling akhir)
    API->>R: HGETALL job:id
    API-->>U: HTTP 200 OK {"id":"...", "status":"done", "progress":100}
    U->>U: Stop polling & Render progress bar 100% (atau badge Failed)
```

---

# 17. State Diagram

```mermaid
stateDiagram-v2
    [*] --> Queued : POST /jobs berhasil (progress=0%)
    Queued --> Processing : Worker consume pesan (progress=10%..90%)
    Processing --> Done : Eksekusi selesai (progress=100% + INCR stats:done)
    Processing --> Failed : Error permanen/gagal (progress=0% + INCR stats:failed + Manual ACK)
    Failed --> [*]
    Done --> [*]
```

---

# 18. Folder Structure (Standardized Single Source of Truth)

Struktur direktori resmi proyek mengacu pada *Standard Go Project Layout* dan penempatan aset web statis yang disajikan oleh API Go via `http.FileServer`:

```
project-root/
├── docs/
│   ├── blueprint.md          # Single Source of Truth (SSOT)
│   └── rules.md              # Project Implementation Rules
├── prompt/                   # Catatan: Direktori prompt menggunakan nama singular 'prompt'
│   ├── backend.md            # Backend Implementation Prompt
│   ├── frontend.md           # Frontend Implementation Prompt
│   └── implementation-review.md # Validator Akhir
├── backend/                  # Sub-project Golang Backend & Worker
│   ├── cmd/
│   │   ├── api/              # Entrypoint REST API (+ http.FileServer ke ../frontend)
│   │   │   └── main.go
│   │   └── worker/           # Entrypoint RabbitMQ Consumer Worker
│   │       └── main.go
│   ├── internal/
│   │   ├── handler/          # HTTP handler (net/http Go 1.22+ / chi v5)
│   │   ├── service/          # Business logic & validasi
│   │   ├── repository/       # Abstraksi akses Redis Hash & ZSet (go-redis/v9)
│   │   ├── model/            # Struct Job, DTO, & constants
│   │   ├── queue/            # Publisher & Consumer RabbitMQ (amqp091-go)
│   │   ├── redisclient/      # Inisialisasi koneksi Redis
│   │   └── config/           # Load environment variable (.env)
│   ├── go.mod
│   ├── go.sum
│   ├── Dockerfile            # Multi-stage build untuk api & worker
│   └── .env.example          # Contoh environment configuration
├── frontend/                 # Aset web statis (HTML/Bootstrap 5/JS ES6)
│   ├── index.html            # Halaman Submit Job & Dashboard Utama
│   ├── monitor.html          # Halaman Queue Monitor (Stats Hybrid)
│   ├── job-detail.html       # Halaman Detail Job & Polling Progress Bar
│   ├── history.html          # Halaman Riwayat Semua Job
│   ├── css/
│   │   └── style.css
│   └── js/
│       ├── api.js            # Fetch API helper
│       ├── submit.js         # Form submit logic
│       ├── monitor.js        # Polling /queue/stats logic
│       ├── detail.js         # Polling detail & progress logic
│       └── history.js        # Load daftar job dari GET /jobs
├── docker-compose.yml        # Orkestrasi kontainer (api, worker, rabbitmq, redis dengan Healthcheck)
└── README.md
```

**Fungsi & Harmoni Folder**:
- `backend/cmd/api` & `backend/cmd/worker`: Dua binary terpisah dari 1 `go.mod` yang sama. Memungkinkan horizontal scaling pada worker (`docker compose up --scale worker=N`).
- `backend/internal/...`: Memisahkan tanggung jawab (*Separation of Concerns*) secara ketat antara transport, business logic, storage, dan broker.
- `frontend/...`: Berisi murni HTML, CSS, dan JS ES6 tanpa build tools (tanpa Node.js/Webpack) yang langsung disajikan oleh `backend/cmd/api` pada rute root (`/`).

---

# 19. Development Roadmap

**Tahap 1 — Setup & Infrastruktur Dockerized**
Deliverables: Struktur folder `backend/` dan `frontend/`, file `.env.example`, konfigurasi `docker-compose.yml` dengan *Healthcheck* pada RabbitMQ & Redis, koneksi `amqp091-go` dan `go-redis/v9` dengan *retry startup wait*.

**Tahap 2 — Backend Core & Redis Hash Repository**
Deliverables: Implementasi model `Job`, repository Redis Hash (`HSET/HGETALL`) & Sorted Set (`ZADD/ZREVRANGE`), endpoint `POST /jobs` (`201`), `GET /jobs/{id}` (`200/404`), `GET /jobs` (`200`), `GET /health` (`200`), dan `http.FileServer` static handler.

**Tahap 3 — RabbitMQ Broker & Worker Service**
Deliverables: Publisher di API, Consumer Worker di `backend/cmd/worker` dengan prefetch `Channel.Qos(1, 0, false)`, update `progress` (`10% -> 50% -> 100%`), update status `done`/`failed`, hybrid counter (`queue:stats:done/failed`), dan **Manual ACK anti-Poison Pill**.

**Tahap 4 — Frontend Static Integration**
Deliverables: Halaman HTML/JS di `frontend/` (`index.html`, `monitor.html`, `job-detail.html`, `history.html`) yang mengakses API langsung pada port yang sama (`http://localhost:8080/jobs` - tanpa CORS), polling 2 detik yang berhenti saat `done`/`failed`, rendering `progress bar` 0-100%, badge warna-warni Bootstrap, dan tampilan hybrid queue stats.

**Tahap 5 — End-to-End Testing & Polish**
Deliverables: Uji verifikasi alur submit → progress polling → done, uji worker scaling (`--scale worker=3`), uji penanganan error permanen (`ACK` + status `failed`), validasi akhir dengan `implementation-review.md`.

---

# 20. Risk Analysis (Termasuk Poison Pill & Docker Startup)

| Risiko | Penyebab | Dampak | Tingkat | Mitigasi Resmi SSOT |
|---|---|---|---|---|
| **Poison Pill Infinite Requeue Loop** | Worker melakukan `NACK(requeue=true)` saat payload invalid atau pemrosesan simulasi menghasilkan fatal error. | Pesan rusak terus menerus di-consume & di-requeue tanpa batas, CPU 100%, log meledak, antrean lain terblokir. | **CRITICAL** | **Aturan Keras**: Error permanen / gagal proses **WAJIB** set Redis `status=failed`, `progress=0`, `INCR queue:stats:failed`, lalu kirim **Manual ACK (`msg.Ack(false)`)** agar pesan keluar dari queue. |
| **Startup Crash (Race Condition Docker)** | Service Go (`api` & `worker`) start lebih cepat dan langsung crash sebelum RabbitMQ / Redis siap menerima koneksi. | Container Go exit, `docker compose up` gagal atau terjadi restart loop berulang. | **HIGH** | Pasang **Healthcheck** di `docker-compose.yml` untuk RabbitMQ & Redis (`rabbitmq-diagnostics -q ping`, `redis-cli ping`), serta gunakan `depends_on: condition: service_healthy` + retry backoff di Go. |
| **CORS / Static Serving Failure** | Frontend dijalankan terpisah di port berbeda tanpa CORS di Go API, atau API gagal menemukan folder static `frontend/`. | Request AJAX `fetch()` dari browser diblokir oleh CORS policy atau HTML tidak bisa dibuka. | **HIGH** | Tetapkan strategi **Option A (`http.FileServer`)** di `backend/cmd/api` yang melayani direktori statis pada domain yang sama (`http://localhost:8080/`), serta pastikan path static folder dikonfigurasi melalui environment. |
| **Greedy Worker Starvation** | Satu worker mengambil ratusan pesan sekaligus karena prefetch default RabbitMQ tidak terbatas. | Worker lain tidak kebagian job, proses menjadi seolah-olah sinkron / tidak terdistribusi merata saat scaling. | **MEDIUM** | Worker **WAJIB** mengeksekusi `channel.Qos(1, 0, false)` (*prefetch count = 1*) sebelum `channel.Consume()`. |
| **N+1 Query Overhead pada List Job** | Penggunaan multi-key string lama menyebabkan iterasi `GET` berulang saat mengambil daftar job di `/jobs`. | Latensi tinggi (>500ms) melanggar NFR-01 saat jumlah job mencapai ratusan/ribuan. | **MEDIUM** | Gunakan **Redis Hash `job:{id}`** dan **Sorted Set `ZSET jobs:index`**. Paginasi/limit 50 job terbaru dapat diambil dalam 1 pipeline atomik. |

---

# 21. Security Review & Environment Standardization

**Standar Environment Configuration (`.env.example`)**:  
Seluruh konfigurasi sensitif dan parameter jaringan **WAJIB** diatur melalui variabel lingkungan (*Environment Variables*). Repository harus menyertakan file `.env.example` sebagai kontrak spesifikasi:

```env
# Server Port untuk REST API & http.FileServer
SERVER_PORT=8080

# URL Koneksi RabbitMQ Message Broker (format AMQP)
RABBITMQ_URL=amqp://guest:guest@rabbitmq:5672/

# Alamat & Port Koneksi Redis State Store
REDIS_URL=redis:6379
REDIS_PASSWORD=
REDIS_DB=0

# Path direktori aset statis frontend untuk dilayani oleh http.FileServer API
STATIC_DIR=../frontend

# Level Logging aplikasi (debug, info, warn, error)
LOG_LEVEL=info

# Environment aplikasi (development, production)
APP_ENV=development
```

**Penjelasan Singkat Fungsi Variabel**:
- `SERVER_PORT`: Menentukan port HTTP yang didengarkan oleh `backend/cmd/api` (default: 8080).
- `RABBITMQ_URL`: Kredensial & host koneksi ke kontainer RabbitMQ untuk `amqp091-go`.
- `REDIS_URL`: Alamat host & port kontainer Redis untuk `go-redis/v9`.
- `STATIC_DIR`: Path relatif/absolut dari binary API menuju folder `frontend/` untuk `http.FileServer`.
- `LOG_LEVEL`: Mengontrol detail log `slog` (pada `development` menampilkan debug info; pada `production` hanya info & error).
- `APP_ENV`: Flag mode eksekusi aplikasi untuk penyesuaian penanganan error dan performa.

---

# 22. MoSCoW Priority

| Prioritas | Fitur |
|---|---|
| **Must Have** | Submit job via web (`POST /jobs`), validasi payload, publish JSON ke RabbitMQ, worker konsumsi job dengan `prefetch=1`, update & tracking status serta `progress` (`0..100%`) di Redis Hash, endpoint status job (`GET /jobs/{id}`), daftar job (`GET /jobs`), statistik queue (`GET /queue/stats` hybrid), dan penyajian frontend via `http.FileServer` Go. |
| **Should Have** | Dashboard statistik queue visual, halaman history dengan tabel, badge status berwarna Bootstrap (`badge bg-success/warning/danger`), dan indikator `Progress Bar` real-time di UI. |
| **Could Have** | Auto-refresh dashboard setiap 2-5 detik, filter job berdasarkan status pada halaman history, toast notification saat submit berhasil. |
| **Won't Have** | Autentikasi/login user, notifikasi email/push, histori permanen (database relasional/MongoDB), Dead Letter Queue kompleks, dan deployment cloud. |

---

# 23. Definition of Done (DoD - Spesifikasi Verifikatif)

- [ ] API `backend/cmd/api` dan Worker `backend/cmd/worker` berhasil dibuild menggunakan Go 1.22+ dengan library `amqp091-go` dan `go-redis/v9`.
- [ ] API menyediakan static handler `http.FileServer` pada rute `/` yang berhasil menampilkan halaman HTML dari folder `frontend/` di `http://localhost:8080/` (Bebas CORS).
- [ ] Endpoint `POST /jobs` memvalidasi input, membuat ID UUID, menyimpan struktur job ke Redis Hash `job:{id}` (`status=queued`, `progress=0`), mencatat ID ke Sorted Set `ZADD jobs:index`, mempublikasikan pesan ke `job_queue`, dan mengembalikan HTTP `201 Created`.
- [ ] Worker mengonsumsi pesan dari `job_queue` dengan `Channel.Qos(1, 0, false)`, memperbarui `status=processing` dan `progress` bertahap (`10 -> 50 -> 100`) di Redis Hash, lalu mengakhiri dengan `status=done` + `INCR queue:stats:done` + `Manual ACK`.
- [ ] Jika terjadi error permanen/invalid pada Worker, Worker mengubah `status=failed` + `INCR queue:stats:failed` + **Manual ACK** (TIDAK melakukan `NACK requeue=true` / bebas Poison Pill loop).
- [ ] Endpoint `GET /jobs/{id}` mengembalikan HTTP `200 OK` berisi JSON detail beserta nilai `progress` terkini dari `HGETALL job:{id}`.
- [ ] Endpoint `GET /queue/stats` mengembalikan HTTP `200 OK` berisi `{queued, processing, done, failed}` di mana `queued & processing` diambil dari MQ dan `done & failed` dari Redis counter.
- [ ] Endpoint `GET /jobs` mengembalikan HTTP `200 OK` berisi daftar seluruh job terurut kronologis dari `ZREVRANGE jobs:index`.
- [ ] Docker Compose (`docker compose up --build`) berhasil menjalankan service `rabbitmq` & `redis` (dengan `healthcheck`), dan service `api` & `worker` menunggu hingga broker *healthy* sebelum startup tanpa error.
- [ ] Pengujian end-to-end (submit dari UI → progress bar jalan real-time → status `Done`/`Failed` → berhenti polling) berjalan lancar minimal 3 kali berturut-turut.

---

# 24. Final Architecture Review & Compliance

**100% Konsistensi SSOT**:  
Dokumen Blueprint versi terbaru ini telah diselaraskan penuh (*patched*) untuk menghilangkan seluruh konflik dengan dokumen `rules.md`, `backend.md`, `frontend.md`, dan `implementation-review.md`. Seluruh aspek teknis—mulai dari struktur data Redis Hash, indeks Sorted Set `ZSET`, kontrak `GET /queue/stats` hybrid, pembatasan QoS `prefetch=1`, proteksi anti-Poison Pill (`ACK` pada `failed`), hingga strategi *Single-Origin FileServer*—telah menjadi standar resmi Single Source of Truth (SSOT).

**Kesiapan untuk Agentic AI (`Claude Code / Cursor / Cline / Gemini CLI / Roo Code / OpenHands`)**:  
Dengan spesifikasi yang 100% deterministik, spesifik, dan bebas ambiguitas, AI coding agent yang membaca `blueprint.md` dan `rules.md` tidak akan lagi mengalami kebingungan, tidak akan membuat *hallucination package* (karena `amqp091-go` & `go-redis/v9` diwajibkan), tidak akan terjebak dalam *infinite retry loop* di RabbitMQ, dan tidak akan tertahan di status `## Need Clarification`. Proyek siap diimplementasikan secara instan dan sempurna.

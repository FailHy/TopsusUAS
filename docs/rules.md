# Project Implementation Rules

Version: 1.0  
Status: Active  
Priority: Highest (After System Prompt)

---

# 1. Purpose

Dokumen ini mendefinisikan aturan implementasi yang WAJIB dipatuhi selama pengembangan proyek.

Seluruh Agent AI, Developer, maupun Contributor harus mengikuti aturan ini agar implementasi tetap konsisten, mudah dipelihara, dan sesuai dengan desain sistem.

---

# 2. Single Source of Truth (SSOT)

Dokumen berikut merupakan sumber kebenaran utama proyek.

1. docs/blueprint.md
2. docs/rules.md

Jika terdapat konflik:

Blueprint → lebih tinggi prioritasnya dibanding implementasi.

Implementasi harus mengikuti Blueprint.

---

# 3. Implementation Principles

Seluruh implementasi harus memenuhi prinsip berikut:

- Correctness over speed
- Readability over cleverness
- Maintainability over shortcuts
- Simplicity over unnecessary complexity
- Consistency across all modules
- Modular architecture
- Separation of Concerns

Jangan melakukan overengineering.

---

# 4. Scope Control

AI TIDAK BOLEH:

- menambah fitur baru
- menghapus requirement
- mengubah requirement
- mengubah workflow
- mengubah API
- mengubah arsitektur
- mengubah struktur folder
- mengganti teknologi
- melakukan redesign sistem

kecuali diminta secara eksplisit oleh pengguna.

---

# 5. Conflict Resolution

Jika implementasi menemukan:

- requirement yang ambigu
- requirement bertentangan
- informasi yang belum tersedia
- dependency yang tidak dijelaskan
- desain yang tidak konsisten

MAKA:

STOP.

Buat bagian:

## Need Clarification

Jelaskan:

- masalah
- penyebab
- dampak
- opsi solusi

Jangan membuat asumsi sendiri.

---

# 6. Technology Stack & Official Libraries

WAJIB menggunakan teknologi dan library yang telah ditentukan pada Blueprint.

Tidak boleh mengganti framework atau library utama tanpa persetujuan.

**Library Resmi Golang (Wajib)**:
- RabbitMQ Client: `github.com/rabbitmq/amqp091-go` (Dilarang menggunakan `streadway/amqp` atau library deprecated lainnya)
- Redis Client: `github.com/redis/go-redis/v9` (Dilarang menggunakan versi `v8` ke bawah)
- HTTP Router: Standard library `net/http` Go 1.22+ (dengan *method-based routing* `GET /jobs/{id}`) atau `github.com/go-chi/chi/v5`
- Logger: Standard library `log/slog`

---

# 7. Coding Standards

Seluruh kode harus:

- clean
- modular
- readable
- reusable
- maintainable
- production-style
- idiomatic

Gunakan naming convention yang konsisten.

Hindari:

- duplicated code
- hardcode
- magic number
- global variable yang tidak diperlukan

---

# 8. Backend Rules

Backend harus mengikuti prinsip berikut:

- RESTful API dengan HTTP Status Code yang tepat (`201`, `200`, `400`, `404`, `500`)
- Layered Architecture (`backend/cmd`, `backend/internal`)
- Business Logic berada di Service
- Handler hanya menerima request, memvalidasi input, memanggil service, dan mengembalikan response JSON
- Repository hanya mengakses data (Redis Hash & ZSet via `go-redis/v9`)
- Queue hanya menangani publish dan consume (`amqp091-go`) dengan QoS Prefetch = 1
- Config dipisahkan dari kode bisnis dan dimuat dari Environment Variables (`.env`)
- **Static File Serving**: API (`backend/cmd/api`) WAJIB menyediakan handler `http.FileServer` pada rute root (`/`) yang melayani file statis dari folder `frontend/` (Option A - Single Origin) untuk mengeliminasi kendala CORS.

Jangan mencampurkan beberapa tanggung jawab dalam satu file.

---

# 9. Frontend Rules

Frontend harus:

- responsive
- sederhana
- mudah dipahami
- menggunakan endpoint yang tersedia
- tidak membuat endpoint baru

UI harus konsisten.

Tidak boleh membuat business logic yang seharusnya berada di backend.

---

# 10. RabbitMQ Rules

Gunakan:

- manual acknowledgement (`msg.Ack(false)`)
- durable queue (`job_queue` durable=true)
- graceful shutdown dan connection retry saat startup
- **Quality of Service (`Channel.Qos`)**: Worker WAJIB menetapkan prefetch count = 1 (`channel.Qos(1, 0, false)`) sebelum consume, agar distribusi beban antrean merata antar worker (*Fair Dispatch*).

**Aturan Penanganan Error & Poison Pill Prevention (`Transient vs Permanent Error`)**:
- **Transient Error (Kesalahan Sementara)**: Koneksi jaringan terputus singkat atau Redis timeout milidetik. Worker dapat melakukan retry lokal dengan exponential backoff atau `NACK(requeue=false)` / requeue terbatas.
- **Permanent Error (Kesalahan Permanen)**: Payload JSON rusak, tipe job tidak valid, atau pemrosesan simulasi gagal (*fatal logic error*).  
  **WAJIB**: Worker harus mengubah status di Redis menjadi `failed` (`status=failed`, `progress=0`), melakukan `INCR queue:stats:failed`, dan mengirimkan **`Manual ACK` (`msg.Ack(false)`)**!  
  **DILARANG KERAS** melakukan `NACK requeue=true` untuk error permanen karena akan memicu **Poison Pill Infinite Requeue Loop** (pesan rusak berputar tanpa henti, memakan 100% CPU, dan memblokir queue).

Jangan mengimplementasikan fitur lanjutan seperti:

- Dead Letter Queue kompleks
- Complex Exchange
- Retry Policy berjenjang rumit
- Multiple Queue

kecuali memang diminta.

---

# 11. Redis Rules

Redis digunakan sebagai:

- status & progress store (`job:{id}` Hash)
- chronological indexing (`jobs:index` Sorted Set)
- atomic counter (`queue:stats:done`, `queue:stats:failed`)

Bukan sebagai database permanen jangka panjang (meskipun disarankan mengaktifkan AOF persistence di Docker saat demo).

**Struktur Wajib (Sesuai Blueprint Poin 11)**:
- **Redis Hash (`job:{id}`)**: Menyimpan atribut `id`, `type`, `payload`, `status`, `progress` (0..100), `created_at`, dan `updated_at`. Dilarang memecah menjadi multi-key string terpisah untuk menghindari *N+1 query problem*.
- **Redis Sorted Set (`ZSET jobs:index`)**: Menyimpan `job_id` sebagai *member* dan timestamp `created_at` sebagai *score*. Pengambilan daftar job menggunakan `ZREVRANGE`.
- **Atomic Counter (`queue:stats:done` & `queue:stats:failed`)**: Di-update menggunakan perintah `INCR` oleh Worker saat job selesai (`done`) atau gagal (`failed`).

---

# 12. API Rules

Seluruh endpoint harus sesuai Blueprint dan menerapkan **HTTP Status Code** yang akurat:

- `POST /jobs` → `201 Created` (Sukses submit job ke Redis Hash & RabbitMQ), `400 Bad Request` (Validasi input/payload gagal), `500 Internal Server Error` (Broker publish error)
- `GET /jobs/{id}` → `200 OK` (Detail job beserta `progress` dari `HGETALL job:{id}`), `404 Not Found` (ID tidak ditemukan di Redis Hash)
- `GET /jobs` → `200 OK` (Daftar seluruh job terurut kronologis dari `ZREVRANGE jobs:index`)
- `GET /queue/stats` → `200 OK` (Statistik hybrid: `{"queued": int, "processing": int, "done": int, "failed": int}` di mana `queued/processing` dari RabbitMQ API/channel dan `done/failed` dari Redis Atomic Counter)
- `GET /health` → `200 OK` / `503 Service Unavailable`

Tidak boleh:

- mengubah URL
- mengubah method
- mengubah response schema (wajib menyertakan `progress` pada endpoint job)

Gunakan:

- HTTP Status Code yang benar
- JSON response konsisten
- error message yang informatif

---

# 13. Error Handling

Seluruh error harus:

- ditangani
- dicatat pada log
- tidak menyebabkan aplikasi crash
- tidak mengekspos informasi sensitif

---

# 14. Logging

Gunakan logging yang konsisten.

Minimal mencatat:

- startup
- shutdown
- request
- response error
- RabbitMQ publish
- RabbitMQ consume
- Redis operation
- worker execution

---

# 15. Security & Environment Rules

Minimal implementasikan:

- input validation (tolak payload kosong / format salah dengan HTTP 400)
- environment variables untuk seluruh konfigurasi port, URL broker, dan path statis
- sanitasi input
- proper error response (tanpa stack trace)

**Standar File `.env.example` (Wajib Ada di Repository)**:
Setiap developer/AI wajib menyertakan `.env.example` di dalam `backend/` berisikan spesifikasi standar:
```env
SERVER_PORT=8080
RABBITMQ_URL=amqp://guest:guest@rabbitmq:5672/
REDIS_URL=redis:6379
STATIC_DIR=../frontend
LOG_LEVEL=info
APP_ENV=development
```

Tidak perlu:

- JWT
- OAuth
- RBAC

karena berada di luar scope proyek.

---

# 16. Documentation Rules

Seluruh dokumentasi menggunakan Markdown.

Diagram menggunakan Mermaid.

Komentar kode hanya diberikan apabila diperlukan.

---

# 17. Testing Rules

Sebelum implementasi dianggap selesai, pastikan:

- seluruh endpoint berjalan
- RabbitMQ bekerja
- Redis bekerja
- Worker berjalan
- Docker Compose berhasil dijalankan
- tidak ada error startup

---

# 18. Performance Rules

Prioritaskan:

- response cepat
- kode sederhana
- dependency minimal

Jangan melakukan optimisasi prematur.

---

# 19. Definition of Success

Implementasi dianggap berhasil apabila:

- sesuai Blueprint
- seluruh fitur Must Have selesai
- tidak terdapat perubahan requirement
- aplikasi dapat dijalankan melalui Docker Compose
- backend dan frontend terintegrasi
- demo dapat dilakukan tanpa error

---

# 20. AI Behaviour Rules

Selama implementasi, AI WAJIB:

- membaca Blueprint sebelum menulis kode
- menjelaskan keputusan teknis yang penting
- mempertahankan konsistensi arsitektur
- menghindari asumsi
- berhenti jika menemukan konflik
- memberikan rekomendasi tanpa mengubah desain secara sepihak

---

# 21. Output Rules

Setiap tahap implementasi harus menghasilkan:

1. Ringkasan pekerjaan
2. File yang dibuat atau diubah
3. Penjelasan implementasi
4. Cara menjalankan
5. Hasil validasi
6. Daftar pekerjaan berikutnya

---

# 22. Change Management

Blueprint hanya boleh diubah apabila:

- diminta secara eksplisit oleh pengguna
- ditemukan kesalahan desain yang signifikan
- terdapat perubahan requirement resmi

Seluruh perubahan harus dijelaskan beserta alasan teknisnya.

---

# 23. Final Rule

Blueprint adalah kontrak implementasi.

Jika implementasi dan Blueprint berbeda, maka implementasi dianggap salah sampai ada instruksi baru dari pengguna.

Tidak diperbolehkan melakukan improvisasi terhadap requirement tanpa persetujuan pengguna.

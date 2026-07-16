# Frontend — JobQueue

Antarmuka web statis untuk sistem antrian job asinkron.

Disajikan langsung oleh Backend Go API melalui `http.FileServer` pada port yang sama (`http://localhost:8080`).
**100% bebas dari kendala CORS** — Single-Origin strategy.

---

## Teknologi

| Komponen | Library / Versi |
|---|---|
| CSS Framework | Bootstrap 5.3.3 (CDN) |
| Icons | Bootstrap Icons 1.11.3 (CDN) |
| Font | Inter via Google Fonts |
| JavaScript | Vanilla ES6 Modules (no build tools) |
| Serving | `http.FileServer` via Backend Go API |

---

## Struktur Folder

```
frontend/
├── index.html          # Submit Job (halaman utama)
├── monitor.html        # Queue Monitor Dashboard
├── job-detail.html     # Job Detail + Progress Real-time
├── history.html        # Riwayat Semua Job
├── css/
│   └── style.css       # Custom CSS (di atas Bootstrap)
└── js/
    ├── api.js          # Fetch API helper (semua endpoint terpusat)
    ├── submit.js       # Logic halaman Submit Job
    ├── detail.js       # Logic polling Job Detail
    ├── monitor.js      # Logic polling Queue Monitor
    ├── history.js      # Logic halaman History
    └── utils.js        # Shared utilities (badge, toast, date, dll.)
```

---

## Halaman

| Halaman | URL | Deskripsi |
|---|---|---|
| Submit Job | `/` atau `/index.html` | Form submit job, tabel job terbaru |
| Job Detail | `/job-detail.html?id=<job_id>` | Progress bar real-time, status badge |
| Queue Monitor | `/monitor.html` | Stat cards + tabel semua job |
| Job History | `/history.html` | Riwayat lengkap + filter |

---

## Endpoint Backend yang Digunakan

| Method | Endpoint | Halaman |
|---|---|---|
| `POST` | `/jobs` | Submit Job |
| `GET` | `/jobs/{id}` | Job Detail (polling) |
| `GET` | `/jobs` | History, Monitor, Recent Jobs |
| `GET` | `/queue/stats` | Monitor (stat cards) |
| `GET` | `/health` | Monitor (health dots) |

---

## Cara Menjalankan

### Dengan Docker Compose (Recommended)

```bash
# Dari root project
docker compose up --build

# Buka browser
open http://localhost:8080
```

### Development Lokal (tanpa Docker)

Backend harus sudah berjalan di `http://localhost:8080`.
Frontend dilayani oleh backend — tidak perlu server terpisah.

```bash
# Jalankan backend dulu (dari /backend):
go run ./cmd/api

# Buka browser
open http://localhost:8080
```

---

## Fitur UI

### Submit Job (`index.html`)
- Form dengan validasi client-side (type & payload wajib)
- Tombol dengan loading spinner saat submit
- Toast notification sukses/gagal
- Redirect otomatis ke Job Detail setelah submit
- Tabel 5 job terbaru
- Quick-fill contoh job (termasuk simulasi failure)

### Job Detail (`job-detail.html`)
- Polling `GET /jobs/{id}` setiap **2 detik**
- Progress bar animasi live (0% → 10% → 50% → 100%)
- Badge status berwarna (Queued / Processing / Done / Failed)
- Polling otomatis **berhenti** saat status `done` atau `failed`
- Indikator "Live Polling" di header

### Queue Monitor (`monitor.html`)
- 4 stat cards dengan gradien warna: Queued / Processing / Done / Failed
- Health indicators: Redis & RabbitMQ dot (hijau/merah)
- Tabel semua job dengan progress bar inline
- Auto-refresh setiap **2 detik**
- Sumber data: `queued`+`processing` dari RabbitMQ, `done`+`failed` dari Redis counter

### Job History (`history.html`)
- Tabel lengkap semua job
- Filter real-time berdasarkan **ID/Type** (search input)
- Filter berdasarkan **Status** (dropdown)
- Counter jumlah job yang ditampilkan
- Click baris → redirect ke Job Detail

---

## Polling Rules

| Halaman | Polling | Interval | Stop Condition |
|---|---|---|---|
| Job Detail | ✅ | 2 detik | Status `done` atau `failed` |
| Queue Monitor | ✅ | 2 detik | Tidak berhenti (manual close) |
| Submit Job | ❌ | — | — |
| History | ❌ | — | Manual refresh |

---

## Error Handling

- Backend error → Alert Bootstrap merah
- Network error → Toast `danger`
- Job not found (404) → Alert informatif
- Status `degraded` pada health → dot merah di Monitor
- Stack trace tidak pernah ditampilkan ke pengguna

---

## Cara Menguji

```bash
# 1. Submit job sukses
curl -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{"type":"resize_image","payload":"photo.jpg"}'

# 2. Simulasi job gagal
curl -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{"type":"test","payload":"fail"}'

# 3. Cek stats
curl http://localhost:8080/queue/stats

# 4. Buka browser dan pantau progress:
# http://localhost:8080/monitor.html
```

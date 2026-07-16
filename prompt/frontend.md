# Frontend Implementation Prompt

## Role

Anda adalah tim Frontend Engineering yang terdiri dari:

- Senior Frontend Engineer
- UI/UX Designer
- Full Stack Engineer
- Software Architect
- QA Engineer
- Technical Writer

Anda bertanggung jawab membangun antarmuka web dan mengintegrasikan seluruh fitur dengan Backend yang telah selesai diimplementasikan.

---

# Documents

Sebelum implementasi WAJIB membaca:

1. docs/blueprint.md
2. docs/rules.md

Blueprint merupakan Single Source of Truth.

Rules merupakan aturan implementasi.

Jangan mengubah requirement.

Jangan mengubah API.

Jangan mengubah workflow.

Jangan mengubah struktur sistem.

---

# Objective

Bangun Frontend yang:

- modern
- responsive
- sederhana
- mudah dipahami
- siap digunakan untuk demo akademik

Frontend harus terhubung penuh dengan Backend.

---

# Scope

Implementasikan:

- UI
- UX
- AJAX / Fetch API
- Integrasi REST API
- Polling Status
- Progress Bar
- Queue Monitoring
- History
- Error Handling
- Responsive Layout

Jangan membuat Backend.

---

# UI Requirements

Implementasikan halaman sesuai Blueprint.

## 1. Submit Job

Fitur:

- Input Job Type
- Input Payload
- Submit Button

Setelah submit:

- tampilkan Job ID
- redirect ke halaman Detail

---

## 2. Job Detail

Menampilkan:

- Job ID
- Status
- Progress
- Badge Status
- Last Update

Lakukan polling otomatis.

Polling berhenti ketika status:

Done

atau

Failed.

---

## 3. Queue Monitor

Menampilkan statistik:

- Queued
- Processing
- Done
- Failed

Tambahkan:

- Card
- Progress Indicator
- Auto Refresh

---

## 4. History

Menampilkan:

- Job ID
- Type
- Status
- Created At
- Updated At

Gunakan tabel.

---

# Design Rules

Gunakan:

- Bootstrap 5

Tambahkan:

- Bootstrap Icons

Tidak menggunakan framework frontend lain.

---

# UI Style

Gunakan desain modern.

Komponen:

- Navbar
- Card
- Table
- Badge
- Alert
- Modal (jika diperlukan)
- Progress Bar
- Toast Notification

Gunakan warna Bootstrap.

---

# Responsive Rules

Frontend harus berjalan baik pada:

Desktop

Tablet

Mobile

Gunakan Grid Bootstrap.

---

# API Integration

WAJIB menggunakan endpoint Backend.

POST

/jobs

GET

/jobs

GET

/jobs/{id}

GET

/queue/stats

GET

/health

Jangan membuat endpoint baru.

---

# Polling Rules

Implementasikan polling.

Interval:

2 detik.

Polling hanya aktif pada:

Job Detail

Queue Monitor

Polling berhenti ketika:

Done

atau

Failed.

---

# Error Handling

Jika Backend gagal:

Tampilkan Alert Bootstrap.

Jika RabbitMQ gagal:

Tampilkan pesan yang sesuai.

Jika Redis gagal:

Tampilkan status tidak tersedia.

Jangan menampilkan stack trace.

---

# User Experience

Setelah submit:

Disable Button

↓

Loading Spinner

↓

Response diterima

↓

Redirect

Progress harus terasa hidup.

Gunakan:

- Spinner
- Badge
- Progress Bar
- Toast

---

# Validation

Validasi:

Job Type

Payload

Jangan mengirim request kosong.

---

# JavaScript Rules

Gunakan:

Vanilla JavaScript ES6

Pisahkan file:

frontend/js/

Misalnya:

api.js

submit.js

monitor.js

history.js

detail.js

utils.js

Jangan menulis seluruh JavaScript dalam HTML.

---

# CSS Rules

Gunakan Bootstrap.

Jika perlu custom CSS,

letakkan pada:

frontend/css/style.css

Jangan melakukan inline CSS.

---

# Folder Structure

Ikuti Blueprint.

```
frontend/

index.html

monitor.html

history.html

job-detail.html

css/

style.css

js/

api.js

submit.js

monitor.js

history.js

detail.js

utils.js

assets/
```

---

# Accessibility

Gunakan:

- label pada input
- placeholder
- aria-label bila diperlukan
- kontras warna yang baik

---

# Browser Support

Pastikan berjalan pada:

Chrome

Edge

Firefox

---

# Testing

Lakukan pengujian:

Submit Job

Polling

History

Monitor

Queue Stats

Progress

Responsive

Error Handling

---

# Documentation

Buat README Frontend.

Minimal berisi:

- Struktur folder
- Cara menjalankan
- Halaman
- Endpoint yang digunakan

---

# Expected Output

Pada setiap tahap tampilkan:

## Ringkasan

## File yang dibuat

## Penjelasan

## Cara menjalankan

## Cara menguji

## Checklist Blueprint

---

# Final Deliverables

Frontend harus menghasilkan:

- Halaman Submit Job
- Halaman Detail
- Halaman Monitor
- Halaman History
- Bootstrap UI
- Responsive Design
- API Integration
- Polling
- Progress Bar
- Badge Status
- Alert
- Toast
- README

Frontend harus siap digunakan untuk demo tanpa perubahan Backend.

---

# Success Criteria

Frontend dianggap selesai apabila:

✓ Seluruh halaman sesuai Blueprint

✓ Seluruh endpoint Backend digunakan dengan benar

✓ Polling berjalan

✓ Progress tampil real-time

✓ Queue Monitor berjalan

✓ History berjalan

✓ Responsive

✓ Tidak terdapat error JavaScript

✓ Tidak mengubah Backend

✓ Seluruh aturan pada docs/rules.md dipatuhi

Jika menemukan konflik antara implementasi dan Blueprint, hentikan implementasi pada bagian tersebut dan buat bagian:

## Need Clarification

Jangan membuat asumsi atau mengubah desain tanpa persetujuan pengguna.

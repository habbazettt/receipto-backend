# RECEIPTO BACKEND DEVELOPMENT PLAN

## EPIC 1 — Core Platform Foundation

**Tujuan:** Menyediakan fondasi teknis untuk seluruh backend.

**Checklist (Ordered):**

* [x] Setup repository & struktur proyek (Go + Fiber)
* [ ] Setup Docker Compose (App, PostgreSQL, MinIO, PaddleOCR)
* [ ] Setup environment variables (`.env.example`)
* [ ] Implementasi config loader
* [ ] Setup structured logger
* [ ] Setup rate limiting middleware (global + per-route, configurable)
* [ ] Inisialisasi database (GORM)
* [ ] Tambahkan API numeric status codes (`internal/consts/api_status.go`)
* [ ] Tambahkan standar response helper (success/error envelope)
* [ ] Integrasi Swagger/OpenAPI (akses di `/docs`)

## EPIC 2 — Authentication & Authorization

**Tujuan:** Membangun sistem autentikasi modern yang aman.

**Checklist (Ordered):**

* [ ] Registrasi user (email + password hashed)
* [ ] Login user (email + password)
* [ ] Implementasi Google OAuth2 login
* [ ] Generate JWT token
* [ ] Implementasi JWT middleware untuk protected routes
* [ ] Implementasi endpoint “Get Current User”

---

## EPIC 3 — Receipt Processing Pipeline

**Tujuan:** Memproses struk menjadi data terstruktur.

**Checklist (Ordered):**

* [ ] Endpoint upload struk (multipart)
* [ ] Penyimpanan file struk ke MinIO
* [ ] Integrasi PaddleOCR → ekstraksi `raw_text`
* [ ] Simpan hasil OCR ke database
* [ ] Parse merchant
* [ ] Parse tanggal transaksi
* [ ] Parse total pembayaran
* [ ] Simpan `parsed_json` ke database
* [ ] Auto-category (rule-based)
* [ ] Simpan predicted_category
* [ ] Endpoint koreksi kategori oleh user
* [ ] Simpan labeled data (dataset ML)

---

## EPIC 4 — Transaction Management

**Tujuan:** Mengelola transaksi keuangan pengguna.

**Checklist (Ordered):**

* [ ] Auto-create transaksi dari receipt yang sudah diparse
* [ ] Link receipt → transaction
* [ ] Create transaksi manual
* [ ] Update transaksi manual
* [ ] Delete transaksi manual
* [ ] Listing transaksi (filter + pagination)

---

## EPIC 5 — Budgeting

**Tujuan:** Memberikan kontrol pengeluaran bagi pengguna.

**Checklist (Ordered):**

* [ ] Create budget per kategori
* [ ] Update budget
* [ ] Delete budget
* [ ] Hitung progress budget (used, remaining, percent)

---

## EPIC 6 — Income Tracking

**Tujuan:** Mengelola data pemasukan.

**Checklist (Ordered):**

* [ ] Create income record
* [ ] Update income record
* [ ] Delete income record
* [ ] Listing income

---

## EPIC 7 — Savings Goals

**Tujuan:** Mengatur dan memantau target tabungan pengguna.

**Checklist (Ordered):**

* [ ] Create savings goal
* [ ] Update savings goal
* [ ] Delete savings goal

---

## EPIC 8 — Reporting & Insights

**Tujuan:** Menyediakan analitik finansial berbasis data.

**Checklist (Ordered):**

* [ ] Summary pengeluaran bulanan
* [ ] Breakdown kategori bulanan
* [ ] Top merchants
* [ ] Tren pengeluaran bulanan
* [ ] Perbandingan month-over-month
* [ ] Export transaksi ke CSV

---

## EPIC 9 — Machine Learning Enhancement (Optional)

**Tujuan:** Meningkatkan akurasi kategorisasi pengeluaran.

**Checklist (Ordered):**

* [ ] Export dataset hasil koreksi user
* [ ] Data cleaning untuk training
* [ ] Train baseline classifier kategori
* [ ] Deploy classifier microservice
* [ ] Integrasi prediksi kategori ke backend

---

## EPIC 10 — System Hardening & Documentation

**Tujuan:** Menyempurnakan kualitas operasional sistem.

**Checklist (Ordered):**

* [ ] Standarisasi error response di seluruh API
* [ ] Tingkatkan structured logging (key events & metrics)
* [ ] Finalisasi dokumentasi API (Swagger)
* [ ] Buat collection Postman/ThunderClient

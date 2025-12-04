# **Receipto Backend Roadmap**

Dokumen ini berfungsi sebagai blueprint pengembangan backend Receipto. Roadmap disusun berdasarkan EPIC, fitur, serta prioritas implementasi yang terstruktur dan mudah dieksekusi.

---

# **EPIC 1 — Core Platform Foundation**

Tujuan: Membangun fondasi teknis backend yang aman, stabil, dan scalable.

### Checklist

* [x] Setup repository dan struktur proyek (Go + Fiber)
* [x] Setup Docker Compose (App, PostgreSQL, MinIO, OCR service)
* [x] Setup environment variables (`.env.example`)
* [x] Implementasi config loader
* [x] Setup structured logger (Zap)
* [x] Setup rate limiting middleware
* [x] Inisialisasi Database (GORM) + AutoMigrate (dev mode)
* [x] Tambahkan API numeric status codes (`internal/consts/api_status.go`)
* [x] Tambahkan standar response envelope (success & error)
* [x] Integrasi Swagger/OpenAPI (`/docs`)
* [x] Setup folder structure untuk routes + controllers
* [x] Setup adminer, prometheus dan grafana

---

# **EPIC 2 — Authentication & Authorization**

Tujuan: Menyediakan autentikasi modern, aman, dan fleksibel.

### Checklist

* [x] Registrasi user (email + password hash)
* [x] Login user (email + password)
* [x] Implementasi Google OAuth2 login
* [ ] Tautkan OAuthAccount ke User
* [ ] Generate JWT access tokens
* [ ] JWT middleware untuk protected routes
* [ ] Endpoint “Get Current User”
* [ ] Password reset flow (email-based)
* [ ] Akun lockout & brute-force protection
* [ ] Logout (token invalidation optional)

---

# **EPIC 3 — Receipt Processing Pipeline**

Tujuan: Mengubah struk mentah menjadi data terstruktur & siap dianalisis.

### Checklist

* [ ] Endpoint upload struk (multipart)
* [ ] Validasi file (ukuran, tipe MIME)
* [ ] Upload file ke MinIO
* [ ] Queue background job untuk OCR
* [ ] Worker memanggil OCR → simpan `raw_text`
* [ ] Parsing merchant (rule-based)
* [ ] Parsing tanggal transaksi
* [ ] Parsing total pembayaran
* [ ] Generate structured `parsed_json`
* [ ] Predict category (rule-based baseline)
* [ ] Simpan `predicted_category` + confidence
* [ ] Endpoint koreksi kategori oleh user
* [ ] Simpan labeled data ke tabel `labeled_data`
* [ ] Idempotency key untuk upload (opsional)
* [ ] Duplicate detection (opsional)

---

# **EPIC 4 — Transaction Management**

Tujuan: Mengelola transaksi personal finance secara lengkap.

### Checklist

* [ ] Auto-create transaksi dari parsed receipt
* [ ] Link receipt → transaction
* [ ] Create transaksi manual
* [ ] Update transaksi
* [ ] Delete transaksi
* [ ] Listing transaksi (+ pagination & filtering)
* [ ] Audit log untuk perubahan transaksi

---

# **EPIC 5 — Budgeting**

Tujuan: Memberikan kontrol pengeluaran berbasis kategori.

### Checklist

* [ ] Buat budget per kategori
* [ ] Update budget
* [ ] Delete budget
* [ ] Hitung progress (spent vs limit)
* [ ] Summary budget bulanan

---

# **EPIC 6 — Income Tracking**

Tujuan: Melacak pemasukan pengguna.

### Checklist

* [ ] Create income record
* [ ] Update income record
* [ ] Delete income record
* [ ] Listing income
* [ ] Summary pemasukan bulanan

---

# **EPIC 7 — Savings Goals**

Tujuan: Membantu pengguna mencapai target tabungan.

### Checklist

* [ ] Create savings goal
* [ ] Update savings goal
* [ ] Delete savings goal
* [ ] Progress calculation (current vs target)

---

# **EPIC 8 — Reporting & Insights**

Tujuan: Menyediakan analitik keuangan yang mudah dipahami.

### Checklist

* [ ] Summary pengeluaran bulanan
* [ ] Breakdown kategori bulanan
* [ ] Top merchants
* [ ] Tren pengeluaran month-over-month
* [ ] Export transaksi ke CSV
* [ ] Real-time dashboard (opsional caching via Redis)

---

# **EPIC 9 — Machine Learning Enhancement (Optional)**

Tujuan: Meningkatkan akurasi kategorisasi transaksi.

### Checklist

* [ ] Export dataset `labeled_data` untuk training
* [ ] Cleaning & preprocessing pipeline
* [ ] Train baseline classifier
* [ ] Deploy ML model (microservice)
* [ ] Integrasikan prediksi ML ke receipt pipeline
* [ ] Model versioning

---

# **EPIC 10 — System Hardening & Documentation**

Tujuan: Menyempurnakan keamanan, keandalan, dan dokumentasi sistem.

### Checklist

* [ ] Standardize error responses (JSON schema + codes)
* [ ] Tingkatkan structured logging (event logs, audit logs)
* [ ] Dokumentasi lengkap API (Swagger)
* [ ] Tambahkan monitoring (Grafana-ready)
* [ ] Backup strategy (Postgres + MinIO snapshots)
* [ ] Postman/ThunderClient collection
* [ ] Production deployment guide

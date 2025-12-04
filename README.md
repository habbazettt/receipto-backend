
# 📄 Receipto Backend

**Smart Receipt Scanner & Personal Finance Management API**

Receipto adalah backend service yang memproses foto struk belanja menjadi data transaksi yang terstruktur dan dapat dianalisis. Sistem ini menggabungkan OCR, rule-based parsing, financial categorization, dan fitur manajemen keuangan seperti budgeting, income tracking, dan financial reports.

Dirancang sebagai platform scalable dengan arsitektur modular modern menggunakan Go, Fiber, PostgreSQL, dan MinIO.

---

## 🚀 Key Features

### 1) Authentication & Security

* Email/password authentication
* Google OAuth2 login
* JWT-based authorization
* Rate limiting middleware (anti spam/abuse)
* Standardized API responses (numeric status codes)

### 2) Receipt Processing Pipeline

* Upload struk (multipart)
* Object storage using MinIO
* OCR processing via PaddleOCR
* Structured parsing: merchant, date, total amount
* Automatic category prediction (rule-based)
* User corrections for category labeling
* Automatic transaction creation

### 3) Financial Management

* Manual transactions (CRUD)
* Budget management (per category)
* Income tracking
* Savings goals
* Filtered & paginated transaction listing

### 4) Reporting & Insights

* Monthly financial summary
* Category breakdown
* Top merchants
* Spending trends (MoM)
* CSV export for transactions

### 5) Machine Learning Enhancement (Optional)

* Labeled dataset export
* Baseline classifier training
* Microservice classification model
* Hybrid rule-based + ML inference pipeline

---

## 🛠️ Tech Stack

### Core Backend

* **Language**: Go (Golang)
* **Framework**: Fiber
* **ORM**: GORM
* **Documentation**: Swagger / OpenAPI
* **Config & Logging**: Modular config loader + structured logging

### Storage & Processing

* **Database**: PostgreSQL
* **Object Storage**: MinIO (S3-compatible)
* **OCR Engine**: PaddleOCR

### Security & Reliability

* **JWT Authentication**
* **Google OAuth2 Login**
* **Rate Limiting Middleware**
* **Standardized API Responses with Numeric Status Codes**

### Infrastructure

* **Containerization**: Docker + Docker Compose
* **Local Development**: MinIO console, PostgreSQL container, PaddleOCR container

---

## 🔍 Observability & Developer Tools

Receipto menyediakan serangkaian tools untuk memudahkan debugging, monitoring, dan inspeksi database selama development.

### **1) Adminer (Database GUI)**

Interface ringan untuk mengakses PostgreSQL secara langsung.

**URL:**

```
http://localhost:8081
```

**Fungsi:**

* Browse dan modifikasi tabel
* Eksekusi SQL query
* Inspeksi schema dan relasi
* Debug data transaksi, receipts, budgeting, dll.

---

### **2) Prometheus (Metrics Scraping & Storage)**

Prometheus digunakan untuk mengumpulkan dan menyimpan metrics backend Receipto.

**URL:**

```
http://localhost:9090
```

**Fungsi:**

* Scrape endpoint `/metrics` dari backend
* Menyimpan time-series data untuk latency, request count, error rate, dll.
* Menjadi datasource utama untuk Grafana dashboards

Prometheus otomatis membaca konfigurasi dari:

```
monitoring/prometheus.yml
```

Metrics contoh yang disediakan backend:

* `receipto_http_requests_total`
* `receipto_http_request_duration_seconds`

---

### **3) Grafana (Dashboarding & Visualization)**

Digunakan untuk menampilkan analytics dan operational dashboards.

**URL:**

```
http://localhost:3000
```

**Fungsi:**

* Dashboard visual untuk throughput, latency, error rate
* Dashboard untuk monitoring apps selama pipeline OCR & parsing berjalan
* Bisa digunakan untuk membuat analytics internal (non-finance)

Grafana membaca Prometheus sebagai data source dengan URL internal:

```
http://prometheus:9090
```

---

### **4) Backend Metrics Endpoint**

Backend expose endpoint Prometheus:

```
http://localhost:8080/metrics
```

Fungsi:

* Menyediakan raw metrics untuk Prometheus
* Endpoint tidak untuk konsumsi publik (dev–only)

Metrics yang tersedia:

* HTTP request count (per method, path, status)
* Request duration histogram
* Endpoint observability untuk debugging API

---

## 📡 Full Local Service URLs (Ringkasan)

| Service           | URL                                                            | Port | Fungsi                       |
| ----------------- | -------------------------------------------------------------- | ---- | ---------------------------- |
| **Backend API**   | [http://localhost:8080](http://localhost:8080)                 | 8080 | Core REST API /metrics /docs |
| **Swagger Docs**  | [http://localhost:8080/docs](http://localhost:8080/docs)       | 8080 | API Documentation            |
| **Metrics**       | [http://localhost:8080/metrics](http://localhost:8080/metrics) | 8080 | Prometheus metrics           |
| **PostgreSQL**    | localhost:5432                                                 | 5432 | Database                     |
| **Adminer**       | [http://localhost:8081](http://localhost:8081)                 | 8081 | DB GUI                       |
| **Prometheus**    | [http://localhost:9090](http://localhost:9090)                 | 9090 | Metrics scraping             |
| **Grafana**       | [http://localhost:3000](http://localhost:3000)                 | 3000 | Dashboards                   |
| **MinIO Console** | [http://localhost:9001](http://localhost:9001)                 | 9001 | Object Storage UI            |
| **MinIO API**     | [http://localhost:9000](http://localhost:9000)                 | 9000 | S3-compatible endpoints      |
| **PaddleOCR API** | [http://localhost:8866](http://localhost:8866)                 | 8866 | OCR Engine                   |

---

## 🔧 Architecture Overview (High-Level)

Receipto backend dibangun dengan pendekatan modular untuk memisahkan domain logic dan external integration:

```
Handlers (HTTP Layer)
    ↓
Services (Business Logic)
    ↓
Repositories (Database Access)
    ↓
Adapters (MinIO, OCR, ML)
    ↓
PostgreSQL / MinIO / PaddleOCR
```

Pendekatan ini memudahkan scalability, testability, serta integrasi komponen baru seperti ML classifier.

---

## 📚 API Documentation

Swagger UI tersedia pada endpoint:

```
/docs/index.html
```

Mencakup:

* Auth (email login & Google OAuth)
* Receipt processing pipeline
* Transactions, budgets, income, and savings goals
* Reporting endpoints

---

## 📦 Project Roadmap (EPIC Overview)

Project dikembangkan dalam EPIC terstruktur:

1. **Core Platform Foundation**
2. **Authentication & Authorization**
3. **Receipt Processing Pipeline**
4. **Transaction Management**
5. **Budgeting Module**
6. **Income Tracking**
7. **Savings Goals**
8. **Reporting & Insights**
9. **Machine Learning Enhancements**
10. **Stability, Observability & Documentation**

## 🏁 Status

Backend sedang dalam tahap pengembangan awal berdasarkan roadmap EPIC.

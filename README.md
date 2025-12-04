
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
/docs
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

Roadmap detail tersedia di dokumen project (Notion/GitHub Projects).

---

## 🧪 Testing Approach

* Unit tests untuk parser & transaction logic
* Integration tests untuk OCR → parse → save pipeline
* Test fixtures disimpan di `/tests/fixtures`

---

## 🏁 Status

Backend sedang dalam tahap pengembangan awal berdasarkan roadmap EPIC.

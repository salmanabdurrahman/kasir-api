# Kasir API

Kasir API adalah sistem point of sale (kasir) RESTful API yang dibangun menggunakan Go (Golang). API ini menyediakan fitur manajemen produk, kategori, transaksi, dan laporan penjualan untuk sistem kasir dengan menggunakan PostgreSQL sebagai database.

## Prasyarat

Pastikan sistem Anda memiliki:

- **Go**: versi 1.21 atau lebih baru
- **PostgreSQL**: versi 12 atau lebih baru
- **Git**: untuk cloning repository

## Quick Start

### 1. Clone Repository

```bash
git clone https://github.com/salmanabdurrahman/kasir-api.git
cd kasir-api
```

### 2. Install Dependencies

```bash
go mod tidy
```

### 3. Setup Environment

Buat file `.env` di root directory:

```env
DB_HOST=localhost
DB_USER=your_username
DB_PASSWORD=your_password  
DB_NAME=kasir_db
DB_PORT=5432
```

### 4. Setup Database

Buat database PostgreSQL:

```sql
CREATE DATABASE kasir_db;
```

### 5. Jalankan Aplikasi

```bash
go run cmd/api/main.go
```

Server akan berjalan di `http://localhost:8080`

## Development

### Hot Reload dengan Air

Install Air untuk development dengan hot reload:

```bash
go install github.com/air-verse/air@latest
```

Jalankan dengan hot reload:

```bash
air
```

### Build Production

Build aplikasi untuk production:

```bash
go build -o bin/kasir-api cmd/api/main.go
```

Jalankan binary:

```bash
./kasir-api
```

## Struktur Proyek

```
kasir-api/
├── cmd/
│   └── api/
│       └── main.go              # Entry point aplikasi
├── internal/
│   ├── config/
│   │   └── database.go          # Koneksi database PostgreSQL
│   ├── handlers/
│   │   ├── category_handler.go  # Handler untuk kategori
│   │   ├── product_handler.go   # Handler untuk produk
│   │   ├── transaction_handler.go # Handler untuk transaksi
│   │   └── report_handler.go    # Handler untuk laporan
│   ├── models/
│   │   ├── category.go          # Model kategori
│   │   ├── product.go           # Model produk
│   │   ├── transaction.go       # Model transaksi
│   │   ├── transaction_detail.go # Model detail transaksi
│   │   ├── checkout_item.go     # DTO untuk item checkout
│   │   └── checkout_request.go  # DTO untuk request checkout
│   ├── routes/
│   │   └── api.go               # Definisi routes API
│   ├── seeders/
│   │   └── seeder.go            # Data seeder
│   └── utils/
│       └── response/
│           └── response.go      # Helper untuk response JSON
├── tmp/                         # Build artifacts
├── go.mod                       # Go module dependencies
└── README.md                    # Dokumentasi proyek
```

## API Endpoints

### Products
- `GET /api/products` - Get all products (with optional ?name= filter)
- `GET /api/products/{id}` - Get product by ID
- `POST /api/products` - Create new product
- `PUT /api/products/{id}` - Update product
- `DELETE /api/products/{id}` - Delete product

### Categories
- `GET /api/categories` - Get all categories
- `GET /api/categories/{id}` - Get category by ID
- `POST /api/categories` - Create new category
- `PUT /api/categories/{id}` - Update category
- `DELETE /api/categories/{id}` - Delete category

### Transactions
- `GET /api/transactions` - Get all transactions
- `GET /api/transactions/{id}` - Get transaction by ID with details
- `POST /api/transactions` - Create new transaction (checkout)

### Reports
- `GET /api/report/hari-ini` - Get today's sales report
- `GET /api/report?start_date=2026-01-01&end_date=2026-02-01` - Get sales report by date range

### Health & Info
- `GET /health` - Check server health
- `GET /` - API information

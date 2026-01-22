# Kasir API

Kasir API adalah sistem point of sale (kasir) RESTful API yang dibangun menggunakan Go (Golang). API ini menyediakan fitur manajemen produk dan kategori untuk sistem kasir dengan menggunakan PostgreSQL sebagai database.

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
./bin/kasir-api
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
│   │   └── product_handler.go   # Handler untuk produk
│   ├── models/
│   │   ├── category.go          # Model kategori
│   │   └── product.go           # Model produk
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

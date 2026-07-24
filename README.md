# HaloGold Backend

REST API untuk transaksi beli dan jual emas, dibangun dengan Go dan PostgreSQL.

## Requirements

- Go 1.25 atau lebih baru
- PostgreSQL 14 atau lebih baru untuk menjalankan aplikasi secara lokal
- Docker Engine + Docker Compose v2, bila memakai Docker

## Run with Docker

```bash
docker compose up --build
```

API tersedia di `http://localhost:8080` dan Swagger UI di
`http://localhost:8080/swagger/index.html`.

Hentikan service dan hapus volume lokal bila diperlukan:

```bash
docker compose down -v
```

## Run locally

Siapkan konfigurasi lokal. Jangan commit file `.env`.

```bash
cp .env.example .env
```

Isi `DATABASE_URL`, JWT secrets, dan seed data sesuai environment Anda. JWT
access dan refresh secret harus berbeda dan masing-masing minimal 32 karakter.

Install dan verifikasi dependency:

```bash
go mod download
go mod verify
```

Jalankan migrasi, seed data, lalu API:

```bash
go run ./cmd/api migrate up
go run ./cmd/api seed
go run ./cmd/api serve
```

## Verification

```bash
go test ./...
go vet ./...
go build ./cmd/api
```

Untuk race detector gunakan:

```bash
go test -race ./...
```

## API and test tools

- Swagger UI: `http://localhost:8080/swagger/index.html`
- OpenAPI: [`docs/swagger.yaml`](docs/swagger.yaml)
- Postman collection: [`postman/HaloGold.postman_collection.json`](postman/HaloGold.postman_collection.json)
- Postman environment: [`postman/HaloGold.postman_environment.json`](postman/HaloGold.postman_environment.json)

Untuk menjalankan API regression collection, import collection dan environment
ke Postman, pilih environment yang sesuai, lalu gunakan Collection Runner.

## Documentation

Dokumentasi arsitektur, sequence diagram per endpoint, ERD, alur autentikasi,
logging, error handling, dan strategi testing tersedia di [`docs/README.md`](docs/README.md).

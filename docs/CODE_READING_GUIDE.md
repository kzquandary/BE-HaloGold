# Code Reading Guide

## Mulai dari mana?

Untuk memahami satu request, baca source dalam urutan ini:

1. `internal/adapter/inbound/http/router/router.go` — endpoint dan middleware yang aktif.
2. `internal/adapter/inbound/http/handler/*_handler.go` — parsing HTTP, validasi DTO, dan response.
3. `internal/application/port/inbound/*.go` — kontrak use case yang dipanggil handler.
4. `internal/application/usecase/*_service.go` — business rule utama.
5. `internal/application/port/outbound/*.go` — kontrak dependency yang dibutuhkan use case.
6. `internal/adapter/outbound/*` — implementasi PostgreSQL, JWT, bcrypt, dan Logrus.
7. `internal/bootstrap/container.go` — wiring concrete adapter ke interface.

## Contoh membaca `POST /buy`

```text
router.New
  -> middleware.Authentication
  -> TransactionHandler.Buy
  -> TransactionService.Buy
  -> TransactionService.activePrice
  -> GoldPriceRepository.GetActive
  -> mulDivRound
  -> TransactionUnitOfWork.WithinTransaction
  -> TransactionRepository.Create
  -> dto.MapTransaction
  -> response.Success
```

Buka [Transactions](features/05-transactions.md) untuk flowchart dan sequence diagram lengkap.

## Aturan dependency

- `domain` tidak boleh import framework atau driver.
- `application` hanya boleh import standard library dan package project sendiri.
- `adapter/inbound` boleh mengenal Gin, JSON, dan HTTP.
- `adapter/outbound` boleh mengenal pgx, JWT, bcrypt, dan Logrus.
- `bootstrap` adalah satu-satunya tempat yang memilih concrete implementation.

Aturan tersebut diuji oleh `internal/architecture/architecture_test.go`.

## Komentar source code

Setiap package memiliki `doc.go`. Setiap type, function, method, constant, dan test function memiliki GoDoc-style comment. Fungsi dengan beberapa tahap penting juga mempunyai inline comments yang menjelaskan alasan bisnis, security control, atau transaction boundary—bukan sekadar mengulang syntax.

Pemeriksaan otomatis tersedia melalui:

```bash
make docs-check
```

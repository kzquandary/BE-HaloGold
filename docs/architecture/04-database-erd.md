# Database Model

```mermaid
erDiagram
    USERS ||--o{ TRANSACTIONS : owns
    USERS ||--o{ REFRESH_TOKENS : has_sessions
    USERS o|--o{ GOLD_PRICES : creates_optional

    USERS {
        bigint id PK
        varchar name
        varchar email UK
        text password_hash
        varchar role
        timestamptz created_at
        timestamptz updated_at
    }

    GOLD_PRICES {
        bigint id PK
        bigint buy_price
        bigint buyback_price
        varchar currency
        varchar unit
        timestamptz effective_at
        boolean is_active
        bigint created_by FK
        timestamptz created_at
    }

    TRANSACTIONS {
        bigint id PK
        bigint user_id FK
        varchar type
        bigint amount
        numeric gram
        bigint unit_price
        timestamptz created_at
    }

    REFRESH_TOKENS {
        bigint id PK
        bigint user_id FK
        char_64 token_hash UK
        uuid jti UK
        timestamptz expires_at
        timestamptz revoked_at
        timestamptz created_at
    }
```

## Invariants

- Email unique.
- Role hanya `USER` atau `ADMIN`.
- Transaction type hanya `BUY` atau `SELL`.
- Amount, gram, dan unit price harus positif.
- Hanya satu `gold_prices.is_active = TRUE` melalui partial unique index.
- Refresh token plaintext tidak disimpan; hanya SHA-256 hash.
- Transaction menyimpan `unit_price` snapshot agar riwayat tidak berubah ketika harga aktif diganti.

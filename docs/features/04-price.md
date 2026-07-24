# Internal Gold Price Feature

The project does not call a third-party price API. The active price is an internal business record stored in `gold_prices` and accessed through `GoldPriceRepository`.

## Get active price flow

```mermaid
flowchart LR
    Req[GET /price] --> H[PriceHandler.GetPrice]
    H --> S[PriceService.GetActive]
    S --> Port[GoldPriceRepository port]
    Port --> Adapter[postgres.GoldPriceRepository.GetActive]
    Adapter --> DB[(gold_prices)]
    DB --> Adapter
    Adapter --> Port
    Port --> S
    S --> H
    H --> DTO[dto.MapPrice]
    DTO --> Resp[response.Success 200]
```

## Get active price sequence

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant H as PriceHandler.GetPrice
    participant S as PriceService.GetActive
    participant R as GoldPriceRepository.GetActive
    participant PG as PostgreSQL
    participant DTO as dto.MapPrice
    participant Resp as response.Success

    Client->>H: GET /price
    H->>S: GetActive(ctx)
    S->>R: GetActive(ctx)
    R->>PG: SELECT active effective price
    alt active price found
        PG-->>R: GoldPrice row
        R-->>S: entity.GoldPrice
        S-->>H: entity.GoldPrice
        H->>DTO: MapPrice(price)
        DTO-->>H: PriceData
        H->>Resp: Success(200, PriceData)
        Resp-->>Client: price + buyback_price
    else no active price or database failure
        PG-->>R: no row / error
        R-->>S: error
        S-->>H: PRICE_NOT_CONFIGURED / INTERNAL_ERROR
        H->>Resp: WriteError(error)
        Resp-->>Client: error envelope
    end
```

## Administrator update flow

```mermaid
flowchart TD
    Req[PUT /admin/price] --> Auth[middleware.Authentication]
    Auth --> Role[middleware.RequireRole ADMIN]
    Role --> H[PriceHandler.UpdatePrice]
    H --> Bind[ShouldBindJSON UpdatePriceRequest]
    Bind --> S[PriceService.Update]
    S --> Validate[validate positive values\nbuyback <= buy]
    Validate --> R[GoldPriceRepository.ReplaceActive]
    R --> Lock[BEGIN SERIALIZABLE\npg_advisory_xact_lock]
    Lock --> Off[UPDATE old is_active=false]
    Off --> Insert[INSERT new active price]
    Insert --> Commit[COMMIT]
    Commit --> Resp[response.Success 200]
```

## Administrator update sequence

```mermaid
sequenceDiagram
    autonumber
    actor Admin
    participant Auth as middleware.Authentication
    participant RBAC as middleware.RequireRole
    participant H as PriceHandler.UpdatePrice
    participant S as PriceService.Update
    participant R as GoldPriceRepository.ReplaceActive
    participant PG as PostgreSQL
    participant Resp as response.Success

    Admin->>Auth: PUT /admin/price + Bearer token
    Auth->>Auth: TokenService.ParseAccessToken
    Auth->>RBAC: role from context
    RBAC->>H: role == ADMIN
    H->>H: middleware.UserID + ShouldBindJSON
    H->>S: Update(ctx, UpdatePriceCommand)
    S->>S: validate prices
    S->>S: create immediately effective GoldPrice
    S->>R: ReplaceActive(ctx, &price)
    R->>PG: BEGIN SERIALIZABLE
    R->>PG: pg_advisory_xact_lock(451001)
    R->>PG: UPDATE active rows -> false
    R->>PG: INSERT replacement RETURNING id
    R->>PG: COMMIT
    R-->>S: updated entity
    S-->>H: GoldPrice
    H->>Resp: Success(200, dto.MapPrice)
    Resp-->>Admin: new active price
```

## Price snapshot rule

Each transaction stores the exact `unit_price` used during calculation. Updating the active price never changes historical transaction results.

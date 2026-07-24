# Architecture Overview

## Clean Architecture + Ports and Adapters

```mermaid
flowchart TB
    Client[Client / Postman / Swagger UI]
    Router[router.New\nGin route registration]
    Middleware[HTTP Middleware\nRequestID · Logging · Recovery · Auth · RBAC]
    Handlers[Inbound Handlers\nAuthHandler · PriceHandler · TransactionHandler]
    InPorts[Inbound Ports\nAuthUseCase · PriceUseCase · TransactionUseCase]
    UseCases[Application Use Cases\nAuthService · PriceService · TransactionService]
    Domain[Domain\nEntities · Value Objects · App Errors]
    OutPorts[Outbound Ports\nRepositories · UoW · TokenService · PasswordHasher · Logger]
    PG[PostgreSQL Adapters\npgx repositories + transactions]
    JWT[JWT Adapter]
    Bcrypt[bcrypt Adapter]
    Logs[Logrus Adapter]
    DB[(PostgreSQL)]

    Client --> Router --> Middleware --> Handlers --> InPorts --> UseCases
    UseCases --> Domain
    UseCases --> OutPorts
    PG -. implements .-> OutPorts
    JWT -. implements .-> OutPorts
    Bcrypt -. implements .-> OutPorts
    Logs -. implements .-> OutPorts
    PG --> DB
```

## Dependency direction

```mermaid
flowchart LR
    HTTP[adapter/inbound/http] --> APP[application]
    BOOT[bootstrap] --> HTTP
    BOOT --> OUT[adapter/outbound]
    APP --> DOMAIN[domain]
    OUT --> APP
    OUT --> DOMAIN

    style DOMAIN stroke-width:3px
    style APP stroke-width:3px
```

Panah menunjukkan compile-time import direction. Core tidak mengimpor adapter. Adapter mengimplementasikan interface milik application.

## Composition root

`bootstrap.NewContainer` memilih implementasi konkret:

```mermaid
flowchart TD
    NC[bootstrap.NewContainer]
    NC --> UR[postgres.NewUserRepository]
    NC --> PR[postgres.NewGoldPriceRepository]
    NC --> TR[postgres.NewTransactionRepository]
    NC --> TU[postgres.NewTransactionUnitOfWork]
    NC --> RR[postgres.NewRefreshTokenRepository]
    NC --> AU[postgres.NewAuthUnitOfWork]
    NC --> BH[bcrypt.New]
    NC --> JT[jwt.New]
    NC --> AS[usecase.NewAuthService]
    NC --> PS[usecase.NewPriceService]
    NC --> TS[usecase.NewTransactionService]
    NC --> SS[usecase.NewSeedService]
    NC --> HH[handler.NewHealthHandler]
    NC --> AH[handler.NewAuthHandler]
    NC --> PH[handler.NewPriceHandler]
    NC --> TH[handler.NewTransactionHandler]
    NC --> R[router.New]
    NC --> C[Container Router + Seeder]
```

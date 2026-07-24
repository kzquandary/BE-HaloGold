# Transaction Feature

## Endpoint map

| Endpoint | Handler | Use case | Main calls |
|---|---|---|---|
| `POST /buy` | `TransactionHandler.Buy` | `TransactionService.Buy` | `activePrice`, `mulDivRound`, `TransactionUnitOfWork.WithinTransaction`, `TransactionRepository.Create` |
| `POST /sell` | `TransactionHandler.Sell` | `TransactionService.Sell` | `ParseGram`, `activePrice`, `mulDivRound`, `GetBalance(lock=true)`, `Create` |
| `GET /transactions` | `TransactionHandler.ListMine` | `TransactionService.ListByUser` | `parsePagination`, `TransactionRepository.ListByUser`, `listResult` |
| `GET /admin/transactions` | `TransactionHandler.ListAll` | `TransactionService.ListAll` | `RequireRole`, `parsePagination`, `TransactionRepository.ListAll`, `listResult` |

## Buy flow

```mermaid
flowchart TD
    Req[POST /buy] --> Auth[middleware.Authentication]
    Auth --> H[TransactionHandler.Buy]
    H --> Bind[ShouldBindJSON BuyRequest]
    Bind --> S[TransactionService.Buy]
    S --> Validate[validate userID and amount]
    Validate --> AP[activePrice]
    AP --> Price[GoldPriceRepository.GetActive]
    Price --> Calc[mulDivRound amount * GramScale / buyPrice]
    Calc --> UOW[TransactionUnitOfWork.WithinTransaction]
    UOW --> Create[TransactionRepository.Create BUY]
    Create --> Commit[COMMIT]
    Commit --> Map[dto.MapTransaction]
    Map --> Resp[response.Success 201]
```

## Buy sequence

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant Auth as middleware.Authentication
    participant H as TransactionHandler.Buy
    participant S as TransactionService.Buy
    participant PR as GoldPriceRepository.GetActive
    participant Math as mulDivRound
    participant UOW as TransactionUnitOfWork.WithinTransaction
    participant TR as TransactionRepository.Create
    participant PG as PostgreSQL
    participant DTO as dto.MapTransaction
    participant Resp as response.Success

    User->>Auth: POST /buy + access token + amount
    Auth->>H: authenticated userID
    H->>H: ShouldBindJSON(BuyRequest)
    H->>S: Buy(ctx, BuyCommand)
    S->>PR: activePrice() -> GetActive(ctx)
    PR->>PG: SELECT active gold price
    alt active price available
        PG-->>PR: GoldPrice
        PR-->>S: price snapshot
        S->>Math: mulDivRound(amount, GramScale, buyPrice)
        Math-->>S: gram units
        S->>UOW: WithinTransaction(callback)
        UOW->>PG: BEGIN
        UOW->>TR: Create(BUY transaction)
        TR->>PG: INSERT transactions RETURNING id
        UOW->>PG: COMMIT
        UOW-->>S: nil
        S-->>H: Transaction
        H->>DTO: MapTransaction(transaction)
        DTO-->>H: TransactionData
        H->>Resp: Success(201, TransactionData)
        Resp-->>User: amount + gram + price
    else no active price or persistence failure
        PG-->>PR: no row / error
        PR-->>S: error
        S-->>H: PRICE_NOT_CONFIGURED / INTERNAL_ERROR
        H->>Resp: WriteError(error)
        Resp-->>User: error envelope
    end
```

## Sell flow

```mermaid
flowchart TD
    Req[POST /sell] --> Auth[middleware.Authentication]
    Auth --> H[TransactionHandler.Sell]
    H --> Parse[valueobject.ParseGram]
    Parse --> S[TransactionService.Sell]
    S --> AP[activePrice]
    AP --> Calc[mulDivRound gramUnits * buybackPrice / GramScale]
    Calc --> UOW[TransactionUnitOfWork.WithinTransaction]
    UOW --> Lock[TransactionRepository.GetBalance lock=true]
    Lock --> Advisory[pg_advisory_xact_lock userID]
    Advisory --> Check{balance >= requested gram?}
    Check -- No --> Rollback[ROLLBACK + INSUFFICIENT_BALANCE]
    Check -- Yes --> Create[TransactionRepository.Create SELL]
    Create --> Commit[COMMIT]
    Commit --> Resp[response.Success 201]
```

## Sell sequence

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant Auth as middleware.Authentication
    participant H as TransactionHandler.Sell
    participant Gram as valueobject.ParseGram
    participant S as TransactionService.Sell
    participant PR as GoldPriceRepository.GetActive
    participant Math as mulDivRound
    participant UOW as TransactionUnitOfWork.WithinTransaction
    participant TR as TransactionRepository
    participant PG as PostgreSQL
    participant DTO as dto.MapTransaction
    participant Resp as response.Success/WriteError

    User->>Auth: POST /sell + access token + gram
    Auth->>H: authenticated userID
    H->>H: ShouldBindJSON(SellRequest)
    H->>Gram: ParseGram(req.Gram.String())
    Gram-->>H: fixed-point Gram
    H->>S: Sell(ctx, SellCommand)
    S->>PR: activePrice() -> GetActive(ctx)
    PR->>PG: SELECT active gold price
    alt active price available
        PG-->>PR: GoldPrice
        PR-->>S: buyback price snapshot
        S->>Math: mulDivRound(gramUnits, buybackPrice, GramScale)
        Math-->>S: rupiah amount
        S->>UOW: WithinTransaction(callback)
        UOW->>PG: BEGIN
        UOW->>TR: GetBalance(ctx, userID, true)
        TR->>PG: pg_advisory_xact_lock(userID)
        TR->>PG: SUM(BUY gram - SELL gram)
        PG-->>TR: balance
        alt balance insufficient
            TR-->>S: balance < requested gram
            S-->>UOW: INSUFFICIENT_BALANCE
            UOW->>PG: ROLLBACK
            S-->>H: application error
            H->>Resp: WriteError(422)
            Resp-->>User: insufficient balance
        else balance sufficient
            S->>TR: Create(SELL transaction)
            TR->>PG: INSERT transactions
            UOW->>PG: COMMIT
            S-->>H: Transaction
            H->>DTO: MapTransaction(transaction)
            DTO-->>H: TransactionData
            H->>Resp: Success(201, TransactionData)
            Resp-->>User: sale result
        end
    else no active price
        PG-->>PR: no row / error
        PR-->>S: error
        S-->>H: PRICE_NOT_CONFIGURED
        H->>Resp: WriteError(404)
        Resp-->>User: error envelope
    end
```

## User transaction list sequence

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant Auth as middleware.Authentication
    participant H as TransactionHandler.ListMine
    participant Parse as parsePagination
    participant S as TransactionService.ListByUser
    participant R as TransactionRepository.ListByUser
    participant Helper as TransactionRepository.list
    participant PG as PostgreSQL
    participant DTO as dto.MapTransactionList
    participant Resp as response.Success

    User->>Auth: GET /transactions?page=1&limit=20
    Auth->>H: authenticated userID
    H->>Parse: parsePagination(c)
    Parse-->>H: page, limit
    H->>S: ListByUser(ctx, userID, page, limit)
    S->>S: normalizePagination()
    S->>R: ListByUser(...)
    R->>Helper: list(query, args...)
    Helper->>PG: SELECT rows + COUNT(*) OVER()
    PG-->>Helper: transaction rows
    Helper->>Helper: valueobject.ParseGram(gramText)
    Helper-->>R: items, total
    R-->>S: items, total
    S->>S: listResult(items, total, page, limit)
    S-->>H: TransactionList
    H->>DTO: MapTransactionList
    H->>Resp: Success(200, data)
    Resp-->>User: paginated ledger
```

## Administrator transaction list sequence

```mermaid
sequenceDiagram
    autonumber
    actor Admin
    participant Auth as middleware.Authentication
    participant RBAC as middleware.RequireRole
    participant H as TransactionHandler.ListAll
    participant S as TransactionService.ListAll
    participant R as TransactionRepository.ListAll
    participant PG as PostgreSQL
    participant DTO as dto.MapTransactionList
    participant Resp as response.Success

    Admin->>Auth: GET /admin/transactions + access token
    Auth->>RBAC: authenticated role
    RBAC->>H: ADMIN allowed
    H->>H: parsePagination(c)
    H->>S: ListAll(ctx, page, limit)
    S->>R: ListAll(ctx, page, limit)
    R->>PG: SELECT all rows + COUNT(*) OVER()
    PG-->>R: rows and total
    R-->>S: items, total
    S-->>H: listResult(...)
    H->>DTO: MapTransactionList(transactionList)
    DTO-->>H: TransactionListData
    H->>Resp: Success(200, TransactionListData)
    Resp-->>Admin: all transactions
```

## Fixed-point calculation

- `GramScale = 10,000`.
- Buy: `gramUnits = round(amount * GramScale / buyPrice)`.
- Sell: `amount = round(gramUnits * buybackPrice / GramScale)`.
- `mulDivRound` uses `math/big.Int` for safe intermediate multiplication and half-up rounding.

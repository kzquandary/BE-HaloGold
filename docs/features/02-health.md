# Health Check

## Endpoint

`GET /health` is public and verifies both process availability and PostgreSQL readiness.

## Flow

```mermaid
flowchart LR
    Client --> Router[router.New route]
    Router --> Handler[HealthHandler.Health]
    Handler --> Timeout[context.WithTimeout 2s]
    Timeout --> Ping[DatabasePinger.Ping]
    Ping -- success --> OK[response.Success 200]
    Ping -- failure --> Fail[response.Failure 503]
```

## Sequence

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Gin
    participant H as HealthHandler.Health
    participant DB as pgxpool.Pool.Ping
    participant Resp as response.Success/Failure

    Client->>Gin: GET /health
    Gin->>H: Health(c)
    H->>H: context.WithTimeout(2s)
    H->>DB: Ping(ctx)
    alt database available
        DB-->>H: nil
        H->>Resp: Success(200, HealthData)
        Resp-->>Client: status=success
    else database unavailable
        DB-->>H: error
        H->>Resp: Failure(503, INTERNAL_ERROR)
        Resp-->>Client: status=error
    end
```

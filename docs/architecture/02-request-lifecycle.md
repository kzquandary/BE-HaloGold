# HTTP Request Lifecycle

## Global middleware order

`router.New` memasang middleware dalam urutan berikut:

```mermaid
flowchart LR
    Request --> RID[middleware.RequestID]
    RID --> LOG[middleware.RequestLogger]
    LOG --> REC[middleware.Recovery]
    REC --> SEC[middleware.SecurityHeaders]
    SEC --> AUTH{Protected route?}
    AUTH -- No --> Handler
    AUTH -- Yes --> JWT[middleware.Authentication]
    JWT --> RBAC{Admin route?}
    RBAC -- No --> Handler
    RBAC -- Yes --> ROLE[middleware.RequireRole]
    ROLE --> Handler
    Handler --> RESP[response.Success / response.WriteError]
    RESP --> LOG
    LOG --> Client
```

## Generic protected request sequence

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Gin as gin.Engine
    participant RID as middleware.RequestID
    participant RL as middleware.RequestLogger
    participant REC as middleware.Recovery
    participant AUTH as middleware.Authentication
    participant JWT as TokenService.ParseAccessToken
    participant H as Endpoint Handler
    participant UC as Application Use Case
    participant OUT as Outbound Port / Adapter
    participant RESP as response package

    Client->>Gin: HTTP request + Bearer token
    Gin->>RID: RequestID()
    RID->>RID: read X-Request-ID or uuid.NewString()
    RID->>RL: c.Next()
    RL->>REC: c.Next()
    REC->>AUTH: c.Next()
    AUTH->>JWT: ParseAccessToken(raw)
    JWT-->>AUTH: TokenClaims
    AUTH->>AUTH: requestctx.WithUser + Gin context values
    AUTH->>H: c.Next()
    H->>UC: use-case method(ctx, command)
    UC->>OUT: repository/security operation
    OUT-->>UC: domain result
    UC-->>H: result or application error
    H->>RESP: Success / WriteError
    RESP-->>Client: status + message + data
    RL->>RL: structured completion log
```

## Error path

`response.WriteError` calls `c.Error(err)` so `RequestLogger` can log the technical cause. Client receives only the safe application message; database and cryptographic details remain server-side.

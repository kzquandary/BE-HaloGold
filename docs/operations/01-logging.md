# Structured Logging and Request ID

## Request log flow

```mermaid
flowchart LR
    Req[HTTP request] --> RID[middleware.RequestID]
    RID --> Ctx[requestctx.WithRequestID]
    Ctx --> Logger[middleware.RequestLogger]
    Logger --> Handler
    Handler --> UseCase
    UseCase --> AppLog[outbound.Logger.Info/Warn/Error]
    AppLog --> Adapter[logrus.Logger.entry]
    Adapter --> Sanitize[sanitize + sanitizeValue]
    Sanitize --> JSON[Logrus JSON output]
    Handler --> Response
    Response --> Logger
    Logger --> Complete[request completed log]
```

## Request logging sequence

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant RID as middleware.RequestID
    participant RL as middleware.RequestLogger
    participant Handler
    participant Logger as logrus.Logger
    participant San as sanitize

    Client->>RID: HTTP request
    RID->>RID: read header or uuid.NewString()
    RID->>RID: requestctx.WithRequestID()
    RID->>RL: c.Next()
    RL->>Handler: c.Next()
    Handler-->>RL: status and optional c.Errors
    RL->>Logger: Info/Warn/Error(ctx, fields)
    Logger->>San: sanitize(fields)
    San-->>Logger: redacted copy
    Logger-->>Client: JSON log emitted separately
```

## Levels

| Level | Usage |
|---|---|
| TRACE | Very detailed local diagnostics |
| DEBUG | Development and calculation diagnostics |
| INFO | Successful startup, auth, price, buy, sell, and shutdown events |
| WARN | Invalid credentials, rejected access, degraded but handled conditions |
| ERROR | Internal operation failures and HTTP 5xx completion logs |
| FATAL equivalent | `main` prints startup error and exits non-zero; handlers never terminate the process |

## Redaction

`sanitize` redacts any key containing `password`, `token`, `authorization`, or `secret`, including nested maps. Password hashes and token values should not be deliberately supplied as log fields even though the adapter provides this final safety layer.

## Standard request fields

- `request_id`
- `method`
- `path`
- `status_code`
- `latency_ms`
- `client_ip`
- `response_size`
- `user_id` when authenticated

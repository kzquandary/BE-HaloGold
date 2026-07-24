# Error Handling and Validation

## Error flow

```mermaid
flowchart TD
    Input[HTTP input] --> Bind{JSON + validator valid?}
    Bind -- No --> Binding[response.WriteBindingError]
    Bind -- Yes --> Handler
    Handler --> UseCase
    UseCase --> DomainError[apperror.New/Wrap]
    DomainError --> Mapper[response.WriteError]
    Mapper --> Record[c.Error internal cause]
    Mapper --> Status[statusForCode]
    Status --> Envelope[response.Failure]
    Envelope --> Client[status + message + data]
    Record --> Logger[RequestLogger technical log]
```

## Application code to HTTP status

| Application code | HTTP |
|---|---:|
| `VALIDATION_ERROR`, `INVALID_AMOUNT`, `INVALID_GRAM`, `INVALID_PRICE` | 400 |
| `INVALID_CREDENTIALS`, `INVALID_TOKEN`, `UNAUTHORIZED`, `REFRESH_TOKEN_REVOKED` | 401 |
| `FORBIDDEN` | 403 |
| `NOT_FOUND`, `PRICE_NOT_CONFIGURED` | 404 |
| `CONFLICT` | 409 |
| `INSUFFICIENT_BALANCE` | 422 |
| `INTERNAL_ERROR` | 500 |

## Validation responsibilities

- DTO tags validate required fields and simple ranges.
- `gin.EnableJsonDecoderDisallowUnknownFields()` rejects unknown JSON properties.
- Handlers parse transport-specific values such as query strings and decimal gram strings.
- Use cases revalidate business invariants so non-HTTP adapters cannot bypass rules.
- Database constraints provide the final consistency guard.

## Safe error principle

`apperror.Wrap` retains technical causes for `errors.As` and logging. `response.WriteError` returns a safe message and never leaks SQL, connection strings, JWT secrets, or stack traces to clients.

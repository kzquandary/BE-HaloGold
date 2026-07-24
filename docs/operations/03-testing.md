# Testing Strategy

## Test pyramid

```mermaid
flowchart TB
    E2E[Docker/Postman smoke testing]
    Handler[HTTP handler and middleware tests]
    Integration[PostgreSQL repository integration tests]
    Unit[Domain and application unit tests]

    E2E --> Handler --> Integration --> Unit
```

## Existing automated checks

- Fixed-point `Gram` parsing, arithmetic, and formatting.
- Transaction calculation rounding through `mulDivRound`.
- Atomic registration behavior through fake unit of work.
- Authentication lifecycle and refresh-token rotation.
- Immediate price effectiveness.
- Buy/sell ledger behavior and insufficient balance.
- DTO preservation of four-decimal gram precision.
- Environment parsing.
- Clean Architecture import boundary.
- Swagger/Postman artifact validation.
- GoDoc coverage and Mermaid documentation coverage.

## Commands

```bash
make test
make test-cover
make docs-check
make verify
```

`make verify` runs formatting checks, GoDoc checks, artifact checks, `go vet`, tests with race detection, and application build.

## Testing dependency direction

Use-case tests use in-memory/fake implementations of outbound ports. They do not require Gin, JWT, bcrypt, or PostgreSQL, proving that application business logic is independently testable.

# Package Dependency Map

```mermaid
flowchart TD
    cmd[cmd/api]
    config[internal/config]
    bootstrap[internal/bootstrap]
    router[adapter/inbound/http/router]
    handler[adapter/inbound/http/handler]
    dto[adapter/inbound/http/dto]
    response[adapter/inbound/http/response]
    middleware[adapter/inbound/http/middleware]
    inbound[application/port/inbound]
    usecase[application/usecase]
    outbound[application/port/outbound]
    domain[domain/entity + valueobject + apperror]
    pg[adapter/outbound/persistence/postgres]
    jwt[adapter/outbound/security/jwt]
    bcrypt[adapter/outbound/security/bcrypt]
    logrus[adapter/outbound/observability/logrus]
    migrations[migrations]

    cmd --> config
    cmd --> bootstrap
    cmd --> migrations
    bootstrap --> router
    bootstrap --> handler
    bootstrap --> usecase
    bootstrap --> pg
    bootstrap --> jwt
    bootstrap --> bcrypt
    bootstrap --> logrus
    router --> middleware
    router --> handler
    handler --> dto
    handler --> response
    handler --> inbound
    usecase --> inbound
    usecase --> outbound
    usecase --> domain
    pg --> outbound
    pg --> domain
    jwt --> outbound
    jwt --> domain
    bcrypt --> outbound
    logrus --> outbound
    inbound --> domain
    outbound --> domain
```

## Replaceability examples

- PostgreSQL dapat diganti dengan adapter lain yang mengimplementasikan repository ports.
- JWT dapat diganti dengan opaque token service tanpa mengubah `AuthService`.
- Logrus dapat diganti dengan Zap/Slog adapter tanpa mengubah use case.
- Gin dapat diganti dengan HTTP framework lain selama adapter baru memanggil inbound ports yang sama.

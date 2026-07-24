# Authentication Feature

## Endpoint map

| Endpoint | Handler | Use case | Main outbound calls |
|---|---|---|---|
| `POST /auth/register` | `AuthHandler.Register` | `AuthService.Register` | `PasswordHasher.Hash`, `AuthUnitOfWork.WithinRegistration`, `UserRepository.Create`, `TokenService.GeneratePair`, `RefreshTokenRepository.Create` |
| `POST /auth/login` | `AuthHandler.Login` | `AuthService.Login` | `UserRepository.FindByEmail`, `PasswordHasher.Compare`, `issueTokenPair` |
| `POST /auth/refresh` | `AuthHandler.Refresh` | `AuthService.Refresh` | `TokenService.ParseRefreshToken`, `RefreshTokenRepository.FindActiveByHash`, `UserRepository.FindByID`, `TokenService.GeneratePair`, `RefreshTokenRepository.Rotate` |
| `POST /auth/logout` | `AuthHandler.Logout` | `AuthService.Logout` | `TokenService.ParseRefreshToken`, `RefreshTokenRepository.Revoke` |
| `GET /auth/me` | `AuthHandler.Me` | `AuthService.GetProfile` | `UserRepository.FindByID` |

## Registration flow

```mermaid
flowchart TD
    Req[POST /auth/register] --> Bind[AuthHandler.Register\nShouldBindJSON]
    Bind --> Command[RegisterCommand]
    Command --> Validate[AuthService.Register\nnormalize + validate]
    Validate --> Hash[PasswordHasher.Hash]
    Hash --> UOW[AuthUnitOfWork.WithinRegistration]
    UOW --> User[UserRepository.Create]
    User --> Pair[TokenService.GeneratePair]
    Pair --> Digest[hashToken]
    Digest --> Refresh[RefreshTokenRepository.Create]
    Refresh --> Commit[COMMIT]
    Commit --> Map[dto.MapAuth]
    Map --> Resp[response.Success 201]
```

## Registration sequence

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant H as AuthHandler.Register
    participant S as AuthService.Register
    participant PH as PasswordHasher.Hash
    participant UOW as AuthUnitOfWork.WithinRegistration
    participant UR as UserRepository.Create
    participant TS as TokenService.GeneratePair
    participant RR as RefreshTokenRepository.Create
    participant PG as PostgreSQL
    participant DTO as dto.MapAuth
    participant Resp as response.Success

    Client->>H: POST /auth/register
    H->>H: ShouldBindJSON(RegisterRequest)
    H->>S: Register(ctx, RegisterCommand)
    S->>S: strings.TrimSpace + normalizeEmail
    S->>PH: Hash(password)
    PH-->>S: passwordHash
    S->>UOW: WithinRegistration(callback)
    UOW->>PG: BEGIN SERIALIZABLE
    UOW->>UR: Create(ctx, user)
    UR->>PG: INSERT users RETURNING id
    PG-->>UR: generated user fields
    UOW->>TS: GeneratePair(user)
    TS-->>UOW: TokenPair
    UOW->>UOW: hashToken(refreshToken)
    UOW->>RR: Create(ctx, refreshRecord)
    RR->>PG: INSERT refresh_tokens
    UOW->>PG: COMMIT
    UOW-->>S: nil
    S-->>H: AuthResult
    H->>DTO: MapAuth(result)
    H->>Resp: Success(201, data)
    Resp-->>Client: user + access_token + refresh_token
```

## Login sequence

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant H as AuthHandler.Login
    participant S as AuthService.Login
    participant UR as UserRepository.FindByEmail
    participant PH as PasswordHasher.Compare
    participant Helper as AuthService.issueTokenPair
    participant TS as TokenService.GeneratePair
    participant RR as RefreshTokenRepository.Create
    participant Resp as response.Success

    Client->>H: POST /auth/login
    H->>H: ShouldBindJSON(LoginRequest)
    H->>S: Login(ctx, LoginCommand)
    S->>S: normalizeEmail()
    S->>UR: FindByEmail(ctx, email)
    UR-->>S: User
    S->>PH: Compare(passwordHash, password)
    PH-->>S: nil
    S->>Helper: issueTokenPair(ctx, repo, user)
    Helper->>TS: GeneratePair(user)
    TS-->>Helper: TokenPair
    Helper->>Helper: hashToken(refreshToken)
    Helper->>RR: Create(refresh record)
    RR-->>Helper: persisted
    Helper-->>S: TokenPair
    S-->>H: AuthResult
    H->>Resp: Success(200, dto.MapAuth)
    Resp-->>Client: authenticated session
```

## Refresh-token rotation sequence

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant H as AuthHandler.Refresh
    participant S as AuthService.Refresh
    participant TS as TokenService
    participant RR as RefreshTokenRepository
    participant UR as UserRepository.FindByID
    participant PG as PostgreSQL
    participant Resp as response.Success

    Client->>H: POST /auth/refresh
    H->>H: ShouldBindJSON(RefreshRequest)
    H->>S: Refresh(ctx, rawRefreshToken)
    S->>TS: ParseRefreshToken(raw)
    TS-->>S: TokenClaims
    S->>S: hashToken(raw)
    S->>RR: FindActiveByHash(ctx, oldHash)
    RR->>PG: SELECT active token record
    PG-->>RR: RefreshToken
    RR-->>S: stored session
    S->>S: verify revoked/expired/userID/JTI
    S->>UR: FindByID(ctx, claims.UserID)
    UR-->>S: User
    S->>TS: GeneratePair(user)
    TS-->>S: replacement TokenPair
    S->>RR: Rotate(oldHash, replacement, now)
    RR->>PG: CTE UPDATE old + INSERT new
    PG-->>RR: new record
    RR-->>S: nil
    S-->>H: TokenPair
    H->>Resp: Success(200, dto.MapToken)
    Resp-->>Client: rotated tokens
```

## Logout sequence

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant AuthMW as middleware.Authentication
    participant H as AuthHandler.Logout
    participant S as AuthService.Logout
    participant TS as TokenService.ParseRefreshToken
    participant RR as RefreshTokenRepository.Revoke
    participant Resp as response.Success

    Client->>AuthMW: POST /auth/logout + access token
    AuthMW->>H: authenticated user in context
    H->>H: middleware.UserID + ShouldBindJSON
    H->>S: Logout(ctx, userID, refreshToken)
    S->>TS: ParseRefreshToken(raw)
    TS-->>S: TokenClaims
    S->>S: verify claims.UserID == authenticated userID
    S->>S: hashToken(raw)
    S->>RR: Revoke(hash, now)
    RR-->>S: nil / not found (idempotent)
    S-->>H: nil
    H->>Resp: Success(200, nil)
    Resp-->>Client: logout completed
```

## Current profile sequence

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant AuthMW as middleware.Authentication
    participant H as AuthHandler.Me
    participant S as AuthService.GetProfile
    participant UR as UserRepository.FindByID
    participant Resp as response.Success

    Client->>AuthMW: GET /auth/me + access token
    AuthMW->>H: userID in context
    H->>S: GetProfile(ctx, userID)
    S->>UR: FindByID(ctx, userID)
    UR-->>S: User
    S-->>H: User
    H->>Resp: Success(200, dto.MapUser)
    Resp-->>Client: current profile
```

## Security decisions

- Access and refresh tokens use separate secrets and token types.
- Refresh-token plaintext is returned only to the client; PostgreSQL stores `hashToken(raw)`.
- Rotation uses one SQL CTE to make replay of an already consumed token fail.
- Login response does not disclose whether an email exists.
- Password and token fields are redacted by the logging adapter.

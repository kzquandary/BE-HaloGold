# Swagger and Postman

## Swagger

- OpenAPI file: `docs/swagger.yaml`
- JSON equivalent: `docs/swagger.json`
- Embedded registration: `docs/docs.go`
- UI: `GET /swagger/index.html`

```mermaid
flowchart LR
    Browser --> Route[router.New /swagger/*any]
    Route --> GinSwagger[ginSwagger.WrapHandler]
    GinSwagger --> Spec[docs.ReadDoc]
    Spec --> UI[Interactive Swagger UI]
    UI --> API[Execute API request]
```

Use the Swagger **Authorize** button with:

```text
Bearer <access_token>
```

## Postman

Files:

- `postman/HaloGold.postman_collection.json`
- `postman/HaloGold.postman_environment.json`

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant Runner as Postman Collection Runner
    participant Register as Postman Register Request
    participant API
    participant Script as Post-response Script
    participant Vars as Postman Collection Variables
    participant Buy as Buy Request

    User->>Runner: Run collection once
    Runner->>Vars: generate timestamped Nur Faid email
    Runner->>Register: POST /auth/register
    Register->>API: register generated user
    API-->>Register: access_token + refresh_token
    Register->>Script: execute assertions
    Script->>Vars: set access_token + refresh_token
    Runner->>Buy: continue ordered requests
    Buy->>Vars: read {{access_token}}
    Buy->>API: POST /buy Authorization Bearer
```

## Artifact validation

`make docs-check` verifies source documentation comments. Swagger and Postman files are committed alongside the API contract.

# Startup, Migration, and Seed Flow

## Application startup flow

```mermaid
flowchart TD
    MAIN[main.main] --> RUN[main.run]
    RUN --> CFG[config.Load]
    CFG --> ENV[loadDotEnv + typed env parsers]
    CFG --> VAL[Config.Validate]
    RUN --> LOGGER[logrus.New]
    RUN --> DB[bootstrap.ConnectDatabase]
    DB --> POOL[pgxpool.NewWithConfig]
    DB --> PING[pool.Ping]
    RUN --> COMMAND{CLI command}
    COMMAND -- migrate --> MIG[runMigrations]
    COMMAND -- seed --> CONTAINER[bootstrap.NewContainer]
    COMMAND -- serve --> SERVE[main.serve]
    COMMAND -- version --> VERSION[print build metadata]
    SERVE --> UP[migrations.Runner.Up]
    SERVE --> CONTAINER
    CONTAINER --> SEED[SeedService.Run]
    SEED --> ADMIN[UserRepository.FindByEmail/Create]
    SEED --> PRICE[GoldPriceRepository.GetActive/ReplaceActive]
    SERVE --> HTTP[http.Server.ListenAndServe]
    SERVE --> SHUTDOWN[server.Shutdown]
```

## Startup sequence

```mermaid
sequenceDiagram
    autonumber
    participant OS
    participant Main as main.run
    participant Config as config.Load
    participant DB as bootstrap.ConnectDatabase
    participant Migrator as migrations.Runner.Up
    participant Bootstrap as bootstrap.NewContainer
    participant Seed as SeedService.Run
    participant Router as router.New
    participant Server as http.Server

    OS->>Main: process start (`serve`)
    Main->>Config: Load()
    Config->>Config: loadDotEnv()
    Config->>Config: Config.Validate()
    Config-->>Main: typed Config
    Main->>DB: ConnectDatabase(ctx, cfg.Database)
    DB->>DB: pgxpool.ParseConfig()
    DB->>DB: pgxpool.NewWithConfig()
    DB->>DB: pool.Ping()
    DB-->>Main: *pgxpool.Pool
    Main->>Migrator: Up(ctx)
    Migrator-->>Main: schema ready
    Main->>Bootstrap: NewContainer(cfg, pool, logger, version)
    Bootstrap->>Router: New(Dependencies)
    Router-->>Bootstrap: *gin.Engine
    Bootstrap-->>Main: Container
    Main->>Seed: Run(ctx, SeedInput)
    Seed-->>Main: admin and price ensured
    Main->>Server: ListenAndServe()
    OS-->>Main: SIGINT / SIGTERM
    Main->>Server: Shutdown(timeoutCtx)
```

## Migration sequence

```mermaid
sequenceDiagram
    autonumber
    participant CLI
    participant Main as runMigrations
    participant Runner as migrations.Runner
    participant PG as PostgreSQL
    participant FS as embedded migrations.Files

    CLI->>Main: migrate up/down/version
    Main->>Runner: NewRunner(pool)
    alt up
        Main->>Runner: Up(ctx)
        Runner->>PG: ensureTable()
        Runner->>PG: pg_advisory_lock(migrationLockID)
        Runner->>FS: loadMigrations()
        Runner->>PG: appliedVersions()
        loop each pending migration
            Runner->>FS: Files.ReadFile(up.sql)
            Runner->>PG: BEGIN + execute SQL
            Runner->>PG: INSERT schema_migrations
            Runner->>PG: COMMIT
        end
    else down
        Main->>Runner: Down(ctx, steps)
        Runner->>PG: lock + load applied versions
        loop selected versions
            Runner->>FS: Files.ReadFile(down.sql)
            Runner->>PG: BEGIN + rollback SQL + DELETE version
            Runner->>PG: COMMIT
        end
    else version
        Main->>Runner: Version(ctx)
        Runner->>PG: SELECT current version
    end
```

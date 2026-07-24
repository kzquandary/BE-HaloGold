package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/halogold/halogold-backend/docs"
	observability "github.com/halogold/halogold-backend/internal/adapter/outbound/observability/logrus"
	"github.com/halogold/halogold-backend/internal/application/usecase"
	"github.com/halogold/halogold-backend/internal/bootstrap"
	"github.com/halogold/halogold-backend/internal/config"
	"github.com/halogold/halogold-backend/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	// version is the semantic application version injected through linker flags.
	version = "dev"
	// commit is the source-control revision injected through linker flags.
	commit = "unknown"
	// buildTime is the UTC build timestamp injected through linker flags.
	buildTime = "unknown"
)

// main is the process entry point. It delegates startup to run and returns a
// non-zero exit status when configuration, infrastructure, migration, seed, or
// HTTP server initialization fails.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run selects the CLI mode and coordinates the application startup sequence:
// configuration -> logger -> PostgreSQL -> migrate/seed/serve/version command.
func run() error {
	// Load and validate all configuration before opening external resources.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	// The logger is created before PostgreSQL so startup failures can be emitted
	// with the same structured format used during normal request processing.
	logger := observability.New(cfg.App.LogLevel, os.Stdout)

	// Bound the initial database handshake so a broken dependency cannot block
	// the process indefinitely.
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := bootstrap.ConnectDatabase(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()

	command := "serve"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	switch command {
	case "migrate":
		return runMigrations(context.Background(), pool, os.Args[2:])
	case "seed":
		container := bootstrap.NewContainer(cfg, pool, logger, version)
		return container.Seeder.Run(context.Background(), usecase.SeedInput{
			AdminName: cfg.Seed.AdminName, AdminEmail: cfg.Seed.AdminEmail, AdminPassword: cfg.Seed.AdminPassword,
			GoldBuyPrice: cfg.Seed.GoldBuyPrice, GoldBuybackPrice: cfg.Seed.GoldBuybackPrice,
		})
	case "serve":
		return serve(cfg, pool, logger)
	case "version":
		fmt.Printf("version=%s commit=%s build_time=%s\n", version, commit, buildTime)
		return nil
	default:
		return fmt.Errorf("unknown command %q; expected serve, migrate, seed, or version", command)
	}
}

// runMigrations interprets migration CLI arguments. Supported forms are
// `migrate up`, `migrate down [steps]`, and `migrate version`.
func runMigrations(ctx context.Context, pool *pgxpool.Pool, args []string) error {
	runner := migrations.NewRunner(pool)
	direction := "up"
	if len(args) > 0 {
		direction = args[0]
	}

	switch direction {
	case "up":
		return runner.Up(ctx)
	case "down":
		steps := 1
		if len(args) > 1 {
			parsed, err := strconv.Atoi(args[1])
			if err != nil || parsed < 1 {
				return fmt.Errorf("migration down steps must be a positive integer")
			}
			steps = parsed
		}
		return runner.Down(ctx, steps)
	case "version":
		v, dirty, err := runner.Version(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("version=%d dirty=%t\n", v, dirty)
		return nil
	default:
		return fmt.Errorf("unknown migration direction %q", direction)
	}
}

// serve builds the dependency graph, applies migrations, runs idempotent seed
// data, starts the HTTP server, and shuts it down gracefully on SIGINT/SIGTERM.
func serve(cfg config.Config, pool *pgxpool.Pool, logger *observability.Logger) error {
	// Schema and seed preparation are intentionally performed before the socket
	// is opened so the service never reports ready with an incomplete database.
	if err := migrations.NewRunner(pool).Up(context.Background()); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	container := bootstrap.NewContainer(cfg, pool, logger, version)
	if err := container.Seeder.Run(context.Background(), usecase.SeedInput{
		AdminName: cfg.Seed.AdminName, AdminEmail: cfg.Seed.AdminEmail, AdminPassword: cfg.Seed.AdminPassword,
		GoldBuyPrice: cfg.Seed.GoldBuyPrice, GoldBuybackPrice: cfg.Seed.GoldBuybackPrice,
	}); err != nil {
		return fmt.Errorf("run seed: %w", err)
	}

	server := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      container.Router,
		ReadTimeout:  cfg.App.ReadTimeout,
		WriteTimeout: cfg.App.WriteTimeout,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info(context.Background(), "HTTP server started", map[string]any{
			"port": cfg.App.Port, "version": version, "commit": commit,
		})
		serverErr <- server.ListenAndServe()
	}()

	// Wait for either an operating-system shutdown signal or an unexpected
	// server failure, then drain in-flight requests within the configured limit.
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case <-signalCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		logger.Info(context.Background(), "HTTP server stopped", nil)
		return nil
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve HTTP: %w", err)
	}
}

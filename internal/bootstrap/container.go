package bootstrap

import (
	"github.com/gin-gonic/gin"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/handler"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/router"
	observability "github.com/halogold/halogold-backend/internal/adapter/outbound/observability/logrus"
	postgresadapter "github.com/halogold/halogold-backend/internal/adapter/outbound/persistence/postgres"
	bcryptadapter "github.com/halogold/halogold-backend/internal/adapter/outbound/security/bcrypt"
	jwtadapter "github.com/halogold/halogold-backend/internal/adapter/outbound/security/jwt"
	"github.com/halogold/halogold-backend/internal/application/usecase"
	"github.com/halogold/halogold-backend/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Container exposes the fully wired HTTP router and idempotent seed service created by the composition root.
type Container struct {
	Router *gin.Engine
	Seeder *usecase.SeedService
}

// NewContainer is the composition root that creates concrete adapters, injects them into use cases, creates handlers, and returns the runnable router and seeder.
func NewContainer(cfg config.Config, pool *pgxpool.Pool, logger *observability.Logger, version string) *Container {
	userRepo := postgresadapter.NewUserRepository(pool)
	priceRepo := postgresadapter.NewGoldPriceRepository(pool)
	transactionRepo := postgresadapter.NewTransactionRepository(pool)
	transactionUOW := postgresadapter.NewTransactionUnitOfWork(pool)
	refreshRepo := postgresadapter.NewRefreshTokenRepository(pool)
	authUOW := postgresadapter.NewAuthUnitOfWork(pool)
	passwordHasher := bcryptadapter.New(12)
	tokenService := jwtadapter.New(
		cfg.JWT.Issuer, cfg.JWT.AccessSecret, cfg.JWT.RefreshSecret,
		cfg.JWT.AccessDuration, cfg.JWT.RefreshDuration,
	)

	authService := usecase.NewAuthService(userRepo, refreshRepo, authUOW, passwordHasher, tokenService, logger)
	priceService := usecase.NewPriceService(priceRepo, logger)
	transactionService := usecase.NewTransactionService(transactionRepo, transactionUOW, priceRepo, logger)
	seeder := usecase.NewSeedService(userRepo, priceRepo, passwordHasher, logger)

	healthHandler := handler.NewHealthHandler(pool, version)
	authHandler := handler.NewAuthHandler(authService)
	priceHandler := handler.NewPriceHandler(priceService)
	transactionHandler := handler.NewTransactionHandler(transactionService)

	engine := router.New(router.Dependencies{
		Environment: cfg.App.Environment, Logger: logger, TokenService: tokenService,
		Health: healthHandler, Auth: authHandler, Price: priceHandler, Transactions: transactionHandler,
	})
	return &Container{Router: engine, Seeder: seeder}
}

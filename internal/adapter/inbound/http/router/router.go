package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/handler"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/middleware"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/response"
	"github.com/halogold/halogold-backend/internal/application/port/outbound"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Dependencies groups the concrete collaborators required to construct the HTTP router.
type Dependencies struct {
	Environment  string
	Logger       outbound.Logger
	TokenService outbound.TokenService
	Health       *handler.HealthHandler
	Auth         *handler.AuthHandler
	Price        *handler.PriceHandler
	Transactions *handler.TransactionHandler
}

// New builds the Gin engine, installs the global middleware chain, and registers public, authenticated, and administrator routes.
func New(deps Dependencies) *gin.Engine {
	if deps.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}
	gin.EnableJsonDecoderDisallowUnknownFields()
	engine := gin.New()
	engine.HandleMethodNotAllowed = true
	engine.Use(
		middleware.RequestID(),
		middleware.RequestLogger(deps.Logger),
		middleware.Recovery(deps.Logger),
		middleware.SecurityHeaders(),
	)

	engine.GET("/health", deps.Health.Health)
	engine.GET("/price", deps.Price.GetPrice)
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	auth := engine.Group("/auth")
	auth.POST("/register", deps.Auth.Register)
	auth.POST("/login", deps.Auth.Login)
	auth.POST("/refresh", deps.Auth.Refresh)

	protected := engine.Group("")
	protected.Use(middleware.Authentication(deps.TokenService))
	protected.GET("/auth/me", deps.Auth.Me)
	protected.POST("/auth/logout", deps.Auth.Logout)
	protected.GET("/transactions", deps.Transactions.ListMine)
	protected.POST("/buy", deps.Transactions.Buy)
	protected.POST("/sell", deps.Transactions.Sell)

	admin := engine.Group("/admin")
	admin.Use(middleware.Authentication(deps.TokenService), middleware.RequireRole(valueobject.RoleAdmin))
	admin.PUT("/price", deps.Price.UpdatePrice)
	admin.GET("/transactions", deps.Transactions.ListAll)

	engine.NoRoute(func(c *gin.Context) {
		response.Failure(c, http.StatusNotFound, string(apperror.CodeNotFound), "route not found", nil)
	})
	engine.NoMethod(func(c *gin.Context) {
		response.Failure(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
	})
	return engine
}

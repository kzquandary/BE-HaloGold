package bootstrap

import (
	observability "github.com/halogold/halogold-backend/internal/adapter/outbound/observability/logrus"
	"github.com/halogold/halogold-backend/internal/adapter/outbound/persistence/postgres"
	bcryptadapter "github.com/halogold/halogold-backend/internal/adapter/outbound/security/bcrypt"
	jwtadapter "github.com/halogold/halogold-backend/internal/adapter/outbound/security/jwt"
	"github.com/halogold/halogold-backend/internal/application/port/outbound"
)

// _ defines the package-level var used by this implementation.
var _ outbound.UserRepository = (*postgres.UserRepository)(nil)

// _ defines the package-level var used by this implementation.
var _ outbound.GoldPriceRepository = (*postgres.GoldPriceRepository)(nil)

// _ defines the package-level var used by this implementation.
var _ outbound.TransactionRepository = (*postgres.TransactionRepository)(nil)

// _ defines the package-level var used by this implementation.
var _ outbound.RefreshTokenRepository = (*postgres.RefreshTokenRepository)(nil)

// _ defines the package-level var used by this implementation.
var _ outbound.TransactionUnitOfWork = (*postgres.TransactionUnitOfWork)(nil)

// _ defines the package-level var used by this implementation.
var _ outbound.AuthUnitOfWork = (*postgres.AuthUnitOfWork)(nil)

// _ defines the package-level var used by this implementation.
var _ outbound.PasswordHasher = (*bcryptadapter.PasswordHasher)(nil)

// _ defines the package-level var used by this implementation.
var _ outbound.TokenService = (*jwtadapter.TokenService)(nil)

// _ defines the package-level var used by this implementation.
var _ outbound.Logger = (*observability.Logger)(nil)

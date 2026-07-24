package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/halogold/halogold-backend/internal/application/port/outbound"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/halogold/halogold-backend/internal/domain/entity"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// SeedInput contains the deterministic administrator and initial-price values
// required to initialize an empty database.
type SeedInput struct {
	AdminName        string
	AdminEmail       string
	AdminPassword    string
	GoldBuyPrice     int64
	GoldBuybackPrice int64
}

// SeedService creates mandatory bootstrap data through application ports. Its
// workflow is idempotent so it can run safely on every application startup.
type SeedService struct {
	users     outbound.UserRepository
	prices    outbound.GoldPriceRepository
	passwords outbound.PasswordHasher
	logger    outbound.Logger
}

// NewSeedService creates a seed service with user, price, password, and logging ports.
func NewSeedService(
	users outbound.UserRepository,
	prices outbound.GoldPriceRepository,
	passwords outbound.PasswordHasher,
	logger outbound.Logger,
) *SeedService {
	return &SeedService{users: users, prices: prices, passwords: passwords, logger: logger}
}

// Run idempotently creates the configured administrator and initial active price.
func (s *SeedService) Run(ctx context.Context, input SeedInput) error {
	input.AdminEmail = normalizeEmail(input.AdminEmail)
	input.AdminName = strings.TrimSpace(input.AdminName)

	// Reuse an existing administrator when present; otherwise create one with a
	// freshly derived password hash. A non-admin collision is treated as unsafe.
	admin, err := s.users.FindByEmail(ctx, input.AdminEmail)
	if err != nil {
		if !isAppCode(err, apperror.CodeNotFound) {
			return fmt.Errorf("find seed admin: %w", err)
		}
		passwordHash, hashErr := s.passwords.Hash(input.AdminPassword)
		if hashErr != nil {
			return fmt.Errorf("hash seed admin password: %w", hashErr)
		}
		admin = entity.User{
			Name: input.AdminName, Email: input.AdminEmail,
			PasswordHash: passwordHash, Role: valueobject.RoleAdmin,
		}
		if err := s.users.Create(ctx, &admin); err != nil {
			return fmt.Errorf("create seed admin: %w", err)
		}
		s.logger.Info(ctx, "seed admin created", map[string]any{"user_id": admin.ID, "email": admin.Email})
	} else if admin.Role != valueobject.RoleAdmin {
		return fmt.Errorf("seed admin email belongs to a non-admin user")
	}

	// Preserve an existing active price. Fresh databases receive the configured
	// initial buy and buyback values attributed to the seed administrator.
	_, err = s.prices.GetActive(ctx)
	if err == nil {
		return nil
	}
	if !isAppCode(err, apperror.CodeNotFound) {
		return fmt.Errorf("find active seed price: %w", err)
	}
	createdBy := admin.ID
	price := entity.GoldPrice{
		BuyPrice: input.GoldBuyPrice, BuybackPrice: input.GoldBuybackPrice,
		Currency: "IDR", Unit: "gram", EffectiveAt: time.Now().UTC(),
		IsActive: true, CreatedBy: &createdBy,
	}
	if err := s.prices.ReplaceActive(ctx, &price); err != nil {
		return fmt.Errorf("create seed price: %w", err)
	}
	s.logger.Info(ctx, "seed gold price created", map[string]any{"price_id": price.ID})
	return nil
}

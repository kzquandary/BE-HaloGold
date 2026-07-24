package usecase

import (
	"context"
	"time"

	"github.com/halogold/halogold-backend/internal/application/port/inbound"
	"github.com/halogold/halogold-backend/internal/application/port/outbound"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/halogold/halogold-backend/internal/domain/entity"
)

// PriceService implements internal gold-price business rules independently of
// the concrete persistence technology.
type PriceService struct {
	prices outbound.GoldPriceRepository
	logger outbound.Logger
	now    func() time.Time
}

// NewPriceService creates a price service backed by a repository and logger port.
func NewPriceService(prices outbound.GoldPriceRepository, logger outbound.Logger) *PriceService {
	return &PriceService{prices: prices, logger: logger, now: time.Now}
}

// GetActive returns the current internal price and maps a missing row to the
// explicit PRICE_NOT_CONFIGURED application error.
func (s *PriceService) GetActive(ctx context.Context) (entity.GoldPrice, error) {
	price, err := s.prices.GetActive(ctx)
	if err != nil {
		if isAppCode(err, apperror.CodeNotFound) {
			return entity.GoldPrice{}, apperror.New(apperror.CodePriceNotConfigured, "gold price is not configured")
		}
		return entity.GoldPrice{}, apperror.Wrap(apperror.CodeInternal, "failed to retrieve gold price", err)
	}
	return price, nil
}

// Update validates administrator-supplied prices, makes the replacement
// immediately effective, and atomically replaces the previously active row.
func (s *PriceService) Update(ctx context.Context, command inbound.UpdatePriceCommand) (entity.GoldPrice, error) {
	if command.BuyPrice <= 0 || command.BuybackPrice <= 0 {
		return entity.GoldPrice{}, apperror.New(apperror.CodeInvalidPrice, "buy and buyback prices must be greater than zero")
	}
	if command.BuybackPrice > command.BuyPrice {
		return entity.GoldPrice{}, apperror.New(apperror.CodeInvalidPrice, "buyback price cannot exceed buy price")
	}

	createdBy := command.CreatedBy
	price := entity.GoldPrice{
		BuyPrice: command.BuyPrice, BuybackPrice: command.BuybackPrice,
		Currency: "IDR", Unit: "gram", EffectiveAt: s.now().UTC(),
		IsActive: true, CreatedBy: &createdBy,
	}
	if err := s.prices.ReplaceActive(ctx, &price); err != nil {
		return entity.GoldPrice{}, apperror.Wrap(apperror.CodeInternal, "failed to update gold price", err)
	}

	s.logger.Info(ctx, "active gold price updated", map[string]any{
		"price_id": price.ID, "buy_price": price.BuyPrice,
		"buyback_price": price.BuybackPrice, "created_by": command.CreatedBy,
	})
	return price, nil
}

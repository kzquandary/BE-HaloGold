package inbound

import (
	"context"

	"github.com/halogold/halogold-backend/internal/domain/entity"
)

// UpdatePriceCommand carries administrator-supplied internal price values into the price use case.
type UpdatePriceCommand struct{ BuyPrice, BuybackPrice, CreatedBy int64 }

// PriceUseCase defines price operations exposed to HTTP and other inbound adapters.
type PriceUseCase interface {
	// GetActive returns the currently effective internal gold price.
	GetActive(context.Context) (entity.GoldPrice, error)
	// Update validates and atomically replaces the active internal gold price.
	Update(context.Context, UpdatePriceCommand) (entity.GoldPrice, error)
}

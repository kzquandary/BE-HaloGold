package inbound

import (
	"context"

	"github.com/halogold/halogold-backend/internal/domain/entity"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// BuyCommand carries the authenticated user and rupiah amount into the buy use case.
type BuyCommand struct{ UserID, Amount int64 }

// SellCommand carries the authenticated user and fixed-point gram amount into the sell use case.
type SellCommand struct {
	UserID int64
	Gram   valueobject.Gram
}

// Pagination describes normalized paging metadata returned by transaction queries.
type Pagination struct {
	Page, Limit, TotalPages int
	Total                   int64
}

// TransactionList combines transaction rows with their paging metadata.
type TransactionList struct {
	Items      []entity.Transaction
	Pagination Pagination
}

// TransactionUseCase defines transaction operations exposed to inbound adapters.
type TransactionUseCase interface {
	// Buy converts rupiah to grams using the active price and stores a BUY ledger entry.
	Buy(context.Context, BuyCommand) (entity.Transaction, error)
	// Sell validates balance, converts grams to rupiah, and stores a SELL ledger entry.
	Sell(context.Context, SellCommand) (entity.Transaction, error)
	// ListByUser returns one user's paginated transaction history.
	ListByUser(context.Context, int64, int, int) (TransactionList, error)
	// ListAll returns the administrator-facing paginated transaction history.
	ListAll(context.Context, int, int) (TransactionList, error)
}

package entity

import (
	"time"

	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// Transaction is a framework-independent domain entity used by HaloGold business rules.
type Transaction struct {
	ID        int64
	UserID    int64
	Type      valueobject.TransactionType
	Amount    int64
	Gram      valueobject.Gram
	UnitPrice int64
	CreatedAt time.Time
}
